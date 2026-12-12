package tasks

import (
	"context"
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
			expiration, err := time.Parse(time.RFC3339, task.Data["expiration_snapshots"])
			if err != nil {
				return errors.Wrap(err, "failed to parse expiration_snapshots to time")
			}
			deleted, err := client.Database().DeleteExpiredSnapshots(ctx, expiration.Add(-time.Hour), expiration)
			log.Debug().Time("expiration", expiration).Int("deleted", deleted).Err(err).Msg("snapshot cleanup")
			return errors.Wrap(err, "failed to delete expired snapshots")
		},
	}
}

func CreateCleanupTasks(db database.TasksClient) error {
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

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// Retry each hour independently. Overlap two days in case a daily firing was missed.
	tasks := []models.Task{task}
	cutoff := now.UTC().AddDate(-1, 0, 0).Truncate(time.Hour)
	for i := range 72 {
		end := cutoff.Add(-time.Duration(i) * time.Hour)
		tasks = append(tasks, models.Task{
			Type:           models.TaskTypeSnapshotCleanup,
			ReferenceID:    "snapshot_cleanup",
			ScheduledAfter: now,
			TriesLeft:      3,
			Data:           map[string]string{"expiration_snapshots": end.Format(time.RFC3339)},
		})
	}
	return database.CreateDailyTasks(ctx, db, tasks...)
}
