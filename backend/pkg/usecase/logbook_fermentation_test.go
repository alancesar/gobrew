package usecase_test

import (
	"errors"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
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

func TestLogbook_Maturation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	started := batch.Date(brewDay(0, 0).AddDate(0, 0, 14))
	m := batch.Maturation{
		Vessel:      batch.BarrelVessel,
		Barrel:      "Carvalho americano · 2º uso bourbon",
		StartedOn:   started,
		Days:        30,
		Temperature: new(temperature.NewInCelsius(14)),
		Notes:       "Trasfega com CO₂.",
	}

	if err := uc.SaveMaturation(ctx, b.ID, m); err != nil {
		t.Fatalf("SaveMaturation() error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if log.Maturation == nil || log.Maturation.Vessel != batch.BarrelVessel || log.Maturation.Days != 30 {
		t.Errorf("Get().Maturation = %+v, want barrel maturation", log.Maturation)
	}

	report, err := uc.Report(ctx, b.ID, started.AddDate(0, 0, 10))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if !report.Maturation.Active || report.Maturation.Status != batch.CurrentStep {
		t.Errorf("Report().Maturation = Active:%v Status:%q, want true and current",
			report.Maturation.Active, report.Maturation.Status)
	}

	if err := uc.SaveMaturation(ctx, b.ID, batch.Maturation{}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveMaturation(empty) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if err := uc.SaveMaturation(ctx, -1, m); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMaturation(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMaturation(ctx, b.ID); err != nil {
		t.Errorf("DeleteMaturation() error = %v", err)
	}

	if err := uc.DeleteMaturation(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMaturation(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbook_MaturationAddition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	addedAt := brewDay(9, 0).AddDate(0, 0, 15)
	vanilla, err := uc.AddMaturationAddition(ctx, b.ID, batch.MaturationAddition{
		Misc:    new(2),
		AddedAt: addedAt,
	})
	if err != nil {
		t.Fatalf("AddMaturationAddition(secondary misc) error = %v", err)
	}

	coffee, err := uc.AddMaturationAddition(ctx, b.ID, batch.MaturationAddition{
		Name:    "Café cold brew",
		Amount:  200,
		Unit:    recipe.MilliliterMisc,
		AddedAt: addedAt.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("AddMaturationAddition(ad-hoc) error = %v", err)
	}

	if _, err := uc.AddMaturationAddition(ctx, b.ID, batch.MaturationAddition{Misc: new(0), AddedAt: addedAt}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddMaturationAddition(boil misc) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	vanilla.RemovedAt = addedAt.AddDate(0, 0, 7)
	if err := uc.UpdateMaturationAddition(ctx, b.ID, vanilla); err != nil {
		t.Errorf("UpdateMaturationAddition() error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.MaturationAdditions) != 2 || !log.MaturationAdditions[0].RemovedAt.Equal(vanilla.RemovedAt) {
		t.Errorf("Get().MaturationAdditions = %+v, want vanilla removed and coffee", log.MaturationAdditions)
	}

	if err := uc.UpdateMaturationAddition(ctx, b.ID, batch.MaturationAddition{Name: "Café", AddedAt: addedAt}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMaturationAddition(no ID) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.AddMaturationAddition(ctx, -1, batch.MaturationAddition{Name: "Café", AddedAt: addedAt}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddMaturationAddition(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMaturationAddition(ctx, b.ID, coffee.ID); err != nil {
		t.Errorf("DeleteMaturationAddition() error = %v", err)
	}

	if err := uc.DeleteMaturationAddition(ctx, b.ID, coffee.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMaturationAddition(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}
