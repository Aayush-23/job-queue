package worker

import (
	"context"
	"time"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type JobHandler interface {
	HandleJob(ctx context.Context, job db.Job) error
}

func simulateWork(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}
