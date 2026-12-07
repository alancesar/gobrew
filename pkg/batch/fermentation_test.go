package batch_test

import (
	"math"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
)

func TestNewReport_FermentationReadings(t *testing.T) {
	t.Parallel()

	b := batch.Batch{BrewedOn: day(2026, time.November, 28), WortCorrection: 1.04}
	fermentation := report(t, b, paleAle(), wireframeLog(), onDay(5, 12, 0)).Fermentation

	// Terrill's formula; the screen shows 1.034, 1.023, 1.017, 1.015, 1.014.
	wantSG := []float64{1.051, 1.0335, 1.0226, 1.0163, 1.0141, 1.01345}
	if len(fermentation.Readings) != len(wantSG) {
		t.Fatalf("Readings has %d readings, want %d", len(fermentation.Readings), len(wantSG))
	}

	for i, r := range fermentation.Readings {
		if r.Day != i {
			t.Errorf("Readings[%d].Day = %d, want %d", i, r.Day, i)
		}

		if math.Abs(r.SG.InSG()-wantSG[i]) > 0.0001 {
			t.Errorf("Readings[%d].SG = %.5f, want %.4f", i, r.SG.InSG(), wantSG[i])
		}
	}

	assertGravity(t, "Gravity", fermentation.Gravity, fermentation.Readings[5].SG.InSG())

	if a := fermentation.Attenuation.Actual; a == nil || math.Abs(*a-0.73) > 0.01 {
		t.Errorf("Attenuation.Actual = %v, want 0.73", a)
	}

	if abv := fermentation.Alcohol.Actual; abv == nil || math.Abs(*abv-0.050) > 0.001 {
		t.Errorf("Alcohol.Actual = %v, want 0.050", abv)
	}

	if fermentation.Attenuation.Planned != 0.8 {
		t.Errorf("Attenuation.Planned = %v, want 0.8", fermentation.Attenuation.Planned)
	}
}

func TestNewReport_FermentationTemperature(t *testing.T) {
	t.Parallel()

	fermentation := report(t, batch.Batch{}, paleAle(), wireframeLog(), onDay(5, 12, 0)).Fermentation

	if fermentation.Temperature == nil || fermentation.Temperature.InCelsius() != 19 {
		t.Fatalf("Temperature = %v, want 19 °C", fermentation.Temperature)
	}

	if !fermentation.InRange {
		t.Error("InRange = false for 19 °C in 18–22 °C, want true")
	}

	if got := fermentation.TargetTemperature.Max.InCelsius(); got != 22 {
		t.Errorf("TargetTemperature.Max = %v °C, want 22", got)
	}

	log := wireframeLog()
	log.Measurements = append(log.Measurements, batch.Measurement{
		Stage: batch.FermentationStage, TakenAt: onDay(5, 20, 0), Temperature: new(temperature.NewInCelsius(24)),
	})

	if report(t, batch.Batch{}, paleAle(), log, onDay(5, 21, 0)).Fermentation.InRange {
		t.Error("InRange = true for 24 °C in 18–22 °C, want false")
	}
}

func TestNewReport_FermentationHydrometer(t *testing.T) {
	t.Parallel()

	log := batch.Log{Measurements: []batch.Measurement{
		withGravity(batch.Measurement{Stage: batch.FermentationStage, TakenAt: onDay(3, 8, 0)}, 1.020),
	}}

	fermentation := report(t, batch.Batch{WortCorrection: 1.04}, paleAle(), log, onDay(3, 9, 0)).Fermentation

	assertGravity(t, "Gravity", fermentation.Gravity, 1.020)

	if fermentation.Readings[0].Day != 0 {
		t.Errorf("Day without a brew day = %d, want 0", fermentation.Readings[0].Day)
	}

	stats, err := paleAle().Stats()
	if err != nil {
		t.Fatal(err)
	}

	og := stats.Gravity.Original.InSG()
	if want := (og - 1.020) / (og - 1); math.Abs(*fermentation.Attenuation.Actual-want) > 1e-9 {
		t.Errorf("Attenuation.Actual = %v, want %v (from the planned OG)", *fermentation.Attenuation.Actual, want)
	}

	if !fermentation.PitchedAt.Equal(onDay(3, 8, 0)) {
		t.Errorf("PitchedAt = %v, want the first reading", fermentation.PitchedAt)
	}
}

