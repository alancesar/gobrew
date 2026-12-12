package usecase_test

import (
	"errors"
	"math"
	"testing"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/alcohol"
	"gobrew/pkg/usecase"
)

func TestLogbook_Report(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	for _, m := range []batch.Measurement{
		preBoilMeasurement(),
		{
			Stage:   batch.PitchingStage,
			TakenAt: brewDay(13, 40),
			Point:   batch.OriginalPoint,
			Gravity: new(density.NewInSG(1.051)),
		},
		{
			Stage:   batch.FermentationStage,
			TakenAt: brewDay(9, 0).AddDate(0, 0, 14),
			Point:   batch.FinalPoint,
			Gravity: new(density.NewInSG(1.011)),
		},
	} {
		if _, err := uc.AddMeasurement(ctx, b.ID, m); err != nil {
			t.Fatalf("AddMeasurement(%s) error = %v", m.Point, err)
		}
	}

	report, err := uc.Report(ctx, b.ID, brewDay(10, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if report.Brew.PreBoilVolume.Actual == nil || report.Brew.Efficiency == nil {
		t.Errorf("Report().Brew = %+v, want the pre-boil volume and an efficiency", report.Brew)
	}

	want := alcohol.CalculateStrength(density.NewInSG(1.051), density.NewInSG(1.011))
	if report.Result.AlcoholByVolume.Actual == nil ||
		math.Abs(*report.Result.AlcoholByVolume.Actual-want.AlcoholByVolume) > 1e-9 ||
		report.Result.AlcoholByWeight.Actual == nil ||
		math.Abs(*report.Result.AlcoholByWeight.Actual-want.AlcoholByWeight) > 1e-9 ||
		report.Result.Attenuation.Actual == nil ||
		math.Abs(*report.Result.Attenuation.Actual-want.Attenuation) > 1e-9 {
		t.Errorf("Report().Result = %+v, want strength %+v", report.Result, want)
	}

	if _, err := uc.Report(ctx, -1, brewDay(10, 0)); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Report(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}
