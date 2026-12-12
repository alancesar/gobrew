package batch_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/carbonation"
)

func TestConditioning_Validate(t *testing.T) {
	t.Parallel()

	cold := temperature.NewInCelsius(4)
	zero := temperature.NewInCelsius(0)
	freezing := temperature.NewInCelsius(-1)
	fahrenheit := temperature.NewInFahrenheit(39.2)
	nan := temperature.NewInCelsius(math.NaN())
	inf := temperature.NewInCelsius(math.Inf(1))
	ended := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
	brt := time.FixedZone("BRT", -3*3600)

	tests := []struct {
		name string
		c    batch.Conditioning
		ok   bool
	}{
		{"complete", batch.Conditioning{
			Days: 7, Temperature: &cold, EndedOn: ended, Notes: "Garrafas: 2 a 3 semanas em temperatura ambiente.",
		}, true},
		{"days only", batch.Conditioning{Days: 14}, true},
		{"temperature only", batch.Conditioning{Temperature: &cold}, true},
		{"zero celsius", batch.Conditioning{Temperature: &zero}, true},
		{"negative celsius", batch.Conditioning{Temperature: &freezing}, true},
		{"fahrenheit", batch.Conditioning{Temperature: &fahrenheit}, true},
		{"ended date only", batch.Conditioning{EndedOn: ended}, true},
		{"notes only", batch.Conditioning{Notes: "Servindo desde 19 dez"}, true},
		{"empty", batch.Conditioning{}, false},
		{"whitespace notes only", batch.Conditioning{Notes: "   "}, false},
		{"negative days", batch.Conditioning{Days: -1}, false},
		{"NaN temperature", batch.Conditioning{Temperature: &nan}, false},
		{"Inf temperature", batch.Conditioning{Temperature: &inf}, false},
		{"end date with time of day", batch.Conditioning{
			EndedOn: time.Date(2026, time.December, 19, 15, 0, 0, 0, time.UTC),
		}, false},
		{"end date non-UTC midnight", batch.Conditioning{
			EndedOn: time.Date(2026, time.December, 19, 0, 0, 0, 0, brt),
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

func TestNewReport_ConditioningEmpty(t *testing.T) {
	t.Parallel()

	got := report(t, batch.Batch{}, paleAle(), batch.Log{}, at(12, 0)).Conditioning

	if got.Status != batch.PendingStep {
		t.Errorf("Status = %q, want %q", got.Status, batch.PendingStep)
	}

	if !got.StartedOn.IsZero() || got.StartedDay != nil || !got.ReadyOn.IsZero() || got.ReadyDay != nil ||
		!got.EndedOn.IsZero() || got.EndedDay != nil {
		t.Errorf("empty dates = %+v, want all zero/nil", got)
	}

	if got.Conditioning != nil || got.Days != 0 || got.Temperature != nil ||
		got.ElapsedDays != nil || got.RemainingDays != nil || got.Progress != nil {
		t.Errorf("empty Conditioning = %+v, want all zero/nil", got)
	}
}

func TestNewReport_ConditioningScreen05(t *testing.T) {
	t.Parallel()

	// Screen 05 wireframe ("Condicionamento"): brewed 28 nov (D0), packaged
	// 12 dez (D14), forced carbonation 4 °C for 7 days -> ready/serving since
	// 19 dez (D21), tasted/completed 2 jan 2027.
	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	ready := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
	completed := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))

	log := batch.Log{
		Carbonation: &batch.Carbonation{
			Method:      batch.ForcedCarbonation,
			Pressure:    new(pressure.NewInBar(0.83)),
			Temperature: new(temperature.NewInCelsius(4)),
			Days:        7,
		},
		Conditioning: &batch.Conditioning{
			Notes: "Garrafas: 2 a 3 semanas em temperatura ambiente.",
		},
	}

	b := batch.Batch{BrewedOn: brewed, PackagedOn: packaged, CompletedOn: completed}
	got := report(t, b, paleAle(), log, completed).Conditioning

	if got.Status != batch.DoneStep {
		t.Errorf("Status = %q, want %q", got.Status, batch.DoneStep)
	}

	assertDateAndDay(t, "Started", got.StartedOn, got.StartedDay, packaged, 14)

	if got.Days != 7 {
		t.Errorf("Days = %d, want 7", got.Days)
	}

	if got.Temperature == nil || math.Abs(got.Temperature.InCelsius()-4) > 1e-9 {
		t.Errorf("Temperature = %v, want 4 °C", got.Temperature)
	}

	assertDateAndDay(t, "Ready", got.ReadyOn, got.ReadyDay, ready, 21)
	assertDateAndDay(t, "Ended", got.EndedOn, got.EndedDay, ready, 21)

	assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)
	assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
	assertOptionalFloat(t, "Progress", got.Progress, 1.0)

	if got.Conditioning == nil || got.Conditioning.Notes != "Garrafas: 2 a 3 semanas em temperatura ambiente." {
		t.Errorf("Conditioning = %+v, want notes preserved", got.Conditioning)
	}
}

func TestNewReport_ConditioningProgress(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	ready := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
	b := batch.Batch{BrewedOn: brewed, PackagedOn: packaged}
	log := batch.Log{
		Carbonation: &batch.Carbonation{
			Method:      batch.ForcedCarbonation,
			Pressure:    new(pressure.NewInBar(0.83)),
			Temperature: new(temperature.NewInCelsius(4)),
			Days:        7,
		},
	}

	t.Run("before packaged date is pending", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
		got := report(t, b, paleAle(), log, now).Conditioning

		if got.Status != batch.PendingStep {
			t.Errorf("Status = %q, want %q", got.Status, batch.PendingStep)
		}

		if !got.ReadyOn.Equal(ready) {
			t.Errorf("ReadyOn = %v, want %v", got.ReadyOn, ready)
		}

		if got.ElapsedDays != nil || got.RemainingDays != nil || got.Progress != nil {
			t.Errorf("pending progress = (%v, %v, %v), want all nil", got.ElapsedDays, got.RemainingDays, got.Progress)
		}
	})

	t.Run("day zero of conditioning", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, time.December, 12, 18, 0, 0, 0, time.UTC)
		got := report(t, b, paleAle(), log, now).Conditioning

		if got.Status != batch.CurrentStep {
			t.Errorf("Status = %q, want %q", got.Status, batch.CurrentStep)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 0)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 7)
		assertOptionalFloat(t, "Progress", got.Progress, 0)
	})

	t.Run("in progress mid-way", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, time.December, 15, 9, 0, 0, 0, time.UTC)
		got := report(t, b, paleAle(), log, now).Conditioning

		if got.Status != batch.CurrentStep || !got.EndedOn.IsZero() {
			t.Errorf("Status = %q, EndedOn = %v; want current and zero", got.Status, got.EndedOn)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 3)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 4)
		assertOptionalFloat(t, "Progress", got.Progress, 3.0/7.0)
	})

	t.Run("reaches ready day automatically", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, time.December, 19, 8, 0, 0, 0, time.UTC)
		got := report(t, b, paleAle(), log, now).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(ready) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, ready)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("after ready day without CompletedOn stays frozen at ready day", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC)
		got := report(t, b, paleAle(), log, now).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(ready) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, ready)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})
}

