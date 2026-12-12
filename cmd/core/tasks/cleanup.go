package tasks

import (
	"context"
	"strconv"
	"time"

	"github.com/pkg/errors"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
)

func init() {
	defaultHandlers[models.TaskTypeDatabaseCleanup] = TaskHandler{
		Process: func(ctx context.Context, client core.Client, task *models.Task) error {
			{
				taskExpiration, err := time.Parse(time.RFC3339, task.Data["expiration_tasks"])
				if err != nil {
					return errors.Wrap(err, "failed to parse expiration_tasks to time")
				}
				err = client.Database().DeleteExpiredTasks(ctx, taskExpiration)
				if err != nil && !database.IsNotFound(err) {
					return errors.Wrap(err, "failed to delete expired tasks")
				}
			}
			{
				interactionExpiration, err := time.Parse(time.RFC3339, task.Data["expiration_interactions"])
				if err != nil {
					return errors.Wrap(err, "failed to parse interactionExpiration to time")
				}
				err = client.Database().DeleteExpiredInteractions(ctx, interactionExpiration)
				if err != nil && !database.IsNotFound(err) {
					return errors.Wrap(err, "failed to delete expired interactions")
				}
			}
			return nil
		},
	}
	defaultHandlers[models.TaskTypeSnapshotCleanup] = TaskHandler{
		Process: func(ctx context.Context, client core.Client, task *models.Task) error {
			from, err := time.Parse(time.RFC3339, task.Data["from"])
			if err != nil {
				return err
			}
			expiration, err := time.Parse(time.RFC3339, task.Data["expiration"])
			if err != nil {
				return err
			}
			deleteExpired := constants.SnapshotCleanupDelete && task.Data["delete"] == "true"
			if from.IsZero() && !constants.SnapshotCleanupBacklog {
				return nil
			}
			count, err := client.Database().CleanupSnapshots(ctx, task.Targets, from, expiration, deleteExpired)
			if err != nil {
				return err
			}
			log.Info().Str("taskId", task.ID).Bool("dryRun", !deleteExpired).Int64("rows", count).Msg("snapshot cleanup finished")
			return nil
		},
	}
}

func CreateCleanupTasks(client core.Client) error {
	now := time.Now()

	task := models.Task{
		TriesLeft:      1,
		ScheduledAfter: now,
		ReferenceID:    "database_cleanup",
		Type:           models.TaskTypeDatabaseCleanup,
		Data: map[string]string{
			"expiration_interactions": now.Add(-1 * time.Hour * 24 * 45).Format(time.RFC3339), // 45 days
			"expiration_tasks":        now.Add(-1 * time.Hour * 24 * 7).Format(time.RFC3339),  // 7 days
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := client.Database().CreateTasks(ctx, task); err != nil {
		return err
	}

	expiration := now.UTC().AddDate(-1, 0, 0)
	from := expiration.AddDate(0, 0, -3) // overlap two missed runs
	if constants.SnapshotCleanupBacklog {
		from = time.Time{}
	}
	accounts, err := client.Database().GetSnapshotCleanupAccountIDs(ctx, from, expiration)
	if err != nil || len(accounts) == 0 {
		return err
	}
	tasks := splitTaskByTargets(models.Task{
		Type:        models.TaskTypeSnapshotCleanup,
		ReferenceID: "snapshot_cleanup",
		TriesLeft:   3,
		Targets:     accounts,
		Data: map[string]string{
			"from":       from.Format(time.RFC3339),
			"expiration": expiration.Format(time.RFC3339),
			"delete":     strconv.FormatBool(constants.SnapshotCleanupDelete),
		},
	}, 50)
	start := time.Now()
	for i := range tasks {
		tasks[i].ScheduledAfter = start.Add(time.Duration(i) * time.Second)
	}
	return client.Database().CreateTasks(ctx, tasks...)
}
