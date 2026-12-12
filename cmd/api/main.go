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
	"gobrew/internal/handler/batch"
	"gobrew/internal/handler/calculator"
	"gobrew/internal/handler/catalog"
	"gobrew/internal/handler/equipment"
	"gobrew/internal/handler/logbook"
	"gobrew/internal/handler/recipe"
	"gobrew/internal/objectstore"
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

	storage, err := storageConfig()
	if err != nil {
		return err
	}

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

	photos, err := objectstore.Open(openCtx, storage)
	if err != nil {
		return fmt.Errorf("open object storage: %w", err)
	}

	equipmentUC := usecase.NewEquipment(postgres.NewEquipmentRepository(db))
	batches := postgres.NewBatchRepository(db)
	recipes := postgres.NewRecipeRepository(db)
	recipeUC := usecase.NewRecipe(recipes)
	batchUC := usecase.NewBatch(batches, photos)
	logbookUC := usecase.NewLogbook(postgres.NewLogbookRepository(db), batches, recipes, photos)
	catalogUC := usecase.NewCatalog(postgres.NewCatalogRepository(db))

	api := router.New(logger, router.Routes{
		Catalog:   catalog.NewHandler(responder, catalogUC).Routes(),
		Equipment: equipment.NewHandler(responder, equipmentUC).Routes(),
		Recipes:   recipe.NewHandler(responder, recipeUC, batchUC).Routes(),
		Batches: batch.NewHandler(responder, batchUC, recipeUC,
			batch.WithSubroutes(logbook.NewHandler(responder, logbookUC).Register),
		).Routes(),
		Calculators: calculator.NewHandler(responder).Routes(),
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

// storageConfig reads the object storage from S3_ENDPOINT, S3_ACCESS_KEY,
// S3_SECRET_KEY and S3_BUCKET, all required, and the optional S3_REGION.
func storageConfig() (objectstore.Config, error) {
	cfg := objectstore.Config{
		Endpoint:  os.Getenv("S3_ENDPOINT"),
		Region:    os.Getenv("S3_REGION"),
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
		Bucket:    os.Getenv("S3_BUCKET"),
	}

	required := []struct{ name, value string }{
		{"S3_ENDPOINT", cfg.Endpoint},
		{"S3_ACCESS_KEY", cfg.AccessKey},
		{"S3_SECRET_KEY", cfg.SecretKey},
		{"S3_BUCKET", cfg.Bucket},
	}

	for _, env := range required {
		if env.value == "" {
			return objectstore.Config{}, fmt.Errorf("%s is required", env.name)
		}
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
