package usecase_test

import (
	"errors"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/usecase"
)

func TestLogbook(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	start := brewDay(7, 40)
	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.MashStage, StartedAt: start}); err != nil {
		t.Fatalf("SaveStep() error = %v", err)
	}

	done := batch.StepLog{Stage: batch.MashStage, StartedAt: start, CompletedAt: start.Add(time.Hour)}
	if err := uc.SaveStep(ctx, b.ID, done); err != nil {
		t.Fatalf("SaveStep(completed) error = %v", err)
	}

	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.FermentationStage, StartedAt: start}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveStep(fermentation) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: 0, AddedAt: brewDay(10, 15)}); err != nil {
		t.Fatalf("SaveHopAddition() error = %v", err)
	}

	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: 1, AddedAt: brewDay(10, 15)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveHopAddition(dry hop) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if m, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); err != nil || m.ID == 0 {
		t.Fatalf("AddMeasurement() = ID %d, %v; want an ID", m.ID, err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.Steps) != 1 || log.Steps[0].Status() != batch.DoneStep || len(log.HopAdditions) != 1 || len(log.Measurements) != 1 {
		t.Errorf("Get() = %+v, want one completed step, one addition and one measurement", log)
	}
}

func TestLogbook_MiscAddition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: 0, AddedAt: brewDay(11, 0)}); err != nil {
		t.Fatalf("SaveMiscAddition() error = %v", err)
	}

	if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: 1, AddedAt: brewDay(8, 0)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveMiscAddition(mash misc) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if err := uc.SaveMiscAddition(ctx, -1, batch.MiscAddition{Misc: 0, AddedAt: brewDay(11, 0)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMiscAddition(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.MiscAdditions) != 1 || log.MiscAdditions[0].Misc != 0 {
		t.Errorf("Get().MiscAdditions = %+v, want misc 0", log.MiscAdditions)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); err != nil {
		t.Errorf("DeleteMiscAddition() error = %v", err)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbook_Measurement(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	preBoil, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement())
	if err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddMeasurement(pre-boil again) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if _, err := uc.AddMeasurement(ctx, b.ID, batch.Measurement{Stage: batch.MashStage}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddMeasurement(invalid) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	preBoil.Volume = new(volume.NewInLiter(28))
	if err := uc.UpdateMeasurement(ctx, b.ID, preBoil); err != nil {
		t.Errorf("UpdateMeasurement(same point) error = %v", err)
	}

	if err := uc.UpdateMeasurement(ctx, b.ID, batch.Measurement{Stage: batch.MashStage, TakenAt: brewDay(8, 0), Description: "pH"}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMeasurement(no ID) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.AddMeasurement(ctx, -1, preBoilMeasurement()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddMeasurement(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, preBoil.ID); err != nil {
		t.Errorf("DeleteMeasurement() error = %v", err)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, preBoil.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMeasurement(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteStep(not started) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteHopAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteHopAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func preBoilMeasurement() batch.Measurement {
	return batch.Measurement{
		Stage:   batch.LauteringStage,
		TakenAt: brewDay(9, 50),
		Point:   batch.PreBoilPoint,
		Volume:  new(volume.NewInLiter(28.4)),
		Gravity: new(density.NewInSG(1.041)),
	}
}
