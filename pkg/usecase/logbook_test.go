package usecase_test

import (
	"errors"
	"testing"

	"gobrew/pkg/usecase"
)

func TestLogbook_Report(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	report, err := uc.Report(ctx, b.ID, brewDay(10, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if report.Brew.PreBoilVolume.Actual == nil || report.Brew.Efficiency == nil {
		t.Errorf("Report().Brew = %+v, want the pre-boil volume and an efficiency", report.Brew)
	}

	if _, err := uc.Report(ctx, -1, brewDay(10, 0)); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Report(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}
