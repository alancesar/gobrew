package batch

import (
	"math"
	"slices"
	"time"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
)

const (
	// HopIngredient is a boil hop, in [recipe.Recipe.Hops].
	HopIngredient BoilIngredient = "hop"
	// MiscIngredient is a boil misc ingredient, in [recipe.Recipe.Misc].
	MiscIngredient BoilIngredient = "misc"
)

var (
	// brewDayPoints are the points measured on the brew day, in order.
	brewDayPoints = []Point{PreBoilPoint, PostBoilPoint, OriginalPoint, FermenterPoint}
)

type (
	// Report compares what a batch recorded with what its recipe planned.
	// Values are not rounded.
	Report struct {
		Brew         BrewReport
		Fermentation FermentationReport
		Maturation   MaturationReport
		Carbonation  CarbonationReport
		Packaging    PackagingReport
		Conditioning ConditioningReport
		Result       ResultReport
		Tasting      TastingReport
		// Incidents holds the incidents of the log, in order, with their
		// day.
		Incidents []IncidentState
	}

	// BrewReport is the brew day of a batch.
	BrewReport struct {
		// Steps holds every brew-day step, in order.
		Steps []StepState
		// StepsDone counts the completed steps.
		StepsDone int
		// Elapsed runs from the start of the first step to the completion of
		// the last one, or to now while a step is not completed. It is zero
		// before any step starts.
		Elapsed time.Duration
		// Boil holds the boil additions of the recipe, from the longest.
		Boil []BoilAddition

		PreBoilVolume   Comparison[volume.Volume]
		PreBoilGravity  Comparison[density.Density]
		PostBoilVolume  Comparison[volume.Volume]
		OriginalGravity Comparison[density.Density]
		FermenterVolume Comparison[volume.Volume]

		// Efficiency is the brewhouse efficiency so far, as a decimal
		// fraction: from the end-of-boil gravity (the post-boil point, else
		// the original gravity) and the post-boil volume, else from the
		// pre-boil point. It is nil until one of them is measured.
		Efficiency *float64
		// Pending lists the brew-day points not measured yet, in order.
		Pending []Point
		// Pitch is the pitch event, with the yeast details; nil while not
		// recorded.
		Pitch *Event
	}

	// StepState is a brew-day step with its status.
	StepState struct {
		StepLog
		Status StepStatus
	}

	// BoilAddition is a boil hop or misc ingredient of the recipe and when
	// it was added.
	BoilAddition struct {
		Ingredient BoilIngredient
		// Index is the index of the ingredient in [recipe.Recipe.Hops] or
		// [recipe.Recipe.Misc].
		Index int
		// Minute is the boil time left when the ingredient goes in.
		Minute int
		// AddedAt is zero while the ingredient is not added.
		AddedAt time.Time
	}

	// BoilIngredient is the list of the recipe a [BoilAddition] is in.
	BoilIngredient string

	// Comparison is a planned value and the actual one, nil while not
	// measured.
	Comparison[T any] struct {
		Planned T
		Actual  *T
	}
)

// NewReport compares the log of b with rec, the recipe version it brews, on
// the day now: the brew day and the fermentation. Gravities read with a
// refractometer are converted with the wort correction factor of b. It returns the error of [recipe.Recipe.Stats]
// for an invalid recipe.
func NewReport(b Batch, rec recipe.Recipe, log Log, now time.Time) (Report, error) {
	stats, err := rec.Stats()
	if err != nil {
		return Report{}, err
	}

	eq := rec.Equipment

	brew := BrewReport{
		Boil: boilAdditions(rec, log),

		PreBoilVolume:   Comparison[volume.Volume]{Planned: eq.PreBoilVolume, Actual: log.volume(PreBoilPoint)},
		PreBoilGravity:  Comparison[density.Density]{Planned: stats.PreBoilGravity, Actual: log.wort(PreBoilPoint, b)},
		PostBoilVolume:  Comparison[volume.Volume]{Planned: eq.WortVolume(), Actual: log.volume(PostBoilPoint)},
		OriginalGravity: Comparison[density.Density]{Planned: stats.Gravity.Original, Actual: log.wort(OriginalPoint, b)},
		FermenterVolume: Comparison[volume.Volume]{Planned: eq.BatchSize, Actual: log.volume(FermenterPoint)},
	}

	brew.Steps, brew.StepsDone, brew.Elapsed = log.steps(now)
	brew.Efficiency = efficiency(rec, brew, log.wort(PostBoilPoint, b))

	if pitch, ok := log.Event(PitchEvent); ok {
		brew.Pitch = &pitch
	}

	for _, p := range brewDayPoints {
		if _, ok := log.Measurement(p); !ok {
			brew.Pending = append(brew.Pending, p)
		}
	}

	fermentation := newFermentationReport(b, rec, stats, log)

	return Report{
		Brew:         brew,
		Fermentation: fermentation,
		Maturation:   newMaturationReport(b, rec, stats, log, now),
		Carbonation:  newCarbonationReport(rec, log),
		Packaging:    newPackagingReport(b, log),
		Conditioning: newConditioningReport(b, log, now),
		Result:       newResultReport(stats, brew.OriginalGravity, fermentation.FinalGravity),
		Tasting:      newTastingReport(b, log),
		Incidents:    incidentStates(b, log),
	}, nil
}

