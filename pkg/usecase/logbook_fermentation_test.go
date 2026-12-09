package usecase_test

import (
	"errors"
	"testing"

	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

func TestLogbook_Event(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	pitch, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent, StartedAt: brewDay(13, 55), Hydrated: true})
	if err != nil {
		t.Fatalf("AddEvent(pitch) error = %v", err)
	}

	if _, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddEvent(pitch again) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	dryHop, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: new(1)})
	if err != nil {
		t.Fatalf("AddEvent(dry hop) error = %v", err)
	}

	if _, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.DryHopEvent, Hop: new(0)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddEvent(boil hop) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	dryHop.StartedAt = brewDay(9, 0).AddDate(0, 0, 7)
	if err := uc.UpdateEvent(ctx, b.ID, dryHop); err != nil {
		t.Errorf("UpdateEvent(same hop) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.Events) != 2 || !log.Events[1].StartedAt.Equal(dryHop.StartedAt) {
		t.Errorf("Get().Events = %+v, want the pitch and the dry hop started", log.Events)
	}

	if err := uc.UpdateEvent(ctx, b.ID, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateEvent(no ID) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.AddEvent(ctx, -1, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddEvent(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); err != nil {
		t.Errorf("DeleteEvent() error = %v", err)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteEvent(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}
