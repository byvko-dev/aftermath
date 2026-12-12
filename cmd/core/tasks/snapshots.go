package tasks

import (
	"context"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
	"github.com/cufee/aftermath/internal/logic"
	"github.com/cufee/aftermath/internal/utils"
	"github.com/cufee/am-wg-proxy-next/v2/types"
)

func init() {
	defaultHandlers[models.TaskTypeRecordSnapshots] = TaskHandler{
		Process: func(ctx context.Context, client core.Client, task *models.Task) error {
			realm, ok := task.Data["realm"]
			if !ok {
				return errors.New("invalid realm")
			}
			if len(task.Targets) > 100 {
				return errors.New("invalid targets length")
			}
			if len(task.Targets) < 1 {
				return errors.New("invalid targets length")
			}

			log.Debug().Str("taskId", task.ID).Any("targets", task.Targets).Msg("started working on a session refresh task")

			var opts []logic.SnapshotRecordOption
			if task.Data["force"] == "true" {
				opts = append(opts, logic.WithForceUpdate())
			}
			accountErrors, err := logic.RecordAccountSnapshots(ctx, client.Wargaming(), client.Database(), types.Realm(realm), logic.WithDefaultReference(task.Targets), opts...)
			if err != nil {
				return err
			}

			// retry failed accounts
			newTargets := make([]string, 0, len(accountErrors))
			for id, err := range accountErrors {
				if err == nil {
					continue
				}
				newTargets = append(newTargets, id)
				task.LogAttempt(models.TaskLog{
					Timestamp: time.Now(),
					Error:     err.Error(),
					Comment:   id,
				})
			}

			if len(newTargets) > 0 {
				task.Targets = newTargets
				return errors.New("some accounts failed")
			}
			return nil
		},
	}
}

func CreateDailySnapshotTasks(db database.Client, realm string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tasks, err := BuildSnapshotTasks(ctx, db, realm)
	if err != nil || len(tasks) == 0 {
		return err
	}
	return database.CreateDailyTasks(ctx, db, tasks...)
}

func BuildSnapshotTasks(ctx context.Context, db database.AccountsClient, realm string) ([]models.Task, error) {
	realm = strings.ToUpper(realm)
	task := models.Task{
		Type:           models.TaskTypeRecordSnapshots,
		ReferenceID:    "realm_" + realm,
		ScheduledAfter: time.Now(),
		Data: map[string]string{
			"realm": realm,
			"force": "false",
		},
		TriesLeft: 3,
	}

	accounts, err := db.GetRealmAccountIDs(ctx, realm)
	if err != nil {
		return nil, err
	}
	if len(accounts) < 1 {
		log.Warn().Str("realm", realm).Msg("no accounts on realm")
		return nil, nil
	}

	// This update requires (3 + 2n) requests per n players
	// 1 - get all account stats
	// 1 - get all clan profiles
	// 1 - get all account achievements
	// n - get vehicle stats for each account
	// n - get vehicle achievements for each account
	var tasks []models.Task
	for _, batch := range utils.Batch(accounts, 50) {
		task.Targets = batch
		tasks = append(tasks, task)
	}
	return tasks, nil
}