// steps returns the state of every brew-day step, the number done and the
// time elapsed until now.
func (l Log) steps(now time.Time) (steps []StepState, done int, elapsed time.Duration) {
	var first, last time.Time

	for _, stage := range BrewDay {
		step, ok := l.Step(stage)
		if !ok {
			step = StepLog{Stage: stage}
		}

		status := step.Status()
		steps = append(steps, StepState{StepLog: step, Status: status})

		if status == DoneStep {
			done++

			if step.CompletedAt.After(last) {
				last = step.CompletedAt
			}
		}

		if !step.StartedAt.IsZero() && (first.IsZero() || step.StartedAt.Before(first)) {
			first = step.StartedAt
		}
	}

	if first.IsZero() {
		return steps, done, 0
	}

	if done < len(BrewDay) {
		last = now
	}

	return steps, done, max(last.Sub(first), 0)
}

// volume returns the volume of the point, or nil.
func (l Log) volume(p Point) *volume.Volume {
	m, ok := l.Measurement(p)
	if !ok {
		return nil
	}

	return m.Volume
}

// wort returns the gravity of the point in SG, or nil. It is a reading of
// unfermented wort: a refractometer reading is only divided by the wort
// correction factor of b.
func (l Log) wort(p Point, b Batch) *density.Density {
	m, ok := l.Measurement(p)
	if !ok || m.Gravity == nil {
		return nil
	}

	g := *m.Gravity
	if g.Unit() == density.Brix.Symbol() {
		g = density.FromRefractometer(g.Amount(), b.WortCorrection)
	}

	sg := density.NewInSG(g.InSG())

	return &sg
}

// boilAdditions returns the boil hops and misc of rec, from the longest
// (hops first on a tie), with the time each was added.
func boilAdditions(rec recipe.Recipe, log Log) []BoilAddition {
	var additions []BoilAddition

	for i, h := range rec.Hops {
		if h.Application.Type != hop.BoilApplication {
			continue
		}

		a := BoilAddition{Ingredient: HopIngredient, Index: i, Minute: h.Application.Duration}

		if j := slices.IndexFunc(log.HopAdditions, func(added HopAddition) bool { return added.Hop == i }); j >= 0 {
			a.AddedAt = log.HopAdditions[j].AddedAt
		}

		additions = append(additions, a)
	}

	for i, m := range rec.Misc {
		if m.Use != recipe.BoilMisc {
			continue
		}

		a := BoilAddition{Ingredient: MiscIngredient, Index: i, Minute: m.Time}

		if j := slices.IndexFunc(log.MiscAdditions, func(added MiscAddition) bool { return added.Misc == i }); j >= 0 {
			a.AddedAt = log.MiscAdditions[j].AddedAt
		}

		additions = append(additions, a)
	}

	slices.SortStableFunc(additions, func(a, b BoilAddition) int { return b.Minute - a.Minute })

	return additions
}

// efficiency returns the brewhouse efficiency the brew-day measurements
// imply, or nil; postBoil is the gravity of the post-boil point, or nil.
func efficiency(rec recipe.Recipe, brew BrewReport, postBoil *density.Density) *float64 {
	var e float64

	endOfBoil := brew.OriginalGravity.Actual
	if postBoil != nil {
		endOfBoil = postBoil
	}

	switch {
	case endOfBoil != nil && brew.PostBoilVolume.Actual != nil:
		e = rec.Efficiency(*endOfBoil, *brew.PostBoilVolume.Actual)
	case brew.PreBoilGravity.Actual != nil && brew.PreBoilVolume.Actual != nil:
		e = rec.PreBoilEfficiency(*brew.PreBoilGravity.Actual, *brew.PreBoilVolume.Actual)
	default:
		return nil
	}

	if math.IsNaN(e) || math.IsInf(e, 0) {
		return nil
	}

	return &e
}
