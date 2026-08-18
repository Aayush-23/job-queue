package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type EmailHandler struct {
	logger *slog.Logger
}

func NewEmailHandler(logger *slog.Logger) *EmailHandler {
	return &EmailHandler{logger: logger}
}

type emailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (handler *EmailHandler) HandleJob(ctx context.Context, job db.Job) error {
	var payload emailPayload

	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	handler.logger.Info("sending email", "to", payload.To, "subject", payload.Subject)

	return simulateWork(ctx, 10*time.Second)
}
