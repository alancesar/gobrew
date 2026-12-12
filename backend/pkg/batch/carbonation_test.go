package batch_test

import (
	"errors"
	"math"
	"testing"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/style"
)

func TestCarbonation_Validate(t *testing.T) {
	t.Parallel()

	p := pressure.NewInBar(0.83)
	zeroP := pressure.NewInBar(0)
	negP := pressure.NewInBar(-0.1)
	nanP := pressure.NewInBar(math.NaN())
	temp := temperature.NewInCelsius(4)
	nanTemp := temperature.NewInCelsius(math.NaN())
	vol := volume.NewInLiter(19)
	zeroVol := volume.NewInLiter(0)

	tests := []struct {
		name string
		c    batch.Carbonation
		ok   bool
	}{
		{"valid forced", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, Elevation: new(760.0), Days: 7,
		}, true},
		{"valid forced defaults", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &zeroP, Temperature: &temp,
		}, true},
		{"valid priming sucrose", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Sucrose,
			Temperature: new(temperature.NewInCelsius(20)), Volume: &vol, Days: 14,
		}, true},
		{"valid priming dextrose defaults", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Dextrose,
		}, true},
		{"unknown method", batch.Carbonation{Method: "spunding"}, false},
		{"negative days", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, Days: -1,
		}, false},
		{"forced without pressure", batch.Carbonation{
			Method: batch.ForcedCarbonation, Temperature: &temp,
		}, false},
		{"forced negative pressure", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &negP, Temperature: &temp,
		}, false},
		{"forced NaN pressure", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &nanP, Temperature: &temp,
		}, false},
		{"forced without temperature", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p,
		}, false},
		{"forced NaN temperature", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &nanTemp,
		}, false},
		{"forced Inf elevation", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, Elevation: new(math.Inf(1)),
		}, false},
		{"forced with priming fields", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, TargetVolumes: new(2.4),
		}, false},
		{"forced with priming sugar", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, Sugar: carbonation.Sucrose,
		}, false},
		{"forced with priming volume", batch.Carbonation{
			Method: batch.ForcedCarbonation, Pressure: &p, Temperature: &temp, Volume: &vol,
		}, false},
		{"priming without target", batch.Carbonation{
			Method: batch.PrimingCarbonation, Sugar: carbonation.Sucrose,
		}, false},
		{"priming zero target", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(0.0), Sugar: carbonation.Sucrose,
		}, false},
		{"priming NaN target", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(math.NaN()), Sugar: carbonation.Sucrose,
		}, false},
		{"priming without sugar", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4),
		}, false},
		{"priming NaN temperature", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Sucrose, Temperature: &nanTemp,
		}, false},
		{"priming zero volume", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Sucrose, Volume: &zeroVol,
		}, false},
		{"priming with forced pressure", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Sucrose, Pressure: &p,
		}, false},
		{"priming with forced elevation", batch.Carbonation{
			Method: batch.PrimingCarbonation, TargetVolumes: new(2.4), Sugar: carbonation.Sucrose, Elevation: new(760.0),
		}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.c.Validate()
			if tt.ok && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}

			if !tt.ok && !errors.Is(err, batch.ErrInvalidLog) {
				t.Errorf("Validate() error = %v, want %v", err, batch.ErrInvalidLog)
			}
		})
	}
}

func TestNewReport_CarbonationEmpty(t *testing.T) {
	t.Parallel()

	rec := paleAleWithCarbonation()
	got := report(t, batch.Batch{}, rec, batch.Log{}, at(12, 0)).Carbonation

	if got.StyleTarget == nil || got.StyleTarget.Min != 2.2 || got.StyleTarget.Max != 2.7 {
		t.Fatalf("StyleTarget = %+v, want 2.2–2.7", got.StyleTarget)
	}

	if got.Carbonation != nil || got.Volumes != nil || got.Verdict != style.Unknown {
		t.Errorf("empty Carbonation = %+v, want nil record/volumes and Unknown verdict", got)
	}

	if got.Elevation != nil || got.Temperature != nil || got.Volume != nil ||
		got.ResidualCO2 != nil || got.PrimingSugar != nil {
		t.Errorf("empty Carbonation has derived fields set: %+v", got)
	}
}