func TestNewReport_ConditioningFallbacksAndOverrides(t *testing.T) {
	t.Parallel()

	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	b := batch.Batch{PackagedOn: packaged}
	mid := time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC)

	t.Run("conditioning overrides forced carbonation days and temperature", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Carbonation: &batch.Carbonation{
				Method:      batch.ForcedCarbonation,
				Pressure:    new(pressure.NewInBar(0.83)),
				Temperature: new(temperature.NewInCelsius(4)),
				Days:        7,
			},
			Conditioning: &batch.Conditioning{
				Days:        21,
				Temperature: new(temperature.NewInCelsius(1)),
			},
		}

		got := report(t, b, paleAle(), log, mid).Conditioning

		if got.Status != batch.CurrentStep || got.Days != 21 {
			t.Errorf("Status = %q, Days = %d; want current and 21", got.Status, got.Days)
		}

		if got.Temperature == nil || math.Abs(got.Temperature.InCelsius()-1) > 1e-9 {
			t.Errorf("Temperature = %v, want 1 °C", got.Temperature)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 14)
		assertOptionalFloat(t, "Progress", got.Progress, 7.0/21.0)
	})

	t.Run("priming inherits days but not fermentation temperature", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Carbonation: &batch.Carbonation{
				Method:        batch.PrimingCarbonation,
				TargetVolumes: new(2.4),
				Sugar:         carbonation.Sucrose,
				Temperature:   new(temperature.NewInCelsius(21)),
				Days:          14,
			},
			Conditioning: &batch.Conditioning{
				Notes: "Garrafas em temperatura ambiente",
			},
		}

		got := report(t, b, paleAle(), log, mid).Conditioning

		if got.Status != batch.CurrentStep || got.Days != 14 {
			t.Errorf("Status = %q, Days = %d; want current and 14", got.Status, got.Days)
		}

		if got.Temperature != nil {
			t.Errorf("Temperature = %v, want nil for priming without explicit conditioning temperature", got.Temperature)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 7)
		assertOptionalFloat(t, "Progress", got.Progress, 0.5)
	})

	t.Run("without duration tracks elapsed days and nil progress until ended", func(t *testing.T) {
		t.Parallel()

		got := report(t, b, paleAle(), batch.Log{}, mid).Conditioning

		if got.Status != batch.CurrentStep || !got.ReadyOn.IsZero() {
			t.Errorf("Status = %q, ReadyOn = %v; want current and zero", got.Status, got.ReadyOn)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 7)

		if got.RemainingDays != nil || got.Progress != nil {
			t.Errorf("RemainingDays = %v, Progress = %v; want both nil", got.RemainingDays, got.Progress)
		}

		ended := batch.Date(time.Date(2026, time.December, 18, 0, 0, 0, 0, time.UTC))
		done := report(t, b, paleAle(), batch.Log{Conditioning: &batch.Conditioning{EndedOn: ended}}, mid).Conditioning

		if done.Status != batch.DoneStep || !done.EndedOn.Equal(ended) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", done.Status, done.EndedOn, ended)
		}

		assertOptionalInt(t, "ElapsedDays", done.ElapsedDays, 6)
		assertOptionalFloat(t, "Progress", done.Progress, 1.0)

		if done.RemainingDays != nil {
			t.Errorf("RemainingDays = %v, want nil when Days == 0", done.RemainingDays)
		}
	})
}

