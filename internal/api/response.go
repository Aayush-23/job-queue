package api

import (
	"encoding/json"
	"net/http"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type errorResponse struct {
	Error string `json:"error"`
}

type JobResponse struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	MaxAttempts int32           `json:"max_attempts"`
	Status      string          `json:"status"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func jobToResponse(job db.Job) JobResponse {
	return JobResponse{
		ID:          job.ID.String(),
		Type:        job.Type,
		Payload:     job.Payload,
		MaxAttempts: job.MaxAttempts,
		Status:      string(job.Status),
	}
}
