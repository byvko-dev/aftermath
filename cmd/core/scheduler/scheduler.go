package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/cufee/aftermath/cmd/core"
	"github.com/cufee/aftermath/internal/log"
	"github.com/go-co-op/gocron/v2"
)

type scheduler struct {
	cron gocron.Scheduler
	jobs []gocron.Job
}

func New() (*scheduler, error) {
	cron, err := gocron.NewScheduler(gocron.WithLocation(time.UTC),
		gocron.WithStopTimeout(20*time.Second))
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
		fn   func()
	}{
		{"*/5 * * * *", RestartTasksWorker(coreClient)},
		{"0 15 * * *", CleanupPubSubWorker(coreClient)},
		// Refresh around the time WG releases game updates.
		{"10 10,12 * * *", UpdateGlossaryWorker(coreClient)},
		{"7 0 * * *", UpdateAveragesWorker(coreClient)},
	}
	for _, job := range jobs {
		if _, err := s.Add(job.cron, job.fn); err != nil {
			_ = s.cron.Shutdown()
			return fmt.Errorf("register scheduled task %q: %w", job.cron, err)
		}
	}
	return nil
}
