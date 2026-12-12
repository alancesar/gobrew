package batch_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
)

func TestMaturation_Validate(t *testing.T) {
	t.Parallel()

	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	ended := batch.Date(time.Date(2027, time.January, 11, 0, 0, 0, 0, time.UTC))
	beforeStart := batch.Date(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))
	notMidnight := time.Date(2026, time.December, 12, 14, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		m    batch.Maturation
		ok   bool
	}{
		{"barrel aging complete", batch.Maturation{
			Vessel:      batch.BarrelVessel,
			Barrel:      "Carvalho americano · 2º uso bourbon",
			StartedOn:   started,
			Days:        30,
			Temperature: new(temperature.NewInCelsius(14)),
			EndedOn:     ended,
			Notes:       "Trasfega com CO₂.",
		}, true},
		{"primary vessel only", batch.Maturation{Vessel: batch.PrimaryVessel}, true},
		{"secondary vessel with start date", batch.Maturation{Vessel: batch.SecondaryVessel, StartedOn: started}, true},
		{"same day start and end", batch.Maturation{StartedOn: started, EndedOn: started}, true},
		{"days only", batch.Maturation{Days: 14}, true},
		{"zero Celsius explicit", batch.Maturation{Temperature: new(temperature.NewInCelsius(0))}, true},
		{"notes only", batch.Maturation{Notes: "Acompanhamento de pH"}, true},
		{"empty", batch.Maturation{}, false},
		{"whitespace notes only", batch.Maturation{Notes: "  \t\n"}, false},
		{"unknown vessel", batch.Maturation{Vessel: "amphora"}, false},
		{"barrel details without barrel vessel", batch.Maturation{Vessel: batch.SecondaryVessel, Barrel: "Carvalho francês"}, false},
		{"barrel details with empty vessel", batch.Maturation{Barrel: "Carvalho francês"}, false},
		{"start date not midnight UTC", batch.Maturation{StartedOn: notMidnight}, false},
		{"end date not midnight UTC", batch.Maturation{StartedOn: started, EndedOn: notMidnight}, false},
		{"end date without start date", batch.Maturation{EndedOn: ended}, false},
		{"end date before start date", batch.Maturation{StartedOn: started, EndedOn: beforeStart}, false},
		{"negative days", batch.Maturation{Days: -3}, false},
		{"temperature NaN", batch.Maturation{Temperature: new(temperature.NewInCelsius(math.NaN()))}, false},
		{"temperature +Inf", batch.Maturation{Temperature: new(temperature.NewInCelsius(math.Inf(1)))}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.m.Validate()
			if tt.ok && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}

			if !tt.ok && !errors.Is(err, batch.ErrInvalidLog) {
				t.Errorf("Validate() error = %v, want %v", err, batch.ErrInvalidLog)
			}
		})
	}
}

