package queue

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/cmd/core/scheduler"
	"github.com/cufee/aftermath/cmd/core/tasks"
	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/log"
)

type queue struct {
	queueLock sync.Mutex
	workers   sync.WaitGroup
	handlers  map[models.TaskType]tasks.TaskHandler

	workerLimiter chan struct{}
	workerTimeout time.Duration
	client        core.Client
}

func New(workerLimit int, client core.Client) *queue {
	return &queue{
		client:        client,
		handlers:      make(map[models.TaskType]tasks.TaskHandler, 10),
		workerTimeout: time.Minute * 5,
		workerLimiter: make(chan struct{}, workerLimit),
	}
}

func (q *queue) SetHandlers(handlers map[models.TaskType]tasks.TaskHandler) error {
	for t, h := range handlers {
		if _, ok := q.handlers[t]; ok {
			return fmt.Errorf("handler for %s is already registered", t)
		}
		q.handlers[t] = h
	}
	return nil
}

func (q *queue) Start(ctx context.Context) (func(), error) {
	qctx, qCancel := context.WithCancel(ctx)

	s, err := scheduler.New()
	if err != nil {
		qCancel()
		return nil, err
	}
	if _, err := s.Add("* * * * *", func() { q.pull(qctx) }); err != nil {
		qCancel()
		return nil, err
	}
	stopScheduler, err := s.Start(qctx)
	if err != nil {
		qCancel()
		return nil, err
	}

	return func() {
		qCancel()
		stopScheduler()
		q.workers.Wait()
	}, nil
}

// Claim only work we can start immediately. Every claim belongs to a tracked worker,
// even when shutdown races a database commit.
func (q *queue) pull(ctx context.Context) {
	if !q.queueLock.TryLock() {
		return
	}
	defer q.queueLock.Unlock()
	available := cap(q.workerLimiter) - len(q.workerLimiter)
	if ctx.Err() != nil || available == 0 {
		return
	}

	pctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	claimed, err := q.client.Database().GetAndStartTasks(pctx, available)
	if err != nil {
		if !database.IsNotFound(err) {
			log.Err(err).Msg("failed to pull tasks")
		}
		return
	}
	for _, task := range claimed {
		q.workerLimiter <- struct{}{}
		q.workers.Go(func() {
			q.processTask(ctx, task)
			<-q.workerLimiter
			q.pull(ctx)
		})
	}
}

func (q *queue) processTask(ctx context.Context, task models.Task) {
	log.Debug().Str("taskId", task.ID).Msg("worker started processing a task")
	defer log.Debug().Str("taskId", task.ID).Msg("worker finished processing a task")

	coreClient := q.client

	defer func() {
		if r := recover(); r != nil {
			event := log.Error().Str("stack", string(debug.Stack())).Str("taskId", task.ID)
			defer event.Msg("panic in queue worker")

			task.Status = models.TaskStatusFailed
			task.LogAttempt(models.TaskLog{
				Timestamp: time.Now(),
				Comment:   "task caused a panic in worker handler",
			})

			uctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
			defer cancel()

			if _, err := coreClient.Database().FinishTask(uctx, task); err != nil {
				event.AnErr("finishTask", err).Str("additional", "failed to update a task")
			}
		}
	}()

	handler, ok := q.handlers[task.Type]
	if !ok {
		task.Status = models.TaskStatusFailed
		task.LogAttempt(models.TaskLog{
			Error:     "task missing a handler",
			Comment:   "task missing a handler",
			Timestamp: time.Now(),
		})

		uctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()

		if _, err := coreClient.Database().FinishTask(uctx, task); err != nil {
			log.Err(err).Msg("failed to update a task")
		}
		return
	}

	// The deadline counts from the claim, so a worker that froze before starting does not run a task
	// the stale task sweep may have requeued 10 minutes after the claim.
	wctx, cancel := context.WithDeadline(ctx, task.LastRun.Add(q.workerTimeout))
	defer cancel()

	err := ctx.Err()
	if err == nil {
		err = handler.Process(wctx, coreClient, &task)
	}
	// Never release a running handler's claim. A successful handler still commits normally.
	if err != nil && errors.Is(wctx.Err(), context.Canceled) {
		uctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := coreClient.Database().AbandonTasks(uctx, task); err != nil {
			log.Err(err).Msg("failed to return interrupted task")
		}
		return
	}
	task.Status = models.TaskStatusComplete
	l := models.TaskLog{
		Timestamp: time.Now(),
		Comment:   "task handler finished",
	}
	if err != nil {
		l.Error = err.Error()
		if task.TriesLeft > 0 {
			task.Status = models.TaskStatusScheduled
			task.ScheduledAfter = time.Now().Add(time.Minute * 5)
		} else {
			task.Status = models.TaskStatusFailed
		}
	}
	task.LogAttempt(l)

	uctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()

	saved, err := coreClient.Database().FinishTask(uctx, task)
	if err != nil {
		log.Err(err).Msg("failed to update a task")
	} else if !saved {
		log.Warn().Str("taskId", task.ID).Msg("task was requeued while it ran; dropped this result")
	}
}
