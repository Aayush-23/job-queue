package worker

import (
	"context"
	"log/slog"

	db "github.com/aayush-23/job-queue/internal/db/generated"
	"github.com/aayush-23/job-queue/internal/queue"
)

type Worker struct {
	logger   *slog.Logger
	queries  *db.Queries
	handlers map[string]JobHandler
	queue    *queue.Queue
}

func NewWorker(logger *slog.Logger, queries *db.Queries, handlers map[string]JobHandler, queue *queue.Queue) *Worker {
	return &Worker{
		logger:   logger,
		queries:  queries,
		handlers: handlers,
		queue:    queue,
	}
}

func (w *Worker) Start(ctx context.Context) {
	for {
		job, err := w.queue.Dequeue(ctx)

		if err != nil {
			w.logger.Error("failed to dequeue job", "error", err)
			return
		}

		w.Execute(ctx, &job)
	}
}

func (w *Worker) Execute(ctx context.Context, job *db.Job) {
	updatedJob, err := w.queries.RunJob(ctx, job.ID)

	if err != nil {
		w.logger.Error("failed to run job", "error", err)
		return
	}

	handler, ok := w.handlers[updatedJob.Type]

	if !ok {
		w.logger.Error("no handler found for job type", "type", updatedJob.Type)

		w.queries.MarkJobsAsFailed(ctx, updatedJob.ID)
		return
	}

	err = handler.HandleJob(ctx, updatedJob)

	if err != nil {
		w.logger.Error("failed to handle job", "error", err)

		w.queries.MarkJobsAsFailed(ctx, updatedJob.ID)
		return
	}

	if err := w.queries.MarkJobsAsCompleted(ctx, updatedJob.ID); err != nil {
		w.logger.Error("failed to mark job as completed", "error", err)
		return
	}

	w.logger.Info("job completed", "job_id", updatedJob.ID)
}