func TestMaturationAddition_Validate(t *testing.T) {
	t.Parallel()

	rec := paleAle()
	rec.Misc = []recipe.Misc{
		{Name: "Whirlfloc", Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc, Time: 15},
		{Name: "Baunilha", Type: recipe.FlavorMisc, Use: recipe.SecondaryMisc, Amount: 2, Unit: recipe.ItemMisc, Time: 14},
	}

	added := onDay(14, 10, 0)
	removed := onDay(21, 10, 0)
	beforeAdded := onDay(13, 10, 0)

	tests := []struct {
		name string
		a    batch.MaturationAddition
		ok   bool
	}{
		{"ad-hoc with amount and unit", batch.MaturationAddition{
			Name: "Café cold brew", Amount: 250, Unit: recipe.MilliliterMisc, AddedAt: added, RemovedAt: removed,
		}, true},
		{"ad-hoc without amount or unit", batch.MaturationAddition{
			Name: "Aparas de carvalho", AddedAt: added,
		}, true},
		{"linked secondary misc with defaults", batch.MaturationAddition{
			Misc: new(1), AddedAt: added,
		}, true},
		{"linked secondary misc with overrides", batch.MaturationAddition{
			Misc: new(1), Name: "Fava de baunilha Bourbon", Amount: 3, Unit: recipe.ItemMisc, AddedAt: added, RemovedAt: removed,
		}, true},
		{"removed at same instant as added", batch.MaturationAddition{
			Name: "Framboesa", Amount: 1500, Unit: recipe.GramMisc, AddedAt: added, RemovedAt: added,
		}, true},
		{"ad-hoc without name", batch.MaturationAddition{Amount: 100, Unit: recipe.GramMisc, AddedAt: added}, false},
		{"ad-hoc whitespace name", batch.MaturationAddition{Name: "   ", AddedAt: added}, false},
		{"misc index negative", batch.MaturationAddition{Misc: new(-1), AddedAt: added}, false},
		{"misc index out of range", batch.MaturationAddition{Misc: new(2), AddedAt: added}, false},
		{"boil misc rejected", batch.MaturationAddition{Misc: new(0), AddedAt: added}, false},
		{"amount without unit", batch.MaturationAddition{Name: "Café", Amount: 200, AddedAt: added}, false},
		{"unit without amount", batch.MaturationAddition{Name: "Café", Unit: recipe.GramMisc, AddedAt: added}, false},
		{"negative amount", batch.MaturationAddition{Name: "Café", Amount: -10, Unit: recipe.GramMisc, AddedAt: added}, false},
		{"NaN amount", batch.MaturationAddition{Name: "Café", Amount: math.NaN(), Unit: recipe.GramMisc, AddedAt: added}, false},
		{"unknown unit", batch.MaturationAddition{Name: "Café", Amount: 10, Unit: "kg", AddedAt: added}, false},
		{"missing added time", batch.MaturationAddition{Name: "Café"}, false},
		{"removed before added", batch.MaturationAddition{Name: "Café", AddedAt: added, RemovedAt: beforeAdded}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.a.Validate(rec)
			if tt.ok && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}

			if !tt.ok && !errors.Is(err, batch.ErrInvalidLog) {
				t.Errorf("Validate() error = %v, want %v", err, batch.ErrInvalidLog)
			}
		})
	}
}

func TestNewReport_MaturationInactive(t *testing.T) {
	t.Parallel()

	// Even a packaged and completed batch without maturation data stays inactive.
	b := batch.Batch{
		BrewedOn:    batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)),
		PackagedOn:  batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)),
		CompletedOn: batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)),
	}

	got := report(t, b, paleAle(), batch.Log{}, onDay(20, 12, 0)).Maturation

	want := batch.MaturationReport{Status: batch.PendingStep}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("inactive Maturation = %+v, want %+v", got, want)
	}
}

func TestNewReport_MaturationPending(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)) // D14
	ready := batch.Date(time.Date(2027, time.January, 11, 0, 0, 0, 0, time.UTC))    // D44
	packaged := batch.Date(time.Date(2027, time.January, 16, 0, 0, 0, 0, time.UTC)) // D49
	inProgress := time.Date(2026, time.December, 27, 10, 0, 0, 0, time.UTC)         // D29
	beforeStart := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)        // D12

	t.Run("planned without start date is active and pending", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.BarrelVessel, Barrel: "Carvalho", Days: 30}}
		got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), log, inProgress).Maturation

		if !got.Active || got.Status != batch.PendingStep || got.Days != 30 {
			t.Errorf("Active = %v, Status = %q, Days = %d; want true, pending, 30", got.Active, got.Status, got.Days)
		}

		if !got.ReadyOn.IsZero() || !got.EndedOn.IsZero() || got.ElapsedDays != nil || got.Progress != nil {
			t.Errorf("planned Maturation dates/progress = %+v, want zero/nil", got)
		}
	})

	t.Run("before start date is pending", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.SecondaryVessel, StartedOn: started, Days: 30}}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, beforeStart).Maturation

		if !got.Active || got.Status != batch.PendingStep || got.ElapsedDays != nil || got.Progress != nil {
			t.Errorf("before start Maturation = %+v, want active pending without progress", got)
		}

		assertDateAndDay(t, "Started", got.StartedOn, got.StartedDay, started, 14)
		assertDateAndDay(t, "Ready", got.ReadyOn, got.ReadyDay, ready, 44)
	})
}

