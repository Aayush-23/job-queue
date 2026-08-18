package queue

import (
	"context"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type Queue struct {
	jobs chan db.Job
}

func NewQueue(size int) *Queue {
	return &Queue{
		jobs: make(chan db.Job, size),
	}
}

func (q *Queue) Enqueue(ctx context.Context, job db.Job) error {
	select {
	case q.jobs <- job:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *Queue) Dequeue(ctx context.Context) (db.Job, error) {
	select {
	case job := <-q.jobs:
		return job, nil

	case <-ctx.Done():
		return db.Job{}, ctx.Err()
	}
}
