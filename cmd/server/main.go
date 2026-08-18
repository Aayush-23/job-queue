package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aayush-23/job-queue/internal/api"
	"github.com/aayush-23/job-queue/internal/config"
	db "github.com/aayush-23/job-queue/internal/db/generated"
	"github.com/aayush-23/job-queue/internal/scheduler"
	"github.com/aayush-23/job-queue/internal/worker"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	config, err := config.Load()
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err != nil {
		logger.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, config.DatabaseURL)

	if err != nil {
		logger.Error("Failed to create database pool", "error", err)
		os.Exit(1)
	}

	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		logger.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}

	logger.Info("Database connected successfully")

	queries := db.New(pool)
	handler := api.NewHandler(queries, logger)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /jobs", handler.CreateJob)
	mux.HandleFunc("GET /jobs/{id}", handler.GetJob)

	server := &http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf(":%s", config.Port),
	}

	logger.Info("Starting server", "address", server.Addr)

	printHandler := worker.NewPrintHandler(logger)
	handlers := map[string]worker.JobHandler{
		"print": printHandler,
	}

	worker := worker.NewWorker(logger, queries, handlers)

	scheduler := scheduler.NewScheduler(queries, logger, 1*time.Second, 10, worker)

	go scheduler.Run(ctx)

	if err := server.ListenAndServe(); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}

}
