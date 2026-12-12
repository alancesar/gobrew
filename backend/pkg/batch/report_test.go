package batch_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
)

func TestNewReport_Steps(t *testing.T) {
	t.Parallel()

	log := batch.Log{Steps: []batch.StepLog{
		{Stage: batch.PreparationStage, StartedAt: at(7, 40), CompletedAt: at(8, 0)},
		{Stage: batch.MillingStage, StartedAt: at(8, 0), CompletedAt: at(8, 15)},
		{Stage: batch.MashStage, StartedAt: at(8, 15), CompletedAt: at(9, 30)},
		{Stage: batch.LauteringStage, StartedAt: at(9, 30), CompletedAt: at(9, 50)},
		{Stage: batch.BoilStage, StartedAt: at(10, 15)},
	}}

	brew := report(t, batch.Batch{}, paleAle(), log, at(10, 45)).Brew

	if len(brew.Steps) != len(batch.BrewDay) {
		t.Fatalf("Steps has %d steps, want %d", len(brew.Steps), len(batch.BrewDay))
	}

	wantStatus := []batch.StepStatus{
		batch.DoneStep, batch.DoneStep, batch.DoneStep, batch.DoneStep,
		batch.CurrentStep, batch.PendingStep, batch.PendingStep,
	}

	for i, step := range brew.Steps {
		if step.Stage != batch.BrewDay[i] || step.Status != wantStatus[i] {
			t.Errorf("Steps[%d] = %s %s, want %s %s", i, step.Stage, step.Status, batch.BrewDay[i], wantStatus[i])
		}
	}

	if brew.StepsDone != 4 {
		t.Errorf("StepsDone = %d, want 4", brew.StepsDone)
	}

	if want := 3*time.Hour + 5*time.Minute; brew.Elapsed != want {
		t.Errorf("Elapsed = %v, want %v", brew.Elapsed, want)
	}
}

func TestNewReport_ElapsedDone(t *testing.T) {
	t.Parallel()

	var log batch.Log

	start := at(7, 40)
	for i, stage := range batch.BrewDay {
		begin := start.Add(time.Duration(i) * 30 * time.Minute)
		log.Steps = append(log.Steps, batch.StepLog{Stage: stage, StartedAt: begin, CompletedAt: begin.Add(30 * time.Minute)})
	}

	brew := report(t, batch.Batch{}, paleAle(), log, at(23, 0)).Brew

	if want := 7 * 30 * time.Minute; brew.Elapsed != want || brew.StepsDone != 7 {
		t.Errorf("Elapsed, StepsDone = %v, %d, want %v, 7", brew.Elapsed, brew.StepsDone, want)
	}

	if empty := report(t, batch.Batch{}, paleAle(), batch.Log{}, at(23, 0)).Brew; empty.Elapsed != 0 {
		t.Errorf("Elapsed without steps = %v, want 0", empty.Elapsed)
	}
}

func TestNewReport_Boil(t *testing.T) {
	t.Parallel()

	rec := withMisc(withHops(paleAle()))
	rec.Hops[0], rec.Hops[1] = rec.Hops[1], rec.Hops[0] // 15 min, then 60 min

	log := batch.Log{
		HopAdditions:  []batch.HopAddition{{Hop: 1, AddedAt: at(10, 15)}},
		MiscAdditions: []batch.MiscAddition{{Misc: 1, AddedAt: at(11, 0)}},
	}

	got := report(t, batch.Batch{}, rec, log, at(11, 5)).Brew.Boil
	want := []batch.BoilAddition{
		{Ingredient: batch.HopIngredient, Index: 1, Minute: 60, AddedAt: at(10, 15)},
		{Ingredient: batch.HopIngredient, Index: 0, Minute: 15},
		{Ingredient: batch.MiscIngredient, Index: 1, Minute: 15, AddedAt: at(11, 0)},
		{Ingredient: batch.MiscIngredient, Index: 2, Minute: 10},
	}

	if !slices.EqualFunc(got, want, func(a, b batch.BoilAddition) bool {
		return a.Ingredient == b.Ingredient && a.Index == b.Index && a.Minute == b.Minute && a.AddedAt.Equal(b.AddedAt)
	}) {
		t.Errorf("Boil = %+v, want %+v", got, want)
	}
}

func TestNewReport_Planned(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	brew := report(t, batch.Batch{}, rec, batch.Log{}, at(7, 0)).Brew

	assertVolume(t, "PreBoilVolume.Planned", brew.PreBoilVolume.Planned, 26)
	assertVolume(t, "PostBoilVolume.Planned", brew.PostBoilVolume.Planned, 20)
	assertVolume(t, "FermenterVolume.Planned", brew.FermenterVolume.Planned, 20)
	assertGravity(t, "PreBoilGravity.Planned", &brew.PreBoilGravity.Planned, stats.PreBoilGravity.InSG())
	assertGravity(t, "OriginalGravity.Planned", &brew.OriginalGravity.Planned, stats.Gravity.Original.InSG())

	if brew.PreBoilVolume.Actual != nil || brew.OriginalGravity.Actual != nil || brew.Efficiency != nil {
		t.Errorf("actual values without measurements: %+v", brew)
	}

	want := []batch.Point{batch.PreBoilPoint, batch.PostBoilPoint, batch.OriginalPoint, batch.FermenterPoint}
	if !slices.Equal(brew.Pending, want) {
		t.Errorf("Pending = %v, want %v", brew.Pending, want)
	}
}

