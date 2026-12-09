package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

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

func TestLogbookRepository_MiscAddition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, rec, b := logbookOf(t)

	fining := slices.IndexFunc(rec.Misc, func(m recipe.Misc) bool { return m.Use == recipe.BoilMisc })
	for _, at := range []time.Time{brewTime(10, 55), brewTime(11, 0)} { // the second replaces the first
		if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: fining, AddedAt: at}); err != nil {
			t.Fatalf("SaveMiscAddition() error = %v", err)
		}
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.MiscAdditions) != 1 || got.MiscAdditions[0].Misc != fining ||
		!got.MiscAdditions[0].AddedAt.Equal(brewTime(11, 0)) {
		t.Errorf("Get().MiscAdditions = %+v, want misc %d at 11:00", got.MiscAdditions, fining)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, fining); err != nil {
		t.Errorf("DeleteMiscAddition() error = %v", err)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, fining); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(again) error = %v, want %v", err, usecase.ErrNotFound)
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

func describe(m batch.Measurement) string {
	return m.Description + " " + m.TakenAt.Format(time.RFC3339)
}
