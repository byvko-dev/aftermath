package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/constants"
	"github.com/cufee/aftermath/internal/log"
	"github.com/go-co-op/gocron/v2"
	"github.com/gorhill/cronexpr"
)

type scheduler struct {
	cron gocron.Scheduler
	jobs []gocron.Job
}

func New() (*scheduler, error) {
	// v1 waited for running jobs indefinitely. Keep that behavior in practice,
	// including the averages worker's fifteen-minute jitter, instead of v2's
	// default ten-second timeout. Reserve room for gocron's two-second margin.
	cron, err := gocron.NewScheduler(gocron.WithLocation(time.UTC),
		gocron.WithStopTimeout(time.Duration(1<<63-1)-2*time.Second))
	if err != nil {
		return nil, err
	}
	return &scheduler{cron: cron}, nil
}

func (s *scheduler) Add(cron string, fn func()) (gocron.Job, error) {
	j, err := s.cron.NewJob(gocron.CronJob(cron, false), gocron.NewTask(fn))
	if err != nil {
		return nil, err
	}
	s.jobs = append(s.jobs, j)
	return j, nil
}

func (s *scheduler) Start(ctx context.Context) (func(), error) {
	s.cron.Start()
	return func() {
		if err := s.cron.Shutdown(); err != nil {
			log.Err(err).Msg("failed to shut down scheduler")
		}
	}, nil
}

func RegisterDefaultTasks(s *scheduler, coreClient core.Client) error {
	jobs := []struct {
		cron string
		once string // when set, only the replica that claims a firing runs it
		fn   func()
	}{
		{"*/5 * * * *", "restart_stale_tasks", RestartTasksWorker(coreClient)}, // recovers tasks from a crashed replica
		{"0 15 * * *", "", CleanupPubSubWorker(coreClient)},                    // every replica: cleans its own memory
		{"0 5 * * *", "create_cleanup_task", CreateCleanupTaskWorker(coreClient)},
		// Import around the time WG releases game updates, then reload every replica's search cache.
		{"10 10,12 * * *", "update_glossary", UpdateGlossaryWorker(coreClient)},
		{"15 10,12 * * *", "", RefreshGlossaryCacheWorker(coreClient)},
		{"0 0 * * *", "update_averages", UpdateAveragesWorker(coreClient)},
		{"0 9 * * *", "create_snapshot_tasks_NA", CreateSnapshotTasksWorker(coreClient, "NA")},
		{"0 1 * * *", "create_snapshot_tasks_EU", CreateSnapshotTasksWorker(coreClient, "EU")},
		{"0 18 * * *", "create_snapshot_tasks_AS", CreateSnapshotTasksWorker(coreClient, "AS")},
	}
	for _, job := range jobs {
		fn := job.fn
		if job.once != "" {
			fn = once(coreClient, job.once, cronexpr.MustParse(job.cron), job.fn)
		}
		if _, err := s.Add(job.cron, fn); err != nil {
			_ = s.cron.Shutdown()
			return fmt.Errorf("register scheduled task %q: %w", job.cron, err)
		}
	}
	return nil
}

// once runs fn only on the replica that claims this firing first. A firing whose replica
// dies mid-run is not retried, as before.
func once(coreClient core.Client, job string, expr *cronexpr.Expression, fn func()) func() {
	return func() {
		fireAt, ok := cronSlot(expr, time.Now())
		if !ok {
			log.Warn().Str("job", job).Msg("skipped a scheduled job that started outside its minute")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()

		claimed, err := coreClient.Database().ClaimScheduledRun(ctx, job, fireAt, constants.InstanceID)
		if err != nil {
			log.Err(err).Str("job", job).Msg("failed to claim a scheduled job")
			return
		}
		if !claimed {
			log.Debug().Str("job", job).Msg("another replica claimed this scheduled job")
			return
		}
		fn()
	}
}

// cronSlot names the firing a callback running at now belongs to: the latest scheduled time in
// the last 4 minutes. A delayed 09:00 callback running at 09:01 still claims 09:00, so it runs
// unless another replica already did. Every claimed job is scheduled at least 5 minutes apart.
// A callback that fires early, after the clock steps back, belongs to no firing.
func cronSlot(expr *cronexpr.Expression, now time.Time) (time.Time, bool) {
	slot := expr.Next(now.UTC().Add(-4 * time.Minute))
	return slot, !slot.After(now)
}
