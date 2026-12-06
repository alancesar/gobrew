package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/usecase"
)

func TestLogbookRepository(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, rec, b := logbookOf(t)

	// Saved out of brew-day order, and the mash twice.
	steps := []batch.StepLog{
		{Stage: batch.MashStage, StartedAt: brewTime(8, 15)},
		{Stage: batch.PreparationStage, StartedAt: brewTime(7, 40), CompletedAt: brewTime(8, 0)},
		{Stage: batch.MashStage, StartedAt: brewTime(8, 15), CompletedAt: brewTime(9, 30)},
	}
	for _, s := range steps {
		if err := uc.SaveStep(ctx, b.ID, s); err != nil {
			t.Fatalf("SaveStep(%s) error = %v", s.Stage, err)
		}
	}

	boil := slices.IndexFunc(rec.Hops, func(h recipe.Hop) bool { return h.Application.Type == hop.BoilApplication })
	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: boil, AddedAt: brewTime(10, 15)}); err != nil {
		t.Fatalf("SaveHopAddition() error = %v", err)
	}

	pH, preBoil := mashPH(), preBoilReading()
	for _, m := range []*batch.Measurement{&preBoil, &pH} {
		stored, err := uc.AddMeasurement(ctx, b.ID, *m)
		if err != nil {
			t.Fatalf("AddMeasurement(%s) error = %v", m.Description, err)
		}

		*m = stored
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.Steps) != 2 || got.Steps[0].Stage != batch.PreparationStage || got.Steps[1].Status() != batch.DoneStep {
		t.Errorf("Get().Steps = %+v, want preparation, then the completed mash", got.Steps)
	}

	if len(got.HopAdditions) != 1 || got.HopAdditions[0].Hop != boil || !got.HopAdditions[0].AddedAt.Equal(brewTime(10, 15)) {
		t.Errorf("Get().HopAdditions = %+v, want hop %d at 10:15", got.HopAdditions, boil)
	}

	if len(got.Measurements) != 2 {
		t.Fatalf("Get().Measurements has %d, want 2", len(got.Measurements))
	}

	assertMeasurement(t, got.Measurements[0], pH)
	assertMeasurement(t, got.Measurements[1], preBoil)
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

	if _, err := repository.CreateMeasurement(ctx, -1, mashPH()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateMeasurement(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbookRepository_UpdateDelete(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, _, b := logbookOf(t)
	_, _, other := logbookOf(t)

	m, err := uc.AddMeasurement(ctx, b.ID, preBoilReading())
	if err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	// Clear the volume, record a refractometer reading instead.
	m.Volume, m.Gravity = nil, new(density.NewInBrix(10.4))
	if err := uc.UpdateMeasurement(ctx, b.ID, m); err != nil {
		t.Fatalf("UpdateMeasurement() error = %v", err)
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertMeasurement(t, got.Measurements[0], m)

	if err := uc.UpdateMeasurement(ctx, other.ID, m); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMeasurement(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, other.ID, m.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMeasurement(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, m.ID); err != nil {
		t.Errorf("DeleteMeasurement() error = %v", err)
	}

	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.BoilStage, StartedAt: brewTime(10, 15)}); err != nil {
		t.Fatalf("SaveStep() error = %v", err)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); err != nil {
		t.Errorf("DeleteStep() error = %v", err)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteStep(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteHopAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteHopAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || len(got.Steps)+len(got.Measurements) != 0 {
		t.Errorf("Get() after deletes = %+v, %v; want an empty log", got, err)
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

	if err := usecase.NewBatch(postgres.NewBatchRepository(db)).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with a log) error = %v", err)
	}

	if _, err := uc.Get(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(deleted batch) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

// logbookOf returns the logbook use case, a stored recipe and a batch of it.
func logbookOf(t *testing.T) (*usecase.Logbook, recipe.Recipe, batch.Batch) {
	t.Helper()

	db := open(t)
	recipeRepository := postgres.NewRecipeRepository(db)
	batchRepository := postgres.NewBatchRepository(db)

	rec, b := usedRecipe(t, usecase.NewRecipe(recipeRepository), usecase.NewBatch(batchRepository))

	return usecase.NewLogbook(postgres.NewLogbookRepository(db), batchRepository, recipeRepository), rec, b
}

// mashPH is a measurement at 0 °C, which must not read back as NULL.
func mashPH() batch.Measurement {
	return batch.Measurement{
		Stage:       batch.MashStage,
		TakenAt:     brewTime(8, 45),
		Description: "pH da mostura",
		Temperature: new(temperature.NewInCelsius(0)),
		PH:          new(5.4),
	}
}

func preBoilReading() batch.Measurement {
	return batch.Measurement{
		Stage:       batch.LauteringStage,
		TakenAt:     brewTime(9, 50),
		Point:       batch.PreBoilPoint,
		Description: "Pré-fervura",
		Volume:      new(volume.NewInLiter(28.4)),
		Gravity:     new(density.NewInSG(1.041)),
	}
}

func assertMeasurement(t *testing.T, got, want batch.Measurement) {
	t.Helper()

	if got.ID != want.ID || got.Stage != want.Stage || !got.TakenAt.Equal(want.TakenAt) ||
		got.Point != want.Point || got.Description != want.Description ||
		!sameValue(got.Volume, want.Volume, volume.Volume.InLiters) ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.PH, want.PH, func(v float64) float64 { return v }) ||
		!sameValue(got.Gravity, want.Gravity, density.Density.Amount) ||
		(got.Gravity != nil && got.Gravity.Unit() != want.Gravity.Unit()) {
		t.Errorf("measurement = %s, want %s", describe(got), describe(want))
	}
}

// sameValue reports whether a and b are both nil, or both set to the same
// value.
func sameValue[T any](a, b *T, value func(T) float64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return same(value(*a), value(*b))
}

func describe(m batch.Measurement) string {
	return m.Description + " " + m.TakenAt.Format(time.RFC3339)
}

// brewTime returns a time on the brew day of the screens, 28 Nov 2026.
func brewTime(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
