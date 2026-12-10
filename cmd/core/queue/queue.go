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
	queueLock *sync.Mutex
	queued    chan models.Task
	handlers  map[models.TaskType]tasks.TaskHandler

	workerLimit   int
	workerLimiter chan struct{}
	workerTimeout time.Duration

	activeTasks   map[string]*struct{}
	activeTasksMx *sync.Mutex
	newCoreClient func() (core.Client, error)
}

func New(workerLimit int, newCoreClient func() (core.Client, error)) *queue {
	return &queue{
		newCoreClient: newCoreClient,
		handlers:      make(map[models.TaskType]tasks.TaskHandler, 10),

		workerLimit:   workerLimit,
		workerTimeout: time.Minute * 5,
		workerLimiter: make(chan struct{}, workerLimit),

		activeTasksMx: &sync.Mutex{},
		activeTasks:   make(map[string]*struct{}, workerLimit*2),

		queueLock: &sync.Mutex{},
		queued:    make(chan models.Task, workerLimit*2),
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

	coreClint, err := q.newCoreClient()
	if err != nil {
		qCancel()
		return nil, err
	}

	s, err := scheduler.New()
	if err != nil {
		qCancel()
		return nil, err
	}
	// on cron, pull and enqueue available tasks
	s.Add("* * * * *", func() {
		pctx, cancel := context.WithTimeout(qctx, time.Second*5)
		defer cancel()
		err := q.pullAndEnqueueTasks(pctx, coreClint.Database())
		if err != nil && !errors.Is(err, ErrQueueLocked) {
			log.Err(err).Msg("failed to pull tasks")
		}
	})
	stopScheduler, err := s.Start(qctx)
	if err != nil {
		qCancel()
		return nil, err
	}

	go q.startWorkers(qctx, func(_ string) {
		if len(q.queued) < q.workerLimit/2 {
			err := q.pullAndEnqueueTasks(qctx, coreClint.Database())
			if err != nil && !errors.Is(err, ErrQueueLocked) {
				log.Err(err).Msg("failed to pull tasks")
			}
		}
	})

	return func() {
		qCancel()
		stopScheduler()

		// Tasks still queued were claimed but never started: give them back. Running tasks keep
		// their claim; if this process exits first, the stale task sweep requeues them.
		var unstarted []models.Task
		for len(q.queued) > 0 {
			unstarted = append(unstarted, <-q.queued)
		}

		cctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		err = coreClint.Database().AbandonTasks(cctx, unstarted...)
		if err != nil {
			log.Err(err).Msg("failed to abandon tasks")
		}
	}, nil
}

func (q *queue) Enqueue(task models.Task) {
	q.queued <- task
}

func (q *queue) pullAndEnqueueTasks(ctx context.Context, db database.Client) error {
	if ok := q.queueLock.TryLock(); !ok {
		return ErrQueueLocked
	}
	defer q.queueLock.Unlock()

	q.activeTasksMx.Lock()
	currentQueue := len(q.activeTasks)
	q.activeTasksMx.Unlock()

	if q.workerLimit < currentQueue {
		log.Debug().Msg("queue is full")
		return ErrQueueFull
	}

	log.Debug().Msg("pulling available tasks into queue")
	tasks, err := db.GetAndStartTasks(ctx, q.workerLimit-currentQueue)
	if err != nil && !database.IsNotFound(err) {
		return err
	}

	log.Debug().Msgf("adding %d tasks into queue", len(tasks))
	for _, t := range tasks {
		q.Enqueue(t)
	}
	log.Debug().Msgf("added %d tasks into queue", len(tasks))

	return nil
}

func (q *queue) startWorkers(ctx context.Context, onComplete func(id string)) {
	for {
		select {
		case task := <-q.queued:
			go func(task models.Task) {
				// send to limiter channel
				q.workerLimiter <- struct{}{}
				q.activeTasksMx.Lock()
				q.activeTasks[task.ID] = &struct{}{}
				q.activeTasksMx.Unlock()
				defer func() {
					q.activeTasksMx.Lock()
					delete(q.activeTasks, task.ID)
					q.activeTasksMx.Unlock()
					// free limiter channel
					<-q.workerLimiter
				}()

				if ctx.Err() != nil {
					return // shutting down: leave the claim to the stale task sweep
				}
				// run task handler
				q.processTask(task)
				if onComplete != nil {
					onComplete(task.ID)
				}
			}(task)

		case <-ctx.Done():
			return
		}
	}
}

func (q *queue) processTask(task models.Task) {
	log.Debug().Str("taskId", task.ID).Msg("worker started processing a task")
	defer log.Debug().Str("taskId", task.ID).Msg("worker finished processing a task")

	coreClient, err := q.newCoreClient()
	if err != nil {
		log.Err(err).Msg("failed to create a new core client for a task worker")
		return
	}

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
	wctx, cancel := context.WithDeadline(context.Background(), task.LastRun.Add(q.workerTimeout))
	defer cancel()

	err = handler.Process(wctx, coreClient, &task)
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