func TestNewReport_ConditioningEndEdgeCases(t *testing.T) {
	t.Parallel()

	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	later := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC)

	t.Run("explicit EndedOn before ReadyOn finishes early", func(t *testing.T) {
		t.Parallel()

		early := batch.Date(time.Date(2026, time.December, 17, 0, 0, 0, 0, time.UTC))
		log := batch.Log{Conditioning: &batch.Conditioning{Days: 7, EndedOn: early}}
		got := report(t, batch.Batch{PackagedOn: packaged}, paleAle(), log, later).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(early) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, early)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 5)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("explicit EndedOn after ReadyOn records actual duration", func(t *testing.T) {
		t.Parallel()

		late := batch.Date(time.Date(2026, time.December, 22, 0, 0, 0, 0, time.UTC))
		log := batch.Log{Conditioning: &batch.Conditioning{Days: 7, EndedOn: late}}
		got := report(t, batch.Batch{PackagedOn: packaged}, paleAle(), log, later).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(late) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, late)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 10)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("Batch.CompletedOn before ReadyOn ends conditioning", func(t *testing.T) {
		t.Parallel()

		completed := batch.Date(time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC))
		log := batch.Log{Conditioning: &batch.Conditioning{Days: 7}}
		got := report(t, batch.Batch{PackagedOn: packaged, CompletedOn: completed}, paleAle(), log, later).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(completed) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, completed)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 3)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("EndedOn before PackagedOn clamps elapsed to zero", func(t *testing.T) {
		t.Parallel()

		before := batch.Date(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))
		log := batch.Log{Conditioning: &batch.Conditioning{EndedOn: before}}
		got := report(t, batch.Batch{PackagedOn: packaged}, paleAle(), log, later).Conditioning

		if got.Status != batch.DoneStep {
			t.Errorf("Status = %q, want %q", got.Status, batch.DoneStep)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("EndedOn without PackagedOn is done with nil elapsed", func(t *testing.T) {
		t.Parallel()

		ended := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
		log := batch.Log{Conditioning: &batch.Conditioning{EndedOn: ended}}
		got := report(t, batch.Batch{}, paleAle(), log, later).Conditioning

		if got.Status != batch.DoneStep || !got.EndedOn.Equal(ended) {
			t.Errorf("Status = %q, EndedOn = %v; want done and %v", got.Status, got.EndedOn, ended)
		}

		if got.ElapsedDays != nil {
			t.Errorf("ElapsedDays = %v, want nil without PackagedOn", got.ElapsedDays)
		}

		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})
}

func assertDateAndDay(t *testing.T, name string, gotDate time.Time, gotDay *int, wantDate time.Time, wantDay int) {
	t.Helper()

	if !gotDate.Equal(wantDate) {
		t.Errorf("%sOn = %v, want %v", name, gotDate, wantDate)
	}

	assertOptionalInt(t, name+"Day", gotDay, wantDay)
}

func assertOptionalInt(t *testing.T, name string, got *int, want int) {
	t.Helper()

	if got == nil {
		t.Fatalf("%s = nil, want %d", name, want)
	}

	if *got != want {
		t.Errorf("%s = %d, want %d", name, *got, want)
	}
}

func assertOptionalFloat(t *testing.T, name string, got *float64, want float64) {
	t.Helper()

	if got == nil {
		t.Fatalf("%s = nil, want %v", name, want)
	}

	if math.Abs(*got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", name, *got, want)
	}
}
