package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gobrew/internal/handler"
	"gobrew/internal/handler/catalog"
	"gobrew/internal/repository/postgres"
	"gobrew/internal/router"
	"gobrew/pkg/usecase"
)

const (
	defaultAPIAddr = ":8080"

	openTimeout       = 10 * time.Second
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("api exited", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	apiAddr := envOrDefault("API_ADDR", defaultAPIAddr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	openCtx, cancelOpen := context.WithTimeout(ctx, openTimeout)
	defer cancelOpen()

	db, err := postgres.Open(openCtx, databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Error("close database", "error", closeErr)
		}
	}()

	responder := handler.NewResponder(logger)
	catalogUC := usecase.NewCatalog(postgres.NewCatalogRepository(db))

	api := router.New(logger, router.Routes{
		Catalog: catalog.NewHandler(responder, catalogUC).Routes(),
	})

	server := &http.Server{
		Addr:              apiAddr,
		Handler:           api,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()

		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Error("shut down api server", "error", shutdownErr)
		}
	}()

	logger.Info("api listening", "addr", apiAddr)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve api: %w", err)
	}

	return nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
