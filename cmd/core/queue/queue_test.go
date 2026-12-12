package queue

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/core/tasks"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
)

type cleanupDB struct {
	database.Client
	returned bool
	finished bool
}

func (db *cleanupDB) GetAndStartTasks(context.Context, int) ([]models.Task, error) {
	return []models.Task{{Type: models.TaskTypeDatabaseCleanup, LastRun: time.Now()}}, nil
}

func (db *cleanupDB) AbandonTasks(ctx context.Context, claims ...models.Task) error {
	db.returned = db.finished && ctx.Err() == nil && len(claims) == 1 && claims[0].TriesLeft == 0
	return nil
}

func TestShutdownReturnsLastTryAfterCleanupStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := &cleanupDB{}
		q := New(1, core.NewClient(nil, nil, db, nil))
		started := make(chan struct{})
		q.SetHandlers(map[models.TaskType]tasks.TaskHandler{
			models.TaskTypeDatabaseCleanup: {Process: func(ctx context.Context, _ core.Client, _ *models.Task) error {
				close(started)
				<-ctx.Done()
				time.Sleep(time.Second)
				db.finished = true
				return ctx.Err()
			}},
		})
		stop, err := q.Start(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		<-started
		stop()
		if !db.returned {
			t.Fatal("stop did not wait for cleanup and return its claim")
		}
	})
}
