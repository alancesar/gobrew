package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
	"gobrew/pkg/usecase"
)

type (
	// noPhotos is a photo storage that holds nothing: the repository tests
	// do not upload.
	noPhotos struct{}
)

func (noPhotos) PresignUpload(context.Context, string, string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{}, nil
}

func (noPhotos) PresignDownload(context.Context, string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{}, nil
}

func (noPhotos) Stat(context.Context, string) (string, error) {
	return "", usecase.ErrNotFound
}

func (noPhotos) Delete(context.Context, ...string) error {
	return nil
}

func (noPhotos) DeletePrefix(context.Context, string) error {
	return nil
}

func TestLogbookRepository_UnknownBatch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := postgres.NewLogbookRepository(open(t))

	if _, err := repository.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	step := batch.StepLog{Stage: batch.MashStage, StartedAt: brewTime(8, 15)}
	if err := repository.SaveStep(ctx, -1, step); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveStep(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	addition := batch.HopAddition{AddedAt: brewTime(10, 15)}
	if err := repository.SaveHopAddition(ctx, -1, addition); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveHopAddition(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveMiscAddition(ctx, -1, batch.MiscAddition{AddedAt: brewTime(11, 0)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMiscAddition(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := repository.CreateMeasurement(ctx, -1, mashPH()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateMeasurement(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := repository.CreateEvent(ctx, -1, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateEvent(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveMaturation(ctx, -1, batch.Maturation{Days: 14}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMaturation(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.DeleteMaturation(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMaturation(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := repository.CreateMaturationAddition(ctx, -1, batch.MaturationAddition{Name: "Baunilha", AddedAt: brewTime(12, 0)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateMaturationAddition(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveConditioning(ctx, -1, batch.Conditioning{Days: 7}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveConditioning(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.DeleteConditioning(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteConditioning(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveTasting(ctx, -1, batch.Tasting{Overall: new(4.3)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveTasting(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.DeleteTasting(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteTasting(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbookRepository_DeleteBatch(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilReading()); err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with a log) error = %v", err)
	}

	if _, err := uc.Get(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(deleted batch) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func getLog(t *testing.T, uc *usecase.Logbook, batchID int64) batch.Log {
	t.Helper()

	log, err := uc.Get(t.Context(), batchID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	return log
}

// logbookOf returns the logbook use case, a stored recipe and a batch of it.
func logbookOf(t *testing.T) (*usecase.Logbook, recipe.Recipe, batch.Batch) {
	t.Helper()

	db := open(t)
	recipeRepository := postgres.NewRecipeRepository(db)
	batchRepository := postgres.NewBatchRepository(db)

	rec, b := usedRecipe(t, usecase.NewRecipe(recipeRepository), usecase.NewBatch(batchRepository, noPhotos{}))

	return usecase.NewLogbook(postgres.NewLogbookRepository(db), batchRepository, recipeRepository, noPhotos{}), rec, b
}

// sameValue reports whether a and b are both nil, or both set to the same
// value.
func sameValue[T any](a, b *T, value func(T) float64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return same(value(*a), value(*b))
}

// brewTime returns a time on the brew day of the screens, 28 Nov 2026.
func brewTime(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