func TestNewReport_MaturationCurrent(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)) // D14
	ready := batch.Date(time.Date(2027, time.January, 11, 0, 0, 0, 0, time.UTC))    // D44
	inProgress := time.Date(2026, time.December, 27, 10, 0, 0, 0, time.UTC)         // D29 (15 days elapsed)
	pastReady := time.Date(2027, time.January, 21, 10, 0, 0, 0, time.UTC)           // D54 (40 days elapsed)

	t.Run("in progress computes elapsed, remaining and progress", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.BarrelVessel, Barrel: "Bourbon", StartedOn: started, Days: 30}}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, inProgress).Maturation

		if !got.Active || got.Status != batch.CurrentStep || !got.EndedOn.IsZero() {
			t.Errorf("Status = %q, EndedOn = %v; want current and zero", got.Status, got.EndedOn)
		}

		assertDateAndDay(t, "Started", got.StartedOn, got.StartedDay, started, 14)
		assertDateAndDay(t, "Ready", got.ReadyOn, got.ReadyDay, ready, 44)
		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 15)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 15)
		assertOptionalFloat(t, "Progress", got.Progress, 0.5)
	})

	t.Run("past ReadyOn stays current until EndedOn or PackagedOn", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.BarrelVessel, StartedOn: started, Days: 30}}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, pastReady).Maturation

		if got.Status != batch.CurrentStep || !got.EndedOn.IsZero() {
			t.Errorf("Status = %q, EndedOn = %v; want current and zero past ReadyOn", got.Status, got.EndedOn)
		}

		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 40)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})
}

func TestNewReport_MaturationDone(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)) // D14
	packaged := batch.Date(time.Date(2027, time.January, 16, 0, 0, 0, 0, time.UTC)) // D49
	ended := batch.Date(time.Date(2027, time.January, 13, 0, 0, 0, 0, time.UTC))    // D46
	pastReady := time.Date(2027, time.January, 21, 10, 0, 0, 0, time.UTC)           // D54

	t.Run("Batch.PackagedOn ends maturation automatically", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.SecondaryVessel, StartedOn: started, Days: 30}}
		got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), log, pastReady).Maturation

		if got.Status != batch.DoneStep {
			t.Errorf("Status = %q, want %q", got.Status, batch.DoneStep)
		}

		assertDateAndDay(t, "Ended", got.EndedOn, got.EndedDay, packaged, 49)
		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 35)
		assertOptionalInt(t, "RemainingDays", got.RemainingDays, 0)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})

	t.Run("explicit EndedOn takes precedence over PackagedOn", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Maturation: &batch.Maturation{Vessel: batch.BarrelVessel, StartedOn: started, EndedOn: ended}}
		got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), log, pastReady).Maturation

		if got.Status != batch.DoneStep || got.RemainingDays != nil {
			t.Errorf("Status = %q, RemainingDays = %v; want done and nil", got.Status, got.RemainingDays)
		}

		assertDateAndDay(t, "Ended", got.EndedOn, got.EndedDay, ended, 46)
		assertOptionalInt(t, "ElapsedDays", got.ElapsedDays, 32)
		assertOptionalFloat(t, "Progress", got.Progress, 1.0)
	})
}

