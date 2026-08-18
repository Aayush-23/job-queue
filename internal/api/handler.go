package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/aayush-23/job-queue/internal/db/generated"
)

type Handler struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewHandler(queries *db.Queries, logger *slog.Logger) *Handler {
	return &Handler{
		queries: queries,
		logger:  logger,
	}
}

func (handler *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req CreateJobRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Type == "" {
		writeError(w, http.StatusBadRequest, "type is required")
		return
	}

	params := db.CreateJobParams{
		Type:    req.Type,
		Payload: req.Payload,
	}
	if req.RunAt != nil {
		params.RunAt = pgtype.Timestamptz{Time: req.RunAt.UTC(), Valid: true}
	}
	if req.MaxAttempts != nil {
		maxAttempts := int32(*req.MaxAttempts)
		params.MaxAttempts = &maxAttempts
	}

	job, err := handler.queries.CreateJob(r.Context(), params)

	if err != nil {
		handler.logger.Error("failed to create job", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create job")
		return
	}

	writeJSON(w, http.StatusCreated, jobToResponse(job))

}

func (handler *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	jobId := r.PathValue("id")

	id, err := uuid.Parse(jobId)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid job id")
		return
	}

	job, err := handler.queries.GetJob(r.Context(), id)

	if err != nil {
		handler.logger.Error("failed to get job", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to get job")
		return
	}

	writeJSON(w, http.StatusOK, job)
}