func TestNewReport_CarbonationForced(t *testing.T) {
	t.Parallel()

	// Screen 05 wireframe: 18B American Pale Ale (2.2–2.7 vol CO₂),
	// 0.83 bar, 4.0 °C, 760 m, 7 days → 2.40 vol CO₂, within style.
	rec := paleAleWithCarbonation()
	rec.Equipment.ElevationInMeters = 760

	log := batch.Log{
		Carbonation: &batch.Carbonation{
			Method:      batch.ForcedCarbonation,
			Pressure:    new(pressure.NewInBar(0.83)),
			Temperature: new(temperature.NewInCelsius(4)),
			Elevation:   new(760.0),
			Days:        7,
		},
	}

	got := report(t, batch.Batch{}, rec, log, at(12, 0)).Carbonation

	if got.Carbonation == nil || got.Carbonation.Days != 7 {
		t.Fatalf("Carbonation = %+v, want recorded forced carbonation", got.Carbonation)
	}

	if got.Volumes == nil || math.Abs(*got.Volumes-2.401) > 0.01 {
		t.Errorf("Volumes = %v, want ~2.40", got.Volumes)
	}

	if got.Verdict != style.Within {
		t.Errorf("Verdict = %v, want within", got.Verdict)
	}

	if got.Elevation == nil || *got.Elevation != 760 {
		t.Errorf("Elevation = %v, want 760", got.Elevation)
	}

	if got.Temperature == nil || got.Temperature.InCelsius() != 4 {
		t.Errorf("Temperature = %v, want 4 °C", got.Temperature)
	}

	if got.Volume != nil || got.ResidualCO2 != nil || got.PrimingSugar != nil {
		t.Errorf("forced carbonation set priming fields: %+v", got)
	}
}

func TestNewReport_CarbonationForcedElevationFallback(t *testing.T) {
	t.Parallel()

	rec := paleAleWithCarbonation()
	rec.Equipment.ElevationInMeters = 760

	t.Run("nil elevation uses equipment elevation", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(0.83)),
				Temperature: new(temperature.NewInCelsius(4)),
			},
		}

		got := report(t, batch.Batch{}, rec, log, at(12, 0)).Carbonation
		if got.Elevation == nil || *got.Elevation != 760 {
			t.Fatalf("Elevation = %v, want 760", got.Elevation)
		}

		want := pressure.VolumesOfCarbonationAtElevation(pressure.NewInBar(0.83), temperature.NewInCelsius(4), 760)
		if got.Volumes == nil || math.Abs(*got.Volumes-want) > 1e-9 {
			t.Errorf("Volumes = %v, want %v", got.Volumes, want)
		}
	})

	t.Run("explicit zero overrides equipment elevation", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(0.83)),
				Temperature: new(temperature.NewInCelsius(4)),
				Elevation:   new(0.0),
			},
		}

		got := report(t, batch.Batch{}, rec, log, at(12, 0)).Carbonation
		if got.Elevation == nil || *got.Elevation != 0 {
			t.Fatalf("Elevation = %v, want 0", got.Elevation)
		}

		want := pressure.VolumesOfCarbonationAtElevation(pressure.NewInBar(0.83), temperature.NewInCelsius(4), 0)
		if got.Volumes == nil || math.Abs(*got.Volumes-want) > 1e-9 {
			t.Errorf("Volumes = %v, want %v", got.Volumes, want)
		}
	})

	t.Run("verdicts below, above and unknown", func(t *testing.T) {
		t.Parallel()

		low := report(t, batch.Batch{}, rec, batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(0.2)),
				Temperature: new(temperature.NewInCelsius(4)),
			},
		}, at(12, 0)).Carbonation
		if low.Verdict != style.Below {
			t.Errorf("low pressure Verdict = %v, want below", low.Verdict)
		}

		high := report(t, batch.Batch{}, rec, batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(1.5)),
				Temperature: new(temperature.NewInCelsius(4)),
			},
		}, at(12, 0)).Carbonation
		if high.Verdict != style.Above {
			t.Errorf("high pressure Verdict = %v, want above", high.Verdict)
		}

		noStyle := paleAle()
		noStyle.Style = style.Style{}
		unknown := report(t, batch.Batch{}, noStyle, batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(0.83)),
				Temperature: new(temperature.NewInCelsius(4)),
			},
		}, at(12, 0)).Carbonation
		if unknown.Verdict != style.Unknown {
			t.Errorf("no style Verdict = %v, want unknown", unknown.Verdict)
		}
	})
}