func TestNewReport_MaturationAdditions(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	now := onDay(26, 10, 0)

	rec := paleAle()
	rec.Misc = []recipe.Misc{
		{Name: "Whirlfloc", Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc, Time: 15},
		{Name: "Fava de baunilha", Type: recipe.FlavorMisc, Use: recipe.SecondaryMisc, Amount: 2, Unit: recipe.ItemMisc, Time: 14},
		{Name: "Framboesa", Type: recipe.FlavorMisc, Use: recipe.SecondaryMisc, Amount: 2000, Unit: recipe.GramMisc, Time: 10},
	}

	log := batch.Log{
		Maturation: &batch.Maturation{
			Vessel:      batch.BarrelVessel,
			Barrel:      "Carvalho francês · 1º uso vinho tinto",
			StartedOn:   started,
			Days:        30,
			Temperature: new(temperature.NewInCelsius(15)),
		},
		MaturationAdditions: []batch.MaturationAddition{
			{ID: 1, Misc: new(1), AddedAt: onDay(15, 9, 0), RemovedAt: onDay(20, 9, 0)},
			{ID: 2, Misc: new(2), Amount: 2500, Unit: recipe.GramMisc, AddedAt: onDay(18, 9, 0)},
			{ID: 3, Name: "Café cold brew", Amount: 200, Unit: recipe.MilliliterMisc, AddedAt: onDay(22, 9, 0)},
		},
	}

	got := report(t, batch.Batch{BrewedOn: brewed}, rec, log, now).Maturation

	if len(got.Additions) != 3 {
		t.Fatalf("Additions has %d, want 3", len(got.Additions))
	}

	assertAdditionState(t, got.Additions[0], "Fava de baunilha", 2, recipe.ItemMisc, 15, new(20), 5)
	assertAdditionState(t, got.Additions[1], "Framboesa", 2500, recipe.GramMisc, 18, nil, 8)
	assertAdditionState(t, got.Additions[2], "Café cold brew", 200, recipe.MilliliterMisc, 22, nil, 4)

	// Mutating report pointers does not mutate the original log.
	*got.Maturation.Temperature = temperature.NewInCelsius(99)
	*got.Additions[0].Addition.Misc = 99

	if log.Maturation.Temperature.InCelsius() != 15 || *log.MaturationAdditions[0].Misc != 1 {
		t.Errorf("mutating report leaked into log")
	}
}

func TestNewReport_MaturationMeasurements(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	b := batch.Batch{BrewedOn: brewed, WortCorrection: 1.04}
	log := batch.Log{
		Maturation: &batch.Maturation{
			Vessel:      batch.BarrelVessel,
			StartedOn:   batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)),
			Temperature: new(temperature.NewInCelsius(15)),
		},
		Measurements: []batch.Measurement{
			{Stage: batch.PitchingStage, TakenAt: onDay(0, 13, 40), Point: batch.OriginalPoint, Gravity: new(density.NewInSG(1.051))},
			{Stage: batch.FermentationStage, TakenAt: onDay(5, 8, 10), Temperature: new(temperature.NewInCelsius(19)), PH: new(4.30)},
			{Stage: batch.MaturationStage, TakenAt: onDay(14, 11, 0), Volume: new(volume.NewInLiter(19.2)), Description: "Trasfega para barril"},
			{Stage: batch.MaturationStage, TakenAt: onDay(18, 9, 0), Gravity: new(density.NewInBrix(6.8)), PH: new(3.75), Temperature: new(temperature.NewInCelsius(15.5))},
			{Stage: batch.MaturationStage, TakenAt: onDay(25, 9, 0), Point: batch.FinalPoint, Gravity: new(density.NewInSG(1.006)), PH: new(3.42), Temperature: new(temperature.NewInCelsius(15.8))},
		},
	}

	got := report(t, b, paleAle(), log, onDay(26, 10, 0)).Maturation

	if len(got.Readings) != 2 {
		t.Fatalf("Readings has %d, want 2", len(got.Readings))
	}

	wantCorrected := density.RefractometerCorrection(density.NewInSG(1.051), density.NewInBrix(6.8), 1.04).InSG()
	assertMaturationReading(t, got.Readings[0], 18, wantCorrected)
	assertMaturationReading(t, got.Readings[1], 25, 1.006)

	if got.Gravity == nil || math.Abs(got.Gravity.InSG()-1.006) > 1e-9 {
		t.Errorf("Gravity = %v, want 1.006", got.Gravity)
	}

	if len(got.PHReadings) != 2 {
		t.Fatalf("PHReadings has %d, want 2", len(got.PHReadings))
	}

	assertOptionalInt(t, "PHReadings[0].Day", got.PHReadings[0].Day, 18)
	assertOptionalInt(t, "PHReadings[1].Day", got.PHReadings[1].Day, 25)
	assertOptionalFloat(t, "PH", got.PH, 3.42)

	if got.Temperature == nil || got.Temperature.InCelsius() != 15.8 || !got.InRange {
		t.Errorf("Temperature = %v, InRange = %v; want 15.8 °C and true", got.Temperature, got.InRange)
	}
}

