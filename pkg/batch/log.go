package batch

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
)

const (
	// PreparationStage is the first brew-day step: water, salts and
	// sanitizing.
	PreparationStage Stage = "preparation"
	// MillingStage is the milling of the grain.
	MillingStage Stage = "milling"
	// MashStage is the mash.
	MashStage Stage = "mash"
	// LauteringStage is the lautering and sparge, up to the pre-boil wort.
	LauteringStage Stage = "lautering"
	// BoilStage is the boil.
	BoilStage Stage = "boil"
	// ChillingStage is the chilling of the wort.
	ChillingStage Stage = "chilling"
	// PitchingStage is the last brew-day step: the yeast is pitched.
	PitchingStage Stage = "pitching"
	// FermentationStage is the fermentation, after the brew day.
	FermentationStage Stage = "fermentation"
	// MaturationStage is the optional maturation after the fermentation.
	MaturationStage Stage = "maturation"
	// ConditioningStage is the conditioning after packaging.
	ConditioningStage Stage = "conditioning"

	// PreBoilPoint is the wort collected before the boil.
	PreBoilPoint Point = "pre_boil"
	// PostBoilPoint is the wort in the kettle at the end of the boil.
	PostBoilPoint Point = "post_boil"
	// OriginalPoint is the original gravity, in the fermenter.
	OriginalPoint Point = "original"
	// FermenterPoint is the wort in the fermenter.
	FermenterPoint Point = "fermenter"
	// FinalPoint is the final gravity.
	FinalPoint Point = "final"

	// PendingStep is a step not started.
	PendingStep StepStatus = "pending"
	// CurrentStep is a step started and not completed.
	CurrentStep StepStatus = "current"
	// DoneStep is a completed step.
	DoneStep StepStatus = "done"

	maxPH = 14
)

var (
	// ErrInvalidLog is returned, wrapped, by the Validate methods of the
	// logbook records for each invalid field.
	ErrInvalidLog = errors.New("invalid logbook record")

	// BrewDay lists the brew-day steps in order.
	BrewDay = []Stage{
		PreparationStage, MillingStage, MashStage, LauteringStage, BoilStage, ChillingStage, PitchingStage,
	}

	stages = append(slices.Clone(BrewDay), FermentationStage, MaturationStage, ConditioningStage)

	points = []Point{PreBoilPoint, PostBoilPoint, OriginalPoint, FermenterPoint, FinalPoint}
)

type (
	// Stage is a step of the brew day, or a later stage of the batch.
	Stage string

	// Point names a measurement that stands for a planned value of the
	// recipe, compared by [NewReport]. A batch has at most one measurement
	// of each point.
	Point string

	// StepStatus is the state of a brew-day step, derived from its times by
	// [StepLog.Status].
	StepStatus string

	// Log is everything recorded for a batch.
	Log struct {
		// Steps holds the brew-day steps started, at most one per stage.
		Steps []StepLog
		// HopAdditions holds the boil additions made, at most one per hop.
		HopAdditions []HopAddition
		// MiscAdditions holds the boil misc additions made, at most one per
		// misc.
		MiscAdditions []MiscAddition
		// Measurements is ordered by the time they were taken.
		Measurements []Measurement
		// Events is ordered by their planned start day.
		Events []Event
		// Maturation is the optional maturation step after fermentation; nil
		// while not recorded.
		Maturation *Maturation
		// MaturationAdditions holds the ingredients added during maturation,
		// ordered by addition time.
		MaturationAdditions []MaturationAddition
		// Incidents is ordered by the time they occurred.
		Incidents []Incident
		// Carbonation is how the batch was carbonated; nil while not recorded.
		Carbonation *Carbonation
		// Packaging is how the batch was packaged; nil while not recorded.
		Packaging *Packaging
		// Conditioning is how the batch was conditioned after packaging; nil
		// while not recorded.
		Conditioning *Conditioning
		// Tasting is the sensory evaluation of the batch; nil while not
		// recorded.
		Tasting *Tasting
	}

	// StepLog records when a brew-day step started and was completed. A
	// zero time means not yet.
	StepLog struct {
		Stage       Stage
		StartedAt   time.Time
		CompletedAt time.Time
	}

	// HopAddition records when a boil hop of the recipe was added.
	HopAddition struct {
		// Hop is the index of the hop in [recipe.Recipe.Hops].
		Hop     int
		AddedAt time.Time
	}

	// MiscAddition records when a boil misc ingredient of the recipe, such
	// as a fining, was added.
	MiscAddition struct {
		// Misc is the index of the ingredient in [recipe.Recipe.Misc].
		Misc    int
		AddedAt time.Time
	}

	// Measurement is one entry of the logbook: a time, the stage it belongs
	// to, a description and any of a volume, a temperature, a pH and a
	// gravity. A nil value means not measured.
	Measurement struct {
		// ID identifies a stored measurement; zero means not stored yet.
		ID      int64
		Stage   Stage
		TakenAt time.Time
		// Point, when given, makes the measurement the actual value of a
		// planned one.
		Point       Point
		Description string
		Volume      *volume.Volume
		Temperature *temperature.Temperature
		PH          *float64
		// Gravity is a hydrometer reading in SG or a refractometer reading
		// in Brix.
		Gravity *density.Density
	}
)

