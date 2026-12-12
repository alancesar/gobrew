package batch_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
)

func TestStepLog_Status(t *testing.T) {
	t.Parallel()

	start := at(7, 40)

	tests := []struct {
		name string
		step batch.StepLog
		want batch.StepStatus
	}{
		{"not started", batch.StepLog{Stage: batch.MashStage}, batch.PendingStep},
		{"started", batch.StepLog{Stage: batch.MashStage, StartedAt: start}, batch.CurrentStep},
		{
			"completed",
			batch.StepLog{Stage: batch.MashStage, StartedAt: start, CompletedAt: start.Add(time.Hour)},
			batch.DoneStep,
		},
	}

	for _, tt := range tests {
		if got := tt.step.Status(); got != tt.want {
			t.Errorf("%s: Status() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestStepLog_Validate(t *testing.T) {
	t.Parallel()

	start := at(7, 40)

	tests := []struct {
		name string
		step batch.StepLog
		want string
	}{
		{"started", batch.StepLog{Stage: batch.MashStage, StartedAt: start}, ""},
		{"completed", batch.StepLog{Stage: batch.BoilStage, StartedAt: start, CompletedAt: start}, ""},
		{"not a brew-day step", batch.StepLog{Stage: batch.FermentationStage, StartedAt: start}, "not a brew-day step"},
		{"unknown stage", batch.StepLog{Stage: "sparge", StartedAt: start}, "not a brew-day step"},
		{"no start", batch.StepLog{Stage: batch.MashStage}, "no start time"},
		{
			"completed before start",
			batch.StepLog{Stage: batch.MashStage, StartedAt: start, CompletedAt: start.Add(-time.Minute)},
			"before its start",
		},
	}

	for _, tt := range tests {
		assertInvalid(t, tt.name, tt.step.Validate(), batch.ErrInvalidLog, tt.want)
	}
}

func TestHopAddition_Validate(t *testing.T) {
	t.Parallel()

	rec := withHops(paleAle())

	tests := []struct {
		name     string
		addition batch.HopAddition
		want     string
	}{
		{"boil hop", batch.HopAddition{Hop: 1, AddedAt: at(10, 15)}, ""},
		{"negative index", batch.HopAddition{Hop: -1, AddedAt: at(10, 15)}, "not in the recipe"},
		{"out of range", batch.HopAddition{Hop: 3, AddedAt: at(10, 15)}, "not in the recipe"},
		{"dry hop", batch.HopAddition{Hop: 2, AddedAt: at(10, 15)}, "not a boil addition"},
		{"no time", batch.HopAddition{Hop: 0}, "no addition time"},
	}

	for _, tt := range tests {
		assertInvalid(t, tt.name, tt.addition.Validate(rec), batch.ErrInvalidLog, tt.want)
	}
}

func TestMiscAddition_Validate(t *testing.T) {
	t.Parallel()

	rec := withMisc(paleAle())

	tests := []struct {
		name     string
		addition batch.MiscAddition
		want     string
	}{
		{"boil misc", batch.MiscAddition{Misc: 1, AddedAt: at(11, 0)}, ""},
		{"negative index", batch.MiscAddition{Misc: -1, AddedAt: at(11, 0)}, "not in the recipe"},
		{"out of range", batch.MiscAddition{Misc: 3, AddedAt: at(11, 0)}, "not in the recipe"},
		{"mash misc", batch.MiscAddition{Misc: 0, AddedAt: at(11, 0)}, "not a boil addition"},
		{"no time", batch.MiscAddition{Misc: 2}, "no addition time"},
	}

	for _, tt := range tests {
		assertInvalid(t, tt.name, tt.addition.Validate(rec), batch.ErrInvalidLog, tt.want)
	}
}

func TestMeasurement_Validate(t *testing.T) {
	t.Parallel()

	valid := func() batch.Measurement {
		return batch.Measurement{
			Stage:       batch.LauteringStage,
			TakenAt:     at(9, 50),
			Point:       batch.PreBoilPoint,
			Description: "Pré-fervura",
			Volume:      new(volume.NewInLiter(28.4)),
			Gravity:     new(density.NewInSG(1.041)),
		}
	}

	tests := []struct {
		name   string
		change func(*batch.Measurement)
		want   string
	}{
		{"valid", func(*batch.Measurement) {}, ""},
		{"description only", func(m *batch.Measurement) { m.Point, m.Volume, m.Gravity = "", nil, nil }, ""},
		{"0 °C", func(m *batch.Measurement) { m.Temperature = new(temperature.NewInCelsius(0)) }, ""},
		{"fermentation reading", func(m *batch.Measurement) { m.Stage, m.Point = batch.FermentationStage, "" }, ""},
		{"unknown stage", func(m *batch.Measurement) { m.Stage = "" }, "unknown stage"},
		{"no time", func(m *batch.Measurement) { m.TakenAt = time.Time{} }, "no time"},
		{"unknown point", func(m *batch.Measurement) { m.Point = "mash" }, "unknown point"},
		{
			"nothing recorded",
			func(m *batch.Measurement) { m.Description, m.Volume, m.Gravity = "", nil, nil },
			"neither a description nor a value",
		},
		{"zero volume", func(m *batch.Measurement) { m.Volume = new(volume.NewInLiter(0)) }, "volume must be positive"},
		{"NaN temperature", func(m *batch.Measurement) { m.Temperature = new(temperature.NewInCelsius(math.NaN())) }, "temperature"},
		{"zero pH", func(m *batch.Measurement) { m.PH = new(0.0) }, "pH"},
		{"pH above 14", func(m *batch.Measurement) { m.PH = new(14.1) }, "pH"},
		{"zero gravity", func(m *batch.Measurement) { m.Gravity = new(density.NewInSG(0)) }, "gravity must be positive"},
	}

	for _, tt := range tests {
		m := valid()
		tt.change(&m)
		assertInvalid(t, tt.name, m.Validate(), batch.ErrInvalidLog, tt.want)
	}
}

func TestLog_Measurement(t *testing.T) {
	t.Parallel()

	log := batch.Log{Measurements: []batch.Measurement{
		{ID: 1, Stage: batch.MashStage, Description: "pH da mostura"},
		{ID: 2, Stage: batch.LauteringStage, Point: batch.PreBoilPoint},
	}}

	if m, ok := log.Measurement(batch.PreBoilPoint); !ok || m.ID != 2 {
		t.Errorf("Measurement(pre-boil) = %v, %t, want ID 2", m, ok)
	}

	if _, ok := log.Measurement(batch.OriginalPoint); ok {
		t.Error("Measurement(original) found a measurement")
	}
}

// withHops returns rec with a 60-minute and a 15-minute boil addition, then
// a dry hop.
func withHops(rec recipe.Recipe) recipe.Recipe {
	rec.Hops = []recipe.Hop{
		recipeHop("Magnum", 20, 0.12, hop.BoilApplication, 60),
		recipeHop("Cascade", 25, 0.06, hop.BoilApplication, 15),
		recipeHop("Cascade", 50, 0.06, hop.DryHoppingApplication, 4),
	}

	return rec
}

// withMisc returns rec with gypsum in the mash, then Whirlfloc at 15 minutes
// and yeast nutrient at 10 in the boil.
func withMisc(rec recipe.Recipe) recipe.Recipe {
	rec.Misc = []recipe.Misc{
		{Name: "Gypsum", Type: recipe.WaterAgentMisc, Use: recipe.MashMisc, Amount: 5, Unit: recipe.GramMisc, Time: 60},
		{Name: "Whirlfloc", Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc, Time: 15},
		{Name: "Yeast nutrient", Type: recipe.OtherMisc, Use: recipe.BoilMisc, Amount: 2, Unit: recipe.GramMisc, Time: 10},
	}

	return rec
}

func recipeHop(name string, grams, alpha float64, app hop.ApplicationType, duration int) recipe.Hop {
	return recipe.Hop{
		Name:        name,
		Quantity:    mass.NewInGram(grams),
		AlphaAcids:  alpha,
		Form:        hop.PelletHopForm,
		Application: hop.Application{Type: app, Duration: duration},
	}
}

// assertInvalid checks that err is nil when want is empty, and otherwise
// wraps sentinel and mentions want.
func assertInvalid(t *testing.T, name string, err, sentinel error, want string) {
	t.Helper()

	if want == "" {
		if err != nil {
			t.Errorf("%s: Validate() error = %v, want nil", name, err)
		}

		return
	}

	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), want) {
		t.Errorf("%s: Validate() error = %v, want %v with %q", name, err, sentinel, want)
	}
}

// at returns a time on the brew day of the screens, 28 Nov 2026.
func at(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