func TestNewReport_MaturationEdgeCases(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	ended := batch.Date(time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC))

	t.Run("temperature out of range", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Maturation: &batch.Maturation{Temperature: new(temperature.NewInCelsius(12))},
			Measurements: []batch.Measurement{
				{Stage: batch.MaturationStage, TakenAt: onDay(15, 9, 0), Temperature: new(temperature.NewInCelsius(13.5))},
			},
		}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, onDay(16, 9, 0)).Maturation

		if got.InRange {
			t.Errorf("InRange = true for 13.5 °C vs 12 ± 1 °C, want false")
		}
	})

	t.Run("unremoved addition stops counting contact days at EndedOn", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Maturation: &batch.Maturation{StartedOn: started, EndedOn: ended},
			MaturationAdditions: []batch.MaturationAddition{
				{ID: 1, Name: "Baunilha", AddedAt: onDay(15, 9, 0)},
			},
		}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, onDay(40, 9, 0)).Maturation

		if got.Additions[0].ContactDays != 7 {
			t.Errorf("ContactDays = %d, want 7 (D15 to D22 EndedOn)", got.Additions[0].ContactDays)
		}
	})

	t.Run("measurement-only maturation sets Active without Maturation record", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Measurements: []batch.Measurement{
				{Stage: batch.MaturationStage, TakenAt: onDay(16, 9, 0), Description: "Amostra de barril"},
			},
		}
		got := report(t, batch.Batch{BrewedOn: brewed}, paleAle(), log, onDay(17, 9, 0)).Maturation

		if !got.Active || got.Maturation != nil || got.Status != batch.PendingStep {
			t.Errorf("measurement-only Maturation = %+v, want Active=true, Maturation=nil, Status=pending", got)
		}
	})
}

func assertAdditionState(
	t *testing.T,
	got batch.MaturationAdditionState,
	name string,
	amount float64,
	unit recipe.MiscUnit,
	addedDay int,
	removedDay *int,
	contactDays int,
) {
	t.Helper()

	if got.Name != name || got.Amount != amount || got.Unit != unit || got.ContactDays != contactDays {
		t.Errorf("addition = %+v, want %q %v %s (%d days)", got, name, amount, unit, contactDays)
	}

	assertOptionalInt(t, "AddedDay", got.AddedDay, addedDay)

	if removedDay == nil {
		if got.RemovedDay != nil {
			t.Errorf("RemovedDay = %d, want nil", *got.RemovedDay)
		}

		return
	}

	assertOptionalInt(t, "RemovedDay", got.RemovedDay, *removedDay)
}

func assertMaturationReading(t *testing.T, got batch.Reading, wantDay int, wantSG float64) {
	t.Helper()

	if got.Day != wantDay || math.Abs(got.SG.InSG()-wantSG) > 1e-9 {
		t.Errorf("reading = D%d SG %v, want D%d SG %v", got.Day, got.SG.InSG(), wantDay, wantSG)
	}
}
