package worker

import (
	"context"
	"log/slog"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type Worker struct {
	logger   *slog.Logger
	queries  *db.Queries
	handlers map[string]JobHandler
}

func NewWorker(logger *slog.Logger, queries *db.Queries, handlers map[string]JobHandler) *Worker {
	return &Worker{
		logger:   logger,
		queries:  queries,
		handlers: handlers,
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