func TestNewReport_FermentationPitchedAt(t *testing.T) {
	t.Parallel()

	log := wireframeLog()

	if got := report(t, batch.Batch{}, paleAle(), log, onDay(5, 12, 0)).Fermentation.PitchedAt; !got.Equal(onDay(0, 13, 40)) {
		t.Errorf("PitchedAt without a pitching step = %v, want the OG time", got)
	}

	log.Steps = []batch.StepLog{{Stage: batch.PitchingStage, StartedAt: onDay(0, 13, 50)}}
	if got := report(t, batch.Batch{}, paleAle(), log, onDay(5, 12, 0)).Fermentation.PitchedAt; !got.Equal(onDay(0, 13, 50)) {
		t.Errorf("PitchedAt with a started step = %v, want its start", got)
	}

	log.Steps[0].CompletedAt = onDay(0, 13, 55)
	if got := report(t, batch.Batch{}, paleAle(), log, onDay(5, 12, 0)).Fermentation.PitchedAt; !got.Equal(onDay(0, 13, 55)) {
		t.Errorf("PitchedAt with a completed step = %v, want its completion", got)
	}
}

func TestNewReport_FermentationProjection(t *testing.T) {
	t.Parallel()

	b := batch.Batch{WortCorrection: 1.04}
	rec := paleAle()
	rec.Yeast.Attenuation.Min, rec.Yeast.Attenuation.Max = 0.75, 0.79 // FG 1.0117 from the measured OG 1.051

	fermentation := report(t, b, rec, wireframeLog(), onDay(5, 12, 0)).Fermentation

	if fermentation.Projection == nil {
		t.Fatal("Projection = nil, want a curve")
	}

	if last := onDay(5, 8, 10); !fermentation.DoneBy.After(last) {
		t.Errorf("DoneBy = %v, want after the last reading %v", fermentation.DoneBy, last)
	}

	fg := 1 + 0.051*(1-0.77)
	if got := fermentation.Projection.GravityAt(fermentation.DoneBy.Sub(fermentation.PitchedAt)).InSG(); math.Abs(got-(fg+0.001)) > 1e-6 {
		t.Errorf("projected gravity at DoneBy = %.5f, want a point above the FG %.5f", got, fg)
	}

	one := batch.Log{Measurements: wireframeLog().Measurements[:1]}
	if got := report(t, b, rec, one, onDay(0, 14, 0)).Fermentation; got.Projection != nil || !got.DoneBy.IsZero() {
		t.Errorf("Projection, DoneBy with the OG only = %v, %v, want nil, zero", got.Projection, got.DoneBy)
	}
}

func TestNewReport_FermentationEmpty(t *testing.T) {
	t.Parallel()

	fermentation := report(t, batch.Batch{}, paleAle(), batch.Log{}, onDay(0, 12, 0)).Fermentation

	if fermentation.Readings != nil || fermentation.Gravity != nil || fermentation.Temperature != nil ||
		fermentation.Attenuation.Actual != nil || fermentation.Alcohol.Actual != nil ||
		fermentation.Projection != nil || !fermentation.PitchedAt.IsZero() || fermentation.InRange {
		t.Errorf("empty log gives %+v, want no actual values", fermentation)
	}
}

// wireframeLog returns the readings of screen 04: the OG with a hydrometer
// on the brew day, then five refractometer readings.
func wireframeLog() batch.Log {
	brix := func(d, hour, minute int, reading, celsius float64, note string) batch.Measurement {
		return batch.Measurement{
			Stage:       batch.FermentationStage,
			TakenAt:     onDay(d, hour, minute),
			Description: note,
			Gravity:     new(density.NewInBrix(reading)),
			Temperature: new(temperature.NewInCelsius(celsius)),
		}
	}

	og := withGravity(batch.Measurement{
		Stage: batch.PitchingStage, TakenAt: onDay(0, 13, 40), Point: batch.OriginalPoint,
		Temperature: new(temperature.NewInCelsius(18)),
	}, 1.051)

	return batch.Log{Measurements: []batch.Measurement{
		og,
		brix(1, 8, 0, 11.6, 18.5, "Atividade visível"),
		brix(2, 9, 15, 9.6, 19, "Krausen alto · blow-off"),
		brix(3, 7, 50, 7.9, 19.5, "Borbulhamento lento"),
		brix(4, 8, 30, 7.2, 19, ""),
		brix(5, 8, 10, 7.0, 19, "Krausen baixando"),
	}}
}

// onDay returns the time on day n of a batch brewed on 28 November 2026.
func onDay(n, hour, minute int) time.Time {
	return time.Date(2026, time.November, 28+n, hour, minute, 0, 0, time.UTC)
}
