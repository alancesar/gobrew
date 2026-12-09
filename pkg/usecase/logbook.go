package usecase

import (
	"context"
	"fmt"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

type (
	// LogbookRepository stores what is recorded for a batch. Each method
	// returns an error wrapping [ErrNotFound] when no batch has the ID.
	LogbookRepository interface {
		// Get returns the log of the batch: the steps in brew-day order, the
		// hop and misc additions by index, the measurements by time, the events
		// by planned start day and the incidents by time, each with its photos
		// by upload. A batch with nothing recorded gives an empty log.
		Get(ctx context.Context, batchID int64) (batch.Log, error)
		BrewLogRepository
		FermentationLogRepository
		IncidentLogRepository
		PackagingLogRepository
	}

	// Logbook records what happens to a batch and compares it with its
	// recipe.
	Logbook struct {
		logs    LogbookRepository
		batches BatchRepository
		recipes RecipeRepository
		photos  PhotoStorage
	}
)

// NewLogbook returns the logbook use case on the repositories, keeping the
// photos of the incidents in the storage.
func NewLogbook(logs LogbookRepository, batches BatchRepository, recipes RecipeRepository, photos PhotoStorage) *Logbook {
	return &Logbook{logs: logs, batches: batches, recipes: recipes, photos: photos}
}

// Get returns the log of the batch, or an error wrapping [ErrNotFound].
func (u *Logbook) Get(ctx context.Context, batchID int64) (batch.Log, error) {
	log, err := u.logs.Get(ctx, batchID)
	if err != nil {
		return batch.Log{}, fmt.Errorf("get log of batch %d: %w", batchID, err)
	}

	return log, nil
}

// Report compares the log of the batch with the recipe version it brews, on
// the day now (see [batch.NewReport]). It returns an error wrapping
// [ErrNotFound] when no batch has the ID.
func (u *Logbook) Report(ctx context.Context, batchID int64, now time.Time) (batch.Report, error) {
	b, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	report, err := batch.NewReport(b, rec, log, now)
	if err != nil {
		return batch.Report{}, fmt.Errorf("report of batch %d: %w", batchID, err)
	}

	return report, nil
}

// batchRecipe returns the batch and the recipe version it brews.
func (u *Logbook) batchRecipe(ctx context.Context, batchID int64) (batch.Batch, recipe.Recipe, error) {
	b, err := u.batches.Get(ctx, batchID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get batch %d: %w", batchID, err)
	}

	rec, err := u.recipes.Get(ctx, b.RecipeID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get recipe %d of batch %d: %w", b.RecipeID, batchID, err)
	}

	return b, rec, nil
}
