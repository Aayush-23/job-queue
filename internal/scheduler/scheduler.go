package scheduler

import (
	"context"
	"log/slog"
	"time"

	db "github.com/aayush-23/job-queue/internal/db/generated"
	"github.com/aayush-23/job-queue/internal/queue"
)

type Scheduler struct {
	queries   *db.Queries
	logger    *slog.Logger
	interval  time.Duration
	batchSize int
	queue     *queue.Queue
}

func NewScheduler(queries *db.Queries, logger *slog.Logger, interval time.Duration, batchSize int, queue *queue.Queue) *Scheduler {
	return &Scheduler{
		queries:   queries,
		logger:    logger,
		interval:  interval,
		batchSize: batchSize,
		queue:     queue,
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.poll(ctx)

	for {
		select {
		case <-ticker.C:
			s.poll(ctx)
		case <-ctx.Done():
			s.logger.Info("scheduler stopped")
			return
		}
	}

}

func (s *Scheduler) poll(ctx context.Context) {
	jobs, err := s.queries.GetPendingJobs(ctx, int32(s.batchSize))

	if err != nil {
		s.logger.Error("failed to get pending jobs", "error", err)
		return
	}

	for _, job := range jobs {
		err = s.queue.Enqueue(ctx, job)

		if err != nil {
			s.logger.Error("failed to enqueue job", "error", err)
		}
	}
}