func TestNewReport_PreBoil(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	// The planned pre-boil gravity, read with a refractometer: its Brix
	// times the WCF.
	const wcf = 1.04

	brix := stats.PreBoilGravity.InBrix() * wcf
	log := batch.Log{Measurements: []batch.Measurement{{
		Stage:   batch.LauteringStage,
		TakenAt: at(9, 50),
		Point:   batch.PreBoilPoint,
		Volume:  new(volume.NewInLiter(26)),
		Gravity: new(density.NewInBrix(brix)),
	}}}

	brew := report(t, batch.Batch{WortCorrection: wcf}, rec, log, at(9, 50)).Brew

	assertVolume(t, "PreBoilVolume.Actual", *brew.PreBoilVolume.Actual, 26)
	// Brix and SG convert with fitted polynomials, so the round trip is
	// close to the planned values, not equal.
	actual := density.FromRefractometer(brix, wcf).InSG()
	assertGravity(t, "PreBoilGravity.Actual", brew.PreBoilGravity.Actual, actual)
	assertEfficiency(t, brew.Efficiency, rec.PreBoilEfficiency(density.NewInSG(actual), volume.NewInLiter(26)))

	if math.Abs(actual-stats.PreBoilGravity.InSG()) > 1e-5 || math.Abs(*brew.Efficiency-0.7) > 1e-3 {
		t.Errorf("PreBoilGravity.Actual, Efficiency = %v, %v, want about %v, 0.7",
			actual, *brew.Efficiency, stats.PreBoilGravity.InSG())
	}

	if want := []batch.Point{batch.PostBoilPoint, batch.OriginalPoint, batch.FermenterPoint}; !slices.Equal(brew.Pending, want) {
		t.Errorf("Pending = %v, want %v", brew.Pending, want)
	}
}

func TestNewReport_EndOfBoil(t *testing.T) {
	t.Parallel()

	rec := paleAle()

	stats, err := rec.Stats()
	if err != nil {
		t.Fatal(err)
	}

	og := stats.Gravity.Original.InSG()
	preBoil := batch.Measurement{
		Stage: batch.LauteringStage, TakenAt: at(9, 50), Point: batch.PreBoilPoint,
		Volume: new(volume.NewInLiter(26)), Gravity: new(density.NewInSG(1.030)),
	}
	postBoil := batch.Measurement{
		Stage: batch.BoilStage, TakenAt: at(11, 15), Point: batch.PostBoilPoint,
		Volume: new(volume.NewInLiter(20)),
	}
	original := batch.Measurement{
		Stage: batch.PitchingStage, TakenAt: at(13, 40), Point: batch.OriginalPoint,
		Gravity: new(density.NewInSG(og)),
	}

	tests := []struct {
		name         string
		measurements []batch.Measurement
		want         float64
	}{
		{"original gravity and post-boil volume", []batch.Measurement{preBoil, postBoil, original}, 0.7},
		{
			"post-boil gravity first",
			[]batch.Measurement{preBoil, withGravity(postBoil, og), withGravity(original, 1.010)},
			0.7,
		},
		{"pre-boil without the post-boil volume", []batch.Measurement{preBoil, original}, 0},
	}

	for _, tt := range tests {
		brew := report(t, batch.Batch{}, rec, batch.Log{Measurements: tt.measurements}, at(14, 0)).Brew

		if tt.want == 0 {
			want := rec.PreBoilEfficiency(density.NewInSG(1.030), volume.NewInLiter(26))
			assertEfficiency(t, brew.Efficiency, want)

			continue
		}

		assertEfficiency(t, brew.Efficiency, tt.want)
	}
}

func TestNewReport_InvalidRecipe(t *testing.T) {
	t.Parallel()

	if _, err := batch.NewReport(batch.Batch{}, recipe.Recipe{}, batch.Log{}, at(7, 0)); !errors.Is(err, recipe.ErrInvalidRecipe) {
		t.Errorf("NewReport(invalid recipe) error = %v, want %v", err, recipe.ErrInvalidRecipe)
	}
}

func report(t *testing.T, b batch.Batch, rec recipe.Recipe, log batch.Log, now time.Time) batch.Report {
	t.Helper()

	r, err := batch.NewReport(b, rec, log, now)
	if err != nil {
		t.Fatalf("NewReport() error = %v", err)
	}

	return r
}

func withGravity(m batch.Measurement, sg float64) batch.Measurement {
	m.Gravity = new(density.NewInSG(sg))

	return m
}

func assertVolume(t *testing.T, name string, got volume.Volume, liters float64) {
	t.Helper()

	if math.Abs(got.InLiters()-liters) > 1e-9 {
		t.Errorf("%s = %v L, want %v L", name, got.InLiters(), liters)
	}
}

func assertGravity(t *testing.T, name string, got *density.Density, sg float64) {
	t.Helper()

	if got == nil {
		t.Fatalf("%s = nil, want %v", name, sg)
	}

	if got.Unit() != density.SG.Symbol() || math.Abs(got.InSG()-sg) > 1e-9 {
		t.Errorf("%s = %v %s, want %v SG", name, got.Amount(), got.Unit(), sg)
	}
}

func assertEfficiency(t *testing.T, got *float64, want float64) {
	t.Helper()

	if got == nil {
		t.Fatalf("Efficiency = nil, want %v", want)
	}

	if math.Abs(*got-want) > 1e-9 {
		t.Errorf("Efficiency = %v, want %v", *got, want)
	}
}
