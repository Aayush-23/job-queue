package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type PrintHandler struct {
	logger *slog.Logger
}

func NewPrintHandler(logger *slog.Logger) *PrintHandler {
	return &PrintHandler{logger: logger}
}

type printPayload struct {
	Message string `json:"message"`
}

func (handler *PrintHandler) HandleJob(ctx context.Context, job db.Job) error {
	var payload printPayload

	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	handler.logger.Info("Printing message", "message", payload.Message)

	return simulateWork(ctx, 5*time.Second)
}
