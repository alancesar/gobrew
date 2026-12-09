package postgres_test

import (
	"errors"
	"slices"
	"testing"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/usecase"
)

func TestLogbookRepository_Events(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, rec, b := logbookOf(t)
	_, _, other := logbookOf(t)

	dryHopIndex := slices.IndexFunc(rec.Hops, func(h recipe.Hop) bool {
		return h.Application.Type == hop.DryHoppingApplication
	})

	// Added out of order: the cold crash, a dry hop, then the pitch at 0 °C.
	coldCrash := batch.Event{
		Kind: batch.ColdCrashEvent, StartDay: 11, EndDay: 13, Description: "2 °C por 3 dias",
		Temperature: new(temperature.NewInCelsius(2)),
	}
	dryHop := batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: &dryHopIndex}
	pitch := batch.Event{
		Kind: batch.PitchEvent, StartedAt: brewTime(13, 55), EndedAt: brewTime(13, 55),
		Temperature: new(temperature.NewInCelsius(0)), Quantity: mass.NewInGram(23), Generation: 1, Hydrated: true,
	}

	for _, e := range []*batch.Event{&coldCrash, &dryHop, &pitch} {
		stored, err := uc.AddEvent(ctx, b.ID, *e)
		if err != nil {
			t.Fatalf("AddEvent(%s) error = %v", e.Kind, err)
		}

		*e = stored
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.Events) != 3 {
		t.Fatalf("Get().Events has %d, want 3", len(got.Events))
	}

	assertEvent(t, got.Events[0], pitch)
	assertEvent(t, got.Events[1], dryHop)
	assertEvent(t, got.Events[2], coldCrash)

	// A second pitch breaks the unique index, past the use case.
	repository := postgres.NewLogbookRepository(db)
	if _, err := repository.CreateEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent}); err == nil {
		t.Error("CreateEvent(second pitch) error = nil, want a unique violation")
	}

	dryHop.StartedAt = brewTime(9, 0).AddDate(0, 0, 7)
	if err := uc.UpdateEvent(ctx, b.ID, dryHop); err != nil {
		t.Fatalf("UpdateEvent() error = %v", err)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || !got.Events[1].StartedAt.Equal(dryHop.StartedAt) {
		t.Errorf("Get() after UpdateEvent = %+v, %v; want the dry hop started", got.Events, err)
	}

	if err := uc.UpdateEvent(ctx, other.ID, dryHop); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, other.ID, pitch.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); err != nil {
		t.Errorf("DeleteEvent() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with events) error = %v", err)
	}
}

func assertEvent(t *testing.T, got, want batch.Event) {
	t.Helper()

	if got.ID != want.ID || got.Kind != want.Kind || got.StartDay != want.StartDay || got.EndDay != want.EndDay ||
		!got.StartedAt.Equal(want.StartedAt) || !got.EndedAt.Equal(want.EndedAt) ||
		got.Description != want.Description ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.Hop, want.Hop, func(i int) float64 { return float64(i) }) ||
		!same(got.Quantity.InGrams(), want.Quantity.InGrams()) ||
		got.Generation != want.Generation || got.Hydrated != want.Hydrated {
		t.Errorf("event = %+v, want %+v", got, want)
	}
}