// Measurement returns the measurement of the point, and false when there
// is none.
func (l Log) Measurement(p Point) (Measurement, bool) {
	i := slices.IndexFunc(l.Measurements, func(m Measurement) bool { return m.Point == p })
	if i < 0 {
		return Measurement{}, false
	}

	return l.Measurements[i], true
}

// ValidatePoint returns an error wrapping [ErrInvalidLog] when another
// measurement of the log (one with another ID) already has the point of m.
func (l Log) ValidatePoint(m Measurement) error {
	if m.Point == "" {
		return nil
	}

	if other, ok := l.Measurement(m.Point); ok && other.ID != m.ID {
		return fmt.Errorf("%w: point %q is already measured (measurement %d)", ErrInvalidLog, m.Point, other.ID)
	}

	return nil
}

// Step returns the record of the stage, and false when it has none.
func (l Log) Step(s Stage) (StepLog, bool) {
	i := slices.IndexFunc(l.Steps, func(step StepLog) bool { return step.Stage == s })
	if i < 0 {
		return StepLog{}, false
	}

	return l.Steps[i], true
}

// Status returns done when the step is completed, current when it is only
// started, and pending otherwise.
func (s StepLog) Status() StepStatus {
	switch {
	case !s.CompletedAt.IsZero():
		return DoneStep
	case !s.StartedAt.IsZero():
		return CurrentStep
	default:
		return PendingStep
	}
}

// Validate returns every problem in the step, joined, each wrapping
// [ErrInvalidLog]. The stage must be a brew-day step and the start time
// given; the completion, when given, must not come before the start.
func (s StepLog) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if !slices.Contains(BrewDay, s.Stage) {
		invalid("step %q is not a brew-day step", s.Stage)
	}

	if s.StartedAt.IsZero() {
		invalid("step %q has no start time", s.Stage)
	}

	if !s.CompletedAt.IsZero() && s.CompletedAt.Before(s.StartedAt) {
		invalid("step %q is completed at %v, before its start at %v", s.Stage, s.CompletedAt, s.StartedAt)
	}

	return errors.Join(errs...)
}

// Validate returns every problem in the addition, joined, each wrapping
// [ErrInvalidLog]. The hop must be a boil hop of rec and the time given.
func (a HopAddition) Validate(rec recipe.Recipe) error {
	var errs []error

	invalid := reporter(&errs)

	switch {
	case a.Hop < 0 || a.Hop >= len(rec.Hops):
		invalid("hop %d is not in the recipe, which has %d", a.Hop, len(rec.Hops))
	case rec.Hops[a.Hop].Application.Type != hop.BoilApplication:
		invalid("hop %d is not a boil addition", a.Hop)
	}

	if a.AddedAt.IsZero() {
		invalid("hop %d has no addition time", a.Hop)
	}

	return errors.Join(errs...)
}

// Validate returns every problem in the addition, joined, each wrapping
// [ErrInvalidLog]. The misc must be a boil misc of rec and the time given.
func (a MiscAddition) Validate(rec recipe.Recipe) error {
	var errs []error

	invalid := reporter(&errs)

	switch {
	case a.Misc < 0 || a.Misc >= len(rec.Misc):
		invalid("misc %d is not in the recipe, which has %d", a.Misc, len(rec.Misc))
	case rec.Misc[a.Misc].Use != recipe.BoilMisc:
		invalid("misc %d is not a boil addition", a.Misc)
	}

	if a.AddedAt.IsZero() {
		invalid("misc %d has no addition time", a.Misc)
	}

	return errors.Join(errs...)
}

// Validate returns every problem in the measurement, joined, each wrapping
// [ErrInvalidLog]. It needs a known stage, a time, a known point when one is
// given, and a description or a value. Volumes and gravities must be
// positive and the pH in (0, 14].
func (m Measurement) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if !slices.Contains(stages, m.Stage) {
		invalid("unknown stage %q", m.Stage)
	}

	if m.TakenAt.IsZero() {
		invalid("measurement has no time")
	}

	if m.Point != "" && !slices.Contains(points, m.Point) {
		invalid("unknown point %q", m.Point)
	}

	if m.Description == "" && m.Volume == nil && m.Temperature == nil && m.PH == nil && m.Gravity == nil {
		invalid("measurement has neither a description nor a value")
	}

	m.validateValues(invalid)

	return errors.Join(errs...)
}

// validateValues reports the values out of range.
func (m Measurement) validateValues(invalid func(format string, args ...any)) {
	if m.Volume != nil && !positive(m.Volume.Amount()) {
		invalid("volume must be positive, got %v", *m.Volume)
	}

	if m.Temperature != nil && !finite(m.Temperature.Amount()) {
		invalid("temperature must be a number, got %v", m.Temperature.Amount())
	}

	if m.PH != nil && (!positive(*m.PH) || *m.PH > maxPH) {
		invalid("pH must be in (0, %d], got %v", maxPH, *m.PH)
	}

	if m.Gravity != nil && !positive(m.Gravity.Amount()) {
		invalid("gravity must be positive, got %v", m.Gravity.Amount())
	}
}

// reporter returns a function that appends an error wrapping
// [ErrInvalidLog] to errs.
func reporter(errs *[]error) func(format string, args ...any) {
	return func(format string, args ...any) {
		*errs = append(*errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidLog}, args...)...))
	}
}

func positive(v float64) bool {
	return v > 0 && finite(v)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
