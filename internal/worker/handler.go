package worker

import (
	"context"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type JobHandler interface {
	HandleJob(ctx context.Context, job db.Job) error
}
