package batch_test

import (
	"math"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/alcohol"
)

func TestNewReport_Result(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	b := batch.Batch{BrewedOn: day(2026, time.November, 28), WortCorrection: 1.04}
	log := wireframeLog()
	log.Measurements = append(log.Measurements, withGravity(batch.Measurement{
		Stage:   batch.FermentationStage,
		TakenAt: onDay(14, 9, 0),
		Point:   batch.FinalPoint,
	}, 1.011))

	got := report(t, b, rec, log, onDay(14, 12, 0)).Result
	wantStrength := alcohol.CalculateStrength(density.NewInSG(1.051), density.NewInSG(1.011))

	assertGravity(t, "OriginalGravity.Planned", &got.OriginalGravity.Planned, stats.Gravity.Original.InSG())
	assertGravity(t, "OriginalGravity.Actual", got.OriginalGravity.Actual, 1.051)
	assertGravity(t, "FinalGravity.Planned", &got.FinalGravity.Planned, stats.Gravity.Final.InSG())
	assertGravity(t, "FinalGravity.Actual", got.FinalGravity.Actual, 1.011)

	assertComparisonFloat(t, "AlcoholByVolume", got.AlcoholByVolume, stats.Strength.AlcoholByVolume, wantStrength.AlcoholByVolume)
	assertComparisonFloat(t, "AlcoholByWeight", got.AlcoholByWeight, stats.Strength.AlcoholByWeight, wantStrength.AlcoholByWeight)
	assertComparisonFloat(t, "Attenuation", got.Attenuation, stats.Strength.Attenuation, wantStrength.Attenuation)
}

func TestNewReport_ResultPending(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	b := batch.Batch{BrewedOn: day(2026, time.November, 28), WortCorrection: 1.04}

	tests := []struct {
		name   string
		log    batch.Log
		wantOG *float64
	}{
		{"empty log", batch.Log{}, nil},
		{"fermentation in progress without final point", wireframeLog(), new(1.051)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := report(t, b, rec, tt.log, onDay(5, 12, 0)).Result

			assertGravity(t, "OriginalGravity.Planned", &got.OriginalGravity.Planned, stats.Gravity.Original.InSG())
			assertGravity(t, "FinalGravity.Planned", &got.FinalGravity.Planned, stats.Gravity.Final.InSG())

			if tt.wantOG == nil {
				if got.OriginalGravity.Actual != nil {
					t.Errorf("OriginalGravity.Actual = %v, want nil", *got.OriginalGravity.Actual)
				}
			} else {
				assertGravity(t, "OriginalGravity.Actual", got.OriginalGravity.Actual, *tt.wantOG)
			}

			if got.FinalGravity.Actual != nil || got.AlcoholByVolume.Actual != nil ||
				got.AlcoholByWeight.Actual != nil || got.Attenuation.Actual != nil {
				t.Errorf("actual values without FinalPoint = %+v, want nil", got)
			}

			if got.AlcoholByVolume.Planned != stats.Strength.AlcoholByVolume ||
				got.AlcoholByWeight.Planned != stats.Strength.AlcoholByWeight ||
				got.Attenuation.Planned != stats.Strength.Attenuation {
				t.Errorf("planned strength = (%v, %v, %v), want %+v",
					got.AlcoholByVolume.Planned, got.AlcoholByWeight.Planned, got.Attenuation.Planned, stats.Strength)
			}
		})
	}
}

func TestNewReport_ResultPlannedOGFallback(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	log := batch.Log{Measurements: []batch.Measurement{
		withGravity(batch.Measurement{
			Stage:   batch.FermentationStage,
			TakenAt: onDay(14, 9, 0),
			Point:   batch.FinalPoint,
		}, 1.011),
	}}

	got := report(t, batch.Batch{}, rec, log, onDay(14, 12, 0)).Result
	want := alcohol.CalculateStrength(stats.Gravity.Original, density.NewInSG(1.011))

	if got.OriginalGravity.Actual != nil {
		t.Errorf("OriginalGravity.Actual = %v, want nil", *got.OriginalGravity.Actual)
	}

	assertGravity(t, "FinalGravity.Actual", got.FinalGravity.Actual, 1.011)
	assertComparisonFloat(t, "AlcoholByVolume", got.AlcoholByVolume, stats.Strength.AlcoholByVolume, want.AlcoholByVolume)
	assertComparisonFloat(t, "AlcoholByWeight", got.AlcoholByWeight, stats.Strength.AlcoholByWeight, want.AlcoholByWeight)
	assertComparisonFloat(t, "Attenuation", got.Attenuation, stats.Strength.Attenuation, want.Attenuation)
}

