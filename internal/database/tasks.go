package database

import (
	"context"
	"time"

	m "github.com/cufee/aftermath/internal/database/gen/public/model"
	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/utils"
	s "github.com/go-jet/jet/v2/postgres"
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
AbandonTasks returns an interrupted attempt after its handler stops. Save any batch
cursor and remaining targets, but only while the original claim is still current.
*/
func (c *client) AbandonTasks(ctx context.Context, tasks ...models.Task) error {
	return c.withTx(ctx, func(tx *transaction) error {
		now := time.Now()
		for _, task := range tasks {
			claimedAt := task.LastRun
			task.OnUpdated()
			task.Status = models.TaskStatusScheduled
			task.TriesLeft += 1
			task.LogAttempt(models.TaskLog{
				Comment:   "task was abandoned",
				Timestamp: now,
			})

			stmt := t.CronTask.
				UPDATE(
					t.CronTask.Data,
					t.CronTask.Targets,
					t.CronTask.ScheduledAfter,
					t.CronTask.Logs,
					t.CronTask.Status,
					t.CronTask.TriesLeft,
					t.CronTask.LastRun,
					t.CronTask.UpdatedAt,
				).
				MODEL(task.Model()).
				WHERE(claimIsCurrent(task.ID, claimedAt))

			_, err := tx.exec(ctx, stmt)
			if err != nil {
				return err
			}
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
		WHERE(claimIsCurrent(task.ID, claimedAt))

	result, err := c.exec(ctx, stmt)
	if err != nil {
		return false, err
	}
	saved, err := result.RowsAffected()
	return saved == 1, err
}

// claimIsCurrent matches a task still in progress under the claim GetAndStartTasks made at claimedAt.
func claimIsCurrent(id string, claimedAt time.Time) s.BoolExpression {
	return s.AND(
		t.CronTask.ID.EQ(s.String(id)),
		t.CronTask.Status.EQ(s.String(string(models.TaskStatusInProgress))),
		t.CronTask.LastRun.EQ(timeToField(claimedAt)),
	)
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

func (c *client) ClaimScheduledRun(ctx context.Context, job string, fireAt time.Time, owner string) (bool, error) {
	result, err := c.db.ExecContext(ctx, `INSERT INTO scheduled_job_run (job, fire_at, claimed_by) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, job, fireAt, owner)
	if err != nil {
		return false, err
	}
	claimed, err := result.RowsAffected()
	return claimed == 1, err
}
