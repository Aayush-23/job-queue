package api

import (
	"encoding/json"
	"time"
)

type CreateJobRequest struct {
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	RunAt       *time.Time      `json:"run_at"`
	MaxAttempts *int            `json:"max_attempts"`
}