func TestNewReport_ResultRefractometer(t *testing.T) {
	t.Parallel()

	const wcf = 1.04

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	rawOG := density.NewInBrix(13.0)
	rawFG := density.NewInBrix(6.8)

	log := batch.Log{Measurements: []batch.Measurement{
		{
			Stage:   batch.PitchingStage,
			TakenAt: onDay(0, 13, 40),
			Point:   batch.OriginalPoint,
			Gravity: new(rawOG),
		},
		{
			Stage:   batch.MaturationStage,
			TakenAt: onDay(14, 9, 0),
			Point:   batch.FinalPoint,
			Gravity: new(rawFG),
		},
	}}

	got := report(t, batch.Batch{WortCorrection: wcf}, rec, log, onDay(14, 12, 0)).Result

	wantOG := density.NewInSG(density.FromRefractometer(rawOG.Amount(), wcf).InSG())
	wantFG := density.NewInSG(density.RefractometerCorrection(rawOG, rawFG, wcf).InSG())
	want := alcohol.CalculateStrength(wantOG, wantFG)

	assertGravity(t, "OriginalGravity.Actual", got.OriginalGravity.Actual, wantOG.InSG())
	assertGravity(t, "FinalGravity.Actual", got.FinalGravity.Actual, wantFG.InSG())
	assertComparisonFloat(t, "AlcoholByVolume", got.AlcoholByVolume, stats.Strength.AlcoholByVolume, want.AlcoholByVolume)
	assertComparisonFloat(t, "AlcoholByWeight", got.AlcoholByWeight, stats.Strength.AlcoholByWeight, want.AlcoholByWeight)
	assertComparisonFloat(t, "Attenuation", got.Attenuation, stats.Strength.Attenuation, want.Attenuation)
}

func TestNewReport_ResultDegenerateOG(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	for _, tt := range []struct {
		name string
		og   float64
	}{
		{"water OG 1.000", 1.000},
		{"below water OG", 0.998},
		{"singularity OG 1.775", 1.775},
		{"above singularity OG", 1.800},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			log := batch.Log{Measurements: []batch.Measurement{
				withGravity(batch.Measurement{
					Stage:   batch.PitchingStage,
					TakenAt: onDay(0, 13, 40),
					Point:   batch.OriginalPoint,
				}, tt.og),
				withGravity(batch.Measurement{
					Stage:   batch.FermentationStage,
					TakenAt: onDay(14, 9, 0),
					Point:   batch.FinalPoint,
				}, 1.010),
			}}

			got := report(t, batch.Batch{}, rec, log, onDay(14, 12, 0)).Result

			if got.AlcoholByVolume.Actual != nil || got.AlcoholByWeight.Actual != nil || got.Attenuation.Actual != nil {
				t.Errorf("degenerate OG %v gave actual strength (%v, %v, %v), want nil",
					tt.og, got.AlcoholByVolume.Actual, got.AlcoholByWeight.Actual, got.Attenuation.Actual)
			}
		})
	}
}

func assertComparisonFloat(t *testing.T, name string, got batch.Comparison[float64], wantPlanned, wantActual float64) {
	t.Helper()

	if math.Abs(got.Planned-wantPlanned) > 1e-9 {
		t.Errorf("%s.Planned = %v, want %v", name, got.Planned, wantPlanned)
	}

	if got.Actual == nil {
		t.Fatalf("%s.Actual = nil, want %v", name, wantActual)
	}

	if math.Abs(*got.Actual-wantActual) > 1e-9 {
		t.Errorf("%s.Actual = %v, want %v", name, *got.Actual, wantActual)
	}
}
