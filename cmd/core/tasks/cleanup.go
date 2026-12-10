package tasks

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/pkg/errors"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
)

func init() {
	defaultHandlers[models.TaskTypeDatabaseCleanup] = TaskHandler{
		Process: func(ctx context.Context, client core.Client, task *models.Task) error {
			if task.Data["snapshots_continued"] != "true" {
				taskExpiration, err := time.Parse(time.RFC3339, task.Data["expiration_tasks"])
				if err != nil {
					return errors.Wrap(err, "failed to parse expiration_tasks to time")
				}
				err = client.Database().DeleteExpiredTasks(ctx, taskExpiration)
				if err != nil && !database.IsNotFound(err) {
					return errors.Wrap(err, "failed to delete expired tasks")
				}

				interactionExpiration, err := time.Parse(time.RFC3339, task.Data["expiration_interactions"])
				if err != nil {
					return errors.Wrap(err, "failed to parse interactionExpiration to time")
				}
				err = client.Database().DeleteExpiredInteractions(ctx, interactionExpiration)
				if err != nil && !database.IsNotFound(err) {
					return errors.Wrap(err, "failed to delete expired interactions")
				}
			}
			if _, ok := task.Data["snapshots_from"]; !ok {
				return nil // a task created before the one-year rule, which this handler doesn't apply
			}
			return cleanupSnapshots(ctx, client, task)
		},
	}
}

const (
	snapshotCleanupLimit         = 2000        // expired snapshots walked per batch
	snapshotCleanupReserve       = time.Minute // left before the worker timeout to save progress
	snapshotCleanupRowsPerSecond = 350         // deletes write about 1 GB of WAL every 10 minutes at this pace
)

/*
cleanupSnapshots walks expired snapshots from task.Data["snapshots_from"] up to the expiration, one table after another.
  - it deletes only when the task was created with snapshots_delete "true" and SNAPSHOT_CLEANUP_DELETE is still "true", and otherwise logs what it would delete
  - progress lives in task.Data, which the queue saves when the handler returns, so the task runs again from there when its time runs out or after a retry
  - a crash loses the progress of the current run only: the rerun repeats its batches, which deletes nothing more but leaves the delete totals short
*/
func cleanupSnapshots(ctx context.Context, client core.Client, task *models.Task) error {
	expiration, err := time.Parse(time.RFC3339, task.Data["expiration_snapshots"])
	if err != nil {
		return errors.Wrap(err, "failed to parse expiration_snapshots to time")
	}
	var from time.Time
	if task.Data["snapshots_from"] != "" {
		if from, err = time.Parse(time.RFC3339, task.Data["snapshots_from"]); err != nil {
			return errors.Wrap(err, "failed to parse snapshots_from to time")
		}
	}
	dryRun := task.Data["snapshots_delete"] != "true"
	if !dryRun && os.Getenv("SNAPSHOT_CLEANUP_DELETE") != "true" {
		log.Warn().Str("taskId", task.ID).Msg("snapshot cleanup stopped, deleting was turned off after the task was created")
		return nil
	}

	stop := time.Now().Add(time.Minute * 4)
	if deadline, ok := ctx.Deadline(); ok {
		stop = deadline.Add(-snapshotCleanupReserve)
	}
	var owed time.Duration // pacing not slept yet when the time ran out

	for _, table := range database.SnapshotTables {
		cursorKey, totalKey := "snapshots_cursor_"+table, "snapshots_affected_"+table
		if task.Data[cursorKey] == "done" {
			continue // finished by an earlier run of this task
		}
		total, _ := strconv.ParseInt(task.Data[totalKey], 10, 64)
		for finished := false; !finished; {
			if time.Now().Add(owed).After(stop) {
				task.Data["snapshots_continued"] = "true"
				task.ScheduledAfter = time.Now().Add(owed)
				return ErrContinue
			}

			var affected int64
			var cursor string
			affected, cursor, finished, err = client.Database().CleanupSnapshotBatch(ctx, database.SnapshotCleanup{
				Table:  table,
				From:   from,
				Cursor: task.Data[cursorKey],
				Cutoff: expiration,
				Limit:  snapshotCleanupLimit,
				DryRun: dryRun,
			})
			if err != nil {
				return errors.Wrapf(err, "failed to clean up %s", table)
			}
			if finished {
				cursor = "done"
			}
			total += affected
			task.Data[cursorKey], task.Data[totalKey] = cursor, strconv.FormatInt(total, 10)

			if !dryRun {
				pause := owed + time.Duration(affected)*time.Second/snapshotCleanupRowsPerSecond
				sleep := max(0, min(pause, time.Until(stop)))
				owed = pause - sleep
				select {
				case <-time.After(sleep):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
		log.Info().Str("table", table).Bool("dryRun", dryRun).Int64("rows", total).Str("from", task.Data["snapshots_from"]).Str("cutoff", task.Data["expiration_snapshots"]).Msg("snapshot cleanup finished")
	}
	return nil
}

func CreateCleanupTasks(client core.Client) error {
	now := time.Now()

	// snapshots older than a year expire, except the newest one of each series, which sessions read as their baseline
	snapshotExpiration := now.AddDate(-1, 0, 0).UTC()
	// each run walks the last 3 days before the expiration, so up to 2 missed runs leave nothing behind
	snapshotsFrom := snapshotExpiration.Add(-1 * time.Hour * 24 * 3).Format(time.RFC3339)
	if os.Getenv("SNAPSHOT_CLEANUP_BACKLOG") == "true" {
		snapshotsFrom = "" // walk from the oldest snapshot
	}

	task := models.Task{
		TriesLeft:      3,
		ScheduledAfter: now,
		ReferenceID:    "database_cleanup",
		Type:           models.TaskTypeDatabaseCleanup,
		Data: map[string]string{
			"expiration_interactions": now.Add(-1 * time.Hour * 24 * 45).Format(time.RFC3339), // 45 days
			"expiration_snapshots":    snapshotExpiration.Format(time.RFC3339),                // 1 year
			"snapshots_from":          snapshotsFrom,
			"snapshots_delete":        os.Getenv("SNAPSHOT_CLEANUP_DELETE"),                  // only "true" deletes, otherwise the task counts
			"expiration_tasks":        now.Add(-1 * time.Hour * 24 * 7).Format(time.RFC3339), // 7 days
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	return client.Database().CreateTasks(ctx, task)
}
