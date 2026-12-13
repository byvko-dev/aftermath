package database

import (
	"context"
	"errors"
	"time"

	m "github.com/cufee/aftermath/internal/database/gen/public/model"
	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/utils"
	s "github.com/go-jet/jet/v2/postgres"
	"github.com/jackc/pgx/v5/pgconn"
)

func (c *client) GetTaskByID(ctx context.Context, id string) (models.Task, error) {
	var records m.CronTask
	stmt := t.CronTask.SELECT(t.CronTask.AllColumns).WHERE(t.CronTask.ID.EQ(s.String(id)))
	err := c.query(ctx, stmt, &records)
	if err != nil {
		return models.Task{}, err
	}
	return models.ToCronTask(&records), nil
}

/*
RequeueStaleTasks requeues tasks started over 10 minutes ago, and fails those with no tries left.
Workers give up 5 minutes after a claim, so these were left behind by a replica that crashed or froze.
One conditional UPDATE, so it cannot overwrite a result a worker saves at the same moment.
*/
func (c *client) RequeueStaleTasks(ctx context.Context) (int64, error) {
	now := models.TimeToString(time.Now())
	cutoff := models.TimeToString(time.Now().Add(time.Minute * -10))
	result, err := c.db.ExecContext(ctx, `
UPDATE cron_task
SET status = CASE WHEN tries_left > 0 THEN $1 ELSE $2 END, scheduled_after = $3, updated_at = $3, last_run = $3
WHERE status = $4 AND last_run < $5`,
		models.TaskStatusScheduled, models.TaskStatusFailed, now, models.TaskStatusInProgress, cutoff)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

/*
GetRecentTasks retrieves tasks sorted by DESC(task.last_run)
  - createdAfter - tasks.created_at gt
  - status (optional) - status of the tasks
*/
func (c *client) GetRecentTasks(ctx context.Context, createdAfter time.Time, status ...models.TaskStatus) ([]models.Task, error) {
	where := []s.BoolExpression{t.CronTask.CreatedAt.GT(timeToField(createdAfter))}
	if len(status) > 0 {
		var s []string
		for _, st := range status {
			s = append(s, string(st))
		}
		where = append(where, t.CronTask.Status.IN(stringsToExp(s)...))
	}

	var records []m.CronTask
	stmt := t.CronTask.
		SELECT(t.CronTask.AllColumns).
		WHERE(s.AND(where...)).
		ORDER_BY(t.CronTask.LastRun.DESC())

	err := c.query(ctx, stmt, &records)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	for _, r := range records {
		tasks = append(tasks, models.ToCronTask(&r))
	}

	return tasks, nil
}

/*
GetAndStartTasks retrieves up to limit number of tasks and updates their status to in progress
*/
func (c *client) GetAndStartTasks(ctx context.Context, limit int) ([]models.Task, error) {
	if limit < 1 {
		return nil, nil
	}

	var tasks []models.Task
	return tasks, c.withTx(ctx, func(tx *transaction) error {
		stmt := t.CronTask.
			SELECT(t.CronTask.AllColumns).
			WHERE(s.AND(
				// Leave task types introduced during a rollout for newer replicas.
				t.CronTask.Type.IN(stringsToExp(models.TaskType("").Values())...),
				t.CronTask.TriesLeft.GT(s.Int32(0)),
				t.CronTask.ScheduledAfter.LT(timeToField(time.Now())),
				t.CronTask.Status.EQ(s.String(string(models.TaskStatusScheduled))),
			)).
			ORDER_BY(t.CronTask.ScheduledAfter.ASC()).
			LIMIT(int64(limit)).
			// Replicas pull concurrently: skip rows another transaction is claiming.
			FOR(s.UPDATE().SKIP_LOCKED())

		var selected []m.CronTask
		err := tx.query(ctx, stmt, &selected)
		if err != nil {
			return err
		}

		for _, r := range selected {
			task := models.ToCronTask(&r)
			task.OnUpdated()
			task.Status = models.TaskStatusInProgress
			// Spend the attempt when it is claimed, so a task that crashes its process still runs out of tries.
			task.TriesLeft -= 1

			stmt := t.CronTask.
				UPDATE(
					t.CronTask.UpdatedAt,
					t.CronTask.LastRun,
					t.CronTask.Status,
					t.CronTask.TriesLeft,
				).
				SET(
					t.CronTask.UpdatedAt.SET(timeToField(task.UpdatedAt)),
					t.CronTask.LastRun.SET(timeToField(task.LastRun)),
					t.CronTask.Status.SET(s.String(string(task.Status))),
					t.CronTask.TriesLeft.SET(s.Int32(int32(task.TriesLeft))),
				).
				WHERE(t.CronTask.ID.EQ(s.String(task.ID)))

			_, err := tx.exec(ctx, stmt)
			if err != nil {
				return err
			}

			tasks = append(tasks, task)
		}
		return nil
	})
}

/*
FinishTask saves a worker's result while its claim is still current, and reports whether it did.
A task requeued since the claim belongs to a newer attempt, which this result must not overwrite.
*/
func (c *client) FinishTask(ctx context.Context, task models.Task) (bool, error) {
	claimedAt := task.LastRun
	task.OnUpdated()
	stmt := t.CronTask.
		UPDATE(
			t.CronTask.UpdatedAt,
			t.CronTask.Targets,
			t.CronTask.Logs,
			t.CronTask.Status,
			t.CronTask.ScheduledAfter,
			t.CronTask.TriesLeft,
			t.CronTask.LastRun,
			t.CronTask.Data,
		).
		MODEL(task.Model()).
		WHERE(s.AND(
			t.CronTask.ID.EQ(s.String(task.ID)),
			t.CronTask.Status.EQ(s.String(string(models.TaskStatusInProgress))),
			t.CronTask.LastRun.EQ(timeToField(claimedAt)),
		))

	result, err := c.exec(ctx, stmt)
	if err != nil {
		return false, err
	}
	saved, err := result.RowsAffected()
	return saved == 1, err
}

// CreateTasks inserts all batches in one transaction. Give the first row a stable
// ID so a retried daily CronJob rolls back the entire duplicate, even if targets changed.
func CreateDailyTasks(ctx context.Context, db TasksClient, tasks ...models.Task) error {
	first := &tasks[0]
	first.ID = first.ReferenceID + ":" + first.ScheduledAfter.UTC().Format(time.DateOnly)
	err := db.CreateTasks(ctx, tasks...)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "cron_task_pkey" {
		return nil
	}
	return err
}

func (c *client) CreateTasks(ctx context.Context, tasks ...models.Task) error {
	if len(tasks) < 1 {
		return nil
	}
	return c.withTx(ctx, func(tx *transaction) error {
		for _, batch := range utils.Batch(tasks, 100) {
			var inserts []m.CronTask
			for _, task := range batch {
				task.OnCreated()
				task.OnUpdated()
				inserts = append(inserts, task.Model())
			}

			stmt := t.CronTask.INSERT().MODELS(inserts)
			_, err := tx.exec(ctx, stmt)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *client) GetTasks(ctx context.Context, ids ...string) ([]models.Task, error) {
	if len(ids) < 1 {
		return nil, nil
	}

	var records []m.CronTask
	stmt := t.CronTask.SELECT(t.CronTask.AllColumns).WHERE(t.CronTask.ID.IN(stringsToExp(ids)...))

	err := c.query(ctx, stmt, &records)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	for _, r := range records {
		tasks = append(tasks, models.ToCronTask(&r))
	}

	return tasks, nil
}

/*
DeleteTasks will delete all tasks matching by ids
*/
func (c *client) DeleteTasks(ctx context.Context, ids ...string) error {
	if len(ids) < 1 {
		return nil
	}
	return c.withTx(ctx, func(tx *transaction) error {
		_, err := tx.exec(ctx, t.CronTask.DELETE().WHERE(t.CronTask.ID.IN(stringsToExp(ids)...)))
		return err
	})
}