func TestNewReport_CarbonationPriming(t *testing.T) {
	t.Parallel()

	rec := paleAleWithCarbonation()
	temp := temperature.NewInCelsius(20)
	vol := volume.NewInLiter(18)
	log := batch.Log{
		Carbonation: &batch.Carbonation{
			Method:        batch.PrimingCarbonation,
			TargetVolumes: new(2.5),
			Sugar:         carbonation.Sucrose,
			Temperature:   &temp,
			Volume:        &vol,
			Days:          14,
		},
	}

	got := report(t, batch.Batch{}, rec, log, at(12, 0)).Carbonation
	if got.Volumes == nil || *got.Volumes != 2.5 || got.Verdict != style.Within {
		t.Fatalf("Volumes, Verdict = %v, %v, want 2.5, within", got.Volumes, got.Verdict)
	}

	if got.Elevation != nil || got.Volume == nil || got.Volume.InLiters() != 18 ||
		got.Temperature == nil || got.Temperature.InCelsius() != 20 {
		t.Errorf("inputs = %+v, want nil elevation, 18 L, 20 °C", got)
	}

	wantResidual := carbonation.ResidualCO2(temp)
	if got.ResidualCO2 == nil || math.Abs(*got.ResidualCO2-wantResidual) > 1e-9 {
		t.Errorf("ResidualCO2 = %v, want %v", got.ResidualCO2, wantResidual)
	}

	wantSugar := carbonation.PrimingSugar(2.5, temp, vol, carbonation.Sucrose)
	if got.PrimingSugar == nil || math.Abs(got.PrimingSugar.InGrams()-wantSugar.InGrams()) > 1e-9 {
		t.Errorf("PrimingSugar = %v, want %v", got.PrimingSugar, wantSugar)
	}
}

func TestNewReport_CarbonationPrimingFallbacks(t *testing.T) {
	t.Parallel()

	rec := paleAleWithCarbonation()
	log := batch.Log{
		Measurements: []batch.Measurement{
			// Mash temperature (66 °C) must not be picked as fermentation temperature.
			{Stage: batch.MashStage, TakenAt: at(9, 0), Temperature: new(temperature.NewInCelsius(66))},
			{Stage: batch.PitchingStage, TakenAt: at(12, 0), Point: batch.FermenterPoint, Volume: new(volume.NewInLiter(19.5))},
			{Stage: batch.FermentationStage, TakenAt: at(12, 0), Temperature: new(temperature.NewInCelsius(19))},
			{Stage: batch.FermentationStage, TakenAt: at(14, 0), Temperature: new(temperature.NewInCelsius(22))},
			{Stage: batch.FermentationStage, TakenAt: at(16, 0), Temperature: new(temperature.NewInCelsius(2))}, // cold crash
			{Stage: batch.ConditioningStage, TakenAt: at(18, 0), Temperature: new(temperature.NewInCelsius(25))},
		},
		Carbonation: &batch.Carbonation{
			Method:        batch.PrimingCarbonation,
			TargetVolumes: new(2.4),
			Sugar:         carbonation.Dextrose,
		},
	}

	got := report(t, batch.Batch{}, rec, log, at(20, 0)).Carbonation
	if got.Temperature == nil || got.Temperature.InCelsius() != 22 {
		t.Fatalf("Temperature = %v, want 22 °C", got.Temperature)
	}

	if got.Volume == nil || got.Volume.InLiters() != 19.5 {
		t.Fatalf("Volume = %v, want 19.5 L", got.Volume)
	}

	wantSugar := carbonation.PrimingSugar(2.4, temperature.NewInCelsius(22), volume.NewInLiter(19.5), carbonation.Dextrose)
	if got.PrimingSugar == nil || math.Abs(got.PrimingSugar.InGrams()-wantSugar.InGrams()) > 1e-9 {
		t.Errorf("PrimingSugar = %v, want %v", got.PrimingSugar, wantSugar)
	}
}

func TestNewReport_CarbonationPrimingNoTemperature(t *testing.T) {
	t.Parallel()

	rec := paleAleWithCarbonation()
	log := batch.Log{
		Carbonation: &batch.Carbonation{
			Method:        batch.PrimingCarbonation,
			TargetVolumes: new(2.8),
			Sugar:         carbonation.Sucrose,
		},
	}

	got := report(t, batch.Batch{}, rec, log, at(12, 0)).Carbonation
	if got.Volumes == nil || *got.Volumes != 2.8 || got.Verdict != style.Above {
		t.Errorf("Volumes, Verdict = %v, %v, want 2.8, above", got.Volumes, got.Verdict)
	}

	if got.Volume == nil || got.Volume.InLiters() != rec.Equipment.BatchSize.InLiters() {
		t.Errorf("Volume = %v, want %v", got.Volume, rec.Equipment.BatchSize)
	}

	if got.Temperature != nil || got.ResidualCO2 != nil || got.PrimingSugar != nil {
		t.Errorf("expected nil temperature/residual/sugar without measurements, got %+v", got)
	}
}

func paleAleWithCarbonation() recipe.Recipe {
	rec := paleAle()
	rec.Style.Carbonation = &style.Range[float64]{Min: 2.2, Max: 2.7}

	return rec
}
