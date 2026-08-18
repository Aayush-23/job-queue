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
	"github.com/aayush-23/job-queue/internal/queue"
	"github.com/aayush-23/job-queue/internal/scheduler"
	"github.com/aayush-23/job-queue/internal/worker"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lmittmann/tint"
)

func main() {
	config, err := config.Load()
	ctx := context.Background()
	logger := slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		AddSource:  true,
		TimeFormat: time.TimeOnly,
	}))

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
	emailHandler := worker.NewEmailHandler(logger)

	handlers := map[string]worker.JobHandler{
		"print":      printHandler,
		"send_email": emailHandler,
	}
	queue := queue.NewQueue(100)

	worker := worker.NewWorker(logger, queries, handlers, queue)

	scheduler := scheduler.NewScheduler(queries, logger, 1*time.Second, 10, queue)

	go scheduler.Run(ctx)
	go worker.Start(ctx)

	if err := server.ListenAndServe(); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}

}
