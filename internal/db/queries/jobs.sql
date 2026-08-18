-- name: CreateJob :one
INSERT INTO jobs (type, payload, run_at, max_attempts)
VALUES (
    sqlc.arg('type'),
    COALESCE(sqlc.narg('payload')::jsonb, '{}'::jsonb),
    COALESCE(sqlc.narg('run_at')::timestamptz, now()),
    COALESCE(sqlc.narg('max_attempts')::int, 3)
)
RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs
where id = $1;

-- name: GetPendingJobs :many
SELECT * FROM jobs
WHERE status = 'PENDING' 
AND run_at <= now()
ORDER BY run_at ASC
LIMIT $1;

-- name: RunJob :one
UPDATE jobs
SET 
    status = 'RUNNING', 
    started_at = now(),
    updated_at = now(),
    attempts = attempts + 1
WHERE id = $1 AND status = 'PENDING'
RETURNING *;

-- name: MarkJobsAsCompleted :exec
UPDATE jobs
SET 
    status = 'COMPLETED', 
    completed_at = now(),
    updated_at = now()
WHERE id = $1
AND status = 'RUNNING';

-- name: MarkJobsAsFailed :exec
UPDATE jobs
SET 
    status = 'FAILED', 
    updated_at = now()
WHERE id = $1
AND status = 'RUNNING';

