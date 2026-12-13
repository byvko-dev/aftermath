package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/matryer/is"
)

func TestDailyTasksRetryWholeFiring(t *testing.T) {
	client := MustTestClient(t)
	defer client.db.Exec(`DELETE FROM cron_task WHERE reference_id = 'test_daily'`)
	day := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	for _, when := range []time.Time{day, day.In(time.FixedZone("west", -7*3600)), day.Add(24*time.Hour)} {
		batch := make([]models.Task, 101)
		for i := range batch {
			batch[i] = models.Task{Type: models.TaskTypeRecordSnapshots, ReferenceID: "test_daily", ScheduledAfter: when, TriesLeft: 1}
		}
		if err := CreateDailyTasks(t.Context(), client, batch...); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := client.db.QueryRow(`SELECT count(*) FROM cron_task WHERE reference_id = 'test_daily'`).Scan(&count); err != nil || count != 202 {
		t.Fatalf("got %d tasks, want two daily batches of 101: %v", count, err)
	}
}

func TestCronTasks(t *testing.T) {
	is := is.New(t)

	client := MustTestClient(t)
	client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.CronTask.TableName()))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.CronTask.TableName()))

	task1 := models.Task{
		ID:             "task-1",
		Type:           models.TaskTypeRecordSnapshots,
		ScheduledAfter: time.Now(),
		ReferenceID:    "ref-1",
		Targets:        []string{"t1"},
		TriesLeft:      1,
	}
	task2 := models.Task{
		ID:             "task-2",
		Type:           models.TaskTypeRecordSnapshots,
		ReferenceID:    "ref-2",
		ScheduledAfter: time.Now(),
		Data: map[string]string{
			"key-1": "value-1",
		},
		TriesLeft: 3,
	}

	err := client.CreateTasks(context.Background(), task1, task2)
	is.NoErr(err)

	// GetRecentTasks
	{
		tasks, err := client.GetRecentTasks(context.Background(), time.Now().Add(time.Hour*-1))
		is.NoErr(err)
		is.True(len(tasks) == 2)
	}

	// UpdateTasks
	{
		task1.Status = models.TaskStatusComplete
		_, err := client.db.Exec(`UPDATE cron_task SET status = $1 WHERE id = $2`, task1.Status, task1.ID)
		is.NoErr(err)

		updated, err := client.GetTaskByID(context.Background(), task1.ID)
		is.NoErr(err)
		is.True(updated.ID == task1.ID)
		is.True(updated.Status == task1.Status)
	}

	{
		// Start/Abandon tasks
		started, err := client.GetAndStartTasks(context.Background(), 1)
		is.NoErr(err)
		is.True(len(started) == 1)
		is.True(started[0].Status == models.TaskStatusInProgress)

		// the claim spends an attempt in the database, not only in memory
		claimed, err := client.GetTaskByID(context.Background(), started[0].ID)
		is.NoErr(err)
		is.Equal(claimed.TriesLeft, started[0].TriesLeft)

		started[0].Data = map[string]string{"cursor": "last committed batch"}
		started[0].Targets = []string{"remaining"}
		started[0].Status = models.TaskStatusScheduled
		started[0].TriesLeft++
		saved, err := client.FinishTask(context.Background(), started[0])
		is.NoErr(err)
		is.True(saved)

		abandoned, err := client.GetTaskByID(context.Background(), started[0].ID)
		is.NoErr(err)
		is.True(abandoned.ID == started[0].ID)
		is.True(abandoned.Status == models.TaskStatusScheduled)
		is.Equal(abandoned.Data, started[0].Data)
		is.Equal(abandoned.Targets, started[0].Targets)
		is.Equal(abandoned.TriesLeft, claimed.TriesLeft+1)
	}

	{
		// A replica skips tasks another replica is claiming instead of claiming them twice
		err := client.CreateTasks(context.Background(), models.Task{ID: "task-3", Type: models.TaskTypeRecordSnapshots, ReferenceID: "ref-3", ScheduledAfter: time.Now().Add(time.Second * -1), TriesLeft: 1})
		is.NoErr(err)

		tx, err := client.db.Begin()
		is.NoErr(err)
		defer tx.Rollback()
		var lockedID string
		err = tx.QueryRow(`SELECT id FROM cron_task WHERE status = 'TASK_SCHEDULED' ORDER BY scheduled_after LIMIT 1 FOR UPDATE`).Scan(&lockedID)
		is.NoErr(err)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()
		started, err := client.GetAndStartTasks(ctx, 2)
		is.NoErr(err)
		for _, task := range started {
			is.True(task.ID != lockedID)
		}
		is.True(len(started) == 1)
	}
}

func TestTaskClaimsAreFenced(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	client := MustTestClient(t)
	client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.CronTask.TableName()))
	defer client.db.Exec(fmt.Sprintf("DELETE FROM %s;", table.CronTask.TableName()))

	is.NoErr(client.CreateTasks(ctx,
		models.Task{ID: "future", Type: "NEW_JOB", ReferenceID: "new", ScheduledAfter: time.Now().Add(-time.Minute), TriesLeft: 1},
		models.Task{ID: "fenced", Type: models.TaskTypeRecordSnapshots, ReferenceID: "ref", ScheduledAfter: time.Now().Add(-time.Second), TriesLeft: 2},
	))
	first, err := client.GetAndStartTasks(ctx, 1)
	is.NoErr(err)
	is.Equal(len(first), 1)
	is.Equal(first[0].ID, "fenced")

	// the claim goes stale (its replica froze); the sweep requeues it and another replica claims it
	_, err = client.db.Exec(`UPDATE cron_task SET last_run = $1 WHERE id = 'fenced'`, models.TimeToString(time.Now().Add(-11*time.Minute)))
	is.NoErr(err)
	requeued, err := client.RequeueStaleTasks(ctx)
	is.NoErr(err)
	is.Equal(requeued, int64(1))
	second, err := client.GetAndStartTasks(ctx, 1)
	is.NoErr(err)
	is.Equal(len(second), 1)
	is.Equal(second[0].TriesLeft, 0)

	// The frozen replica wakes: its result must not touch the newer claim.
	stale := first[0]
	stale.Status = models.TaskStatusComplete
	saved, err := client.FinishTask(ctx, stale)
	is.NoErr(err)
	is.True(!saved)
	current, err := client.GetTaskByID(ctx, "fenced")
	is.NoErr(err)
	is.Equal(current.Status, models.TaskStatusInProgress)
	is.Equal(current.TriesLeft, 0)

	saved, err = client.FinishTask(ctx, second[0])
	is.NoErr(err)
	is.True(saved)

	// a stale claim with no tries left fails instead of running again
	is.NoErr(client.CreateTasks(ctx, models.Task{ID: "spent", Type: models.TaskTypeRecordSnapshots, ReferenceID: "ref", ScheduledAfter: time.Now().Add(-time.Second), TriesLeft: 1}))
	_, err = client.GetAndStartTasks(ctx, 1)
	is.NoErr(err)
	_, err = client.db.Exec(`UPDATE cron_task SET last_run = $1 WHERE id = 'spent'`, models.TimeToString(time.Now().Add(-11*time.Minute)))
	is.NoErr(err)
	_, err = client.RequeueStaleTasks(ctx)
	is.NoErr(err)
	spent, err := client.GetTaskByID(ctx, "spent")
	is.NoErr(err)
	is.Equal(spent.Status, models.TaskStatusFailed)
}
