package batch

import (
	"math"
	"time"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/alcohol"
	"gobrew/pkg/recipe/fermentation"
	"gobrew/pkg/recipe/yeast"
)

const (
	// donePoints is how far above the expected final gravity the projection
	// counts the fermentation as done: one gravity point.
	donePoints = 0.001
	// targetTolerance is how far, in °C, the temperature may be from the
	// target temperature of an event in progress.
	targetTolerance = 1
	// stablePoints is how far apart, in SG, two readings may be and still
	// count as equal for the end of fermentation: half a gravity point, the
	// same reading at three decimals.
	stablePoints = 0.0005
	// stableDays is how many days, at least, the end of fermentation needs
	// between the two readings it compares.
	stableDays = 2
	// gravityEpsilon absorbs float error when comparing gravities.
	gravityEpsilon = 1e-9
)

type (
	// FermentationReport is the fermentation of a batch.
	FermentationReport struct {
		// Readings holds the gravity readings by time: the original-gravity
		// point and every fermentation measurement with a gravity.
		Readings []Reading
		// Gravity is the latest fermentation reading, in SG; nil before any.
		Gravity *density.Density
		// Attenuation is the apparent attenuation so far, from the original
		// gravity (measured, else planned) to Gravity, as a decimal
		// fraction; the planned one is the recipe's.
		Attenuation Comparison[float64]
		// Alcohol is the ABV so far, as Attenuation, as a decimal fraction.
		Alcohol Comparison[float64]
		// Temperature is the latest fermentation temperature; nil before any.
		Temperature *temperature.Temperature
		// TargetTemperature is the target of the event in progress with a
		// temperature (a diacetyl rest, a cold crash), ±1 °C, else the
		// fermentation range of the recipe's yeast.
		TargetTemperature yeast.TemperatureRange
		// TargetEvent is the kind of the event that sets TargetTemperature;
		// empty for the yeast's range.
		TargetEvent EventKind
		// InRange reports Temperature within TargetTemperature, limits
		// included; false without a temperature.
		InRange bool
		// PitchedAt is when the yeast was pitched: the completion of the
		// pitching step, else its start, else the time of the original
		// gravity, else of the first reading. Zero without any.
		PitchedAt time.Time
		// Projection is the gravity projected from the readings down to the
		// final gravity the yeast's expected attenuation gives from the
		// original gravity (measured, else the recipe's), with the time
		// counted from PitchedAt. It is nil until two readings above that
		// final gravity fall over time.
		Projection *fermentation.Curve
		// DoneBy is when the projection comes within one gravity point of
		// the final gravity; zero without a projection.
		DoneBy time.Time
		// Events holds the events of the log, by planned start day.
		Events []EventState
		// Stability is the check for the end of fermentation.
		Stability Stability
		// FinalGravity is the recipe's final gravity and the final-gravity
		// point, corrected as a reading.
		FinalGravity Comparison[density.Density]
	}

	// EventState is an event with its status and the days Dn it actually
	// started and ended, nil while not yet or without a brew day.
	EventState struct {
		Event
		Status     StepStatus
		StartedDay *int
		EndedDay   *int
	}

	// Reading is a gravity measurement with its day and corrected gravity.
	Reading struct {
		// Measurement holds the raw reading: a gravity in Brix is from a
		// refractometer, in SG from a hydrometer.
		Measurement
		// Day is n in "Dn", from the brew day (see [Batch.Day]); zero
		// without a brew day.
		Day int
		// SG is the reading corrected: a refractometer reading of the
		// original gravity divided by the wort correction factor, one of
		// fermenting beer corrected by Terrill's formula against the
		// original gravity (measured, else planned). A hydrometer reading is
		// used as is.
		SG density.Density
	}

	// Stability is the check for the end of fermentation: the latest
	// fermentation reading against the most recent one taken at least two
	// days before it.
	Stability struct {
		// Previous and Latest are the readings compared; nil while missing.
		Previous, Latest *Reading
		// Stable reports their corrected gravities within half a point.
		Stable bool
	}
)

// newFermentationReport derives the fermentation of b from its log, brewing
// rec with the statistics stats.
func newFermentationReport(b Batch, rec recipe.Recipe, stats recipe.Stats, log Log) FermentationReport {
	og, fg := stats.Gravity.Original, stats.Gravity.Final
	if actual := log.wort(OriginalPoint, b); actual != nil {
		og = *actual
		fg = density.NewInSG((og.InSG()-1)*(1-rec.Yeast.ExpectedAttenuation()) + 1)
	}

	report := FermentationReport{
		Readings:          log.readings(b, stats.Gravity.Original),
		FinalGravity:      Comparison[density.Density]{Planned: stats.Gravity.Final, Actual: log.finalGravity(b, stats.Gravity.Original)},
		Attenuation:       Comparison[float64]{Planned: stats.Strength.Attenuation},
		Alcohol:           Comparison[float64]{Planned: stats.Strength.AlcoholByVolume},
		TargetTemperature: rec.Yeast.Temperature,
		Events:            log.eventStates(b),
	}

	for _, e := range log.Events {
		if e.Status() == CurrentStep && e.Temperature != nil && e.Kind != PitchEvent {
			c := e.Temperature.InCelsius()
			report.TargetTemperature = yeast.TemperatureRange{
				Min: temperature.NewInCelsius(c - targetTolerance),
				Max: temperature.NewInCelsius(c + targetTolerance),
			}
			report.TargetEvent = e.Kind
		}
	}

	for _, m := range log.Measurements {
		if m.Stage == FermentationStage && m.Temperature != nil {
			report.Temperature = m.Temperature
		}
	}

	if report.Temperature != nil {
		c := report.Temperature.InCelsius()
		report.InRange = c >= report.TargetTemperature.Min.InCelsius() && c <= report.TargetTemperature.Max.InCelsius()
	}

	for _, r := range report.Readings {
		if r.Stage == FermentationStage {
			report.Gravity = &r.SG
		}
	}

	if report.Gravity != nil {
		strength := alcohol.CalculateStrength(og, *report.Gravity)
		report.Attenuation.Actual = &strength.Attenuation
		report.Alcohol.Actual = &strength.AlcoholByVolume
	}

	report.Stability = stability(report.Readings)
	report.PitchedAt = log.pitchedAt(report.Readings)
	report.Projection, report.DoneBy = project(report.Readings, report.PitchedAt, fg)

	return report
}

// eventStates returns the events with their status and actual days.
func (l Log) eventStates(b Batch) []EventState {
	states := make([]EventState, len(l.Events))

	for i, e := range l.Events {
		states[i] = EventState{Event: e, Status: e.Status(), StartedDay: eventDay(b, e.StartedAt), EndedDay: eventDay(b, e.EndedAt)}
	}

	return states
}

// readings returns the original-gravity point, the fermentation
// measurements with a gravity and the final-gravity point, by time,
// corrected; plannedOG stands for the original gravity when it is not
// measured.
func (l Log) readings(b Batch, plannedOG density.Density) []Reading {
	og := l.rawOriginal(plannedOG)

	var readings []Reading

	for _, m := range l.Measurements {
		if m.Gravity == nil || (m.Point != OriginalPoint && m.Point != FinalPoint && m.Stage != FermentationStage) {
			continue
		}

		r := Reading{Measurement: m, SG: l.corrected(m, b, og)}
		r.Day, _ = b.Day(m.TakenAt)

		readings = append(readings, r)
	}

	return readings
}

// rawOriginal returns the original-gravity point as measured, or plannedOG
// when it is not.
func (l Log) rawOriginal(plannedOG density.Density) density.Density {
	if m, ok := l.Measurement(OriginalPoint); ok && m.Gravity != nil {
		return *m.Gravity
	}

	return plannedOG
}

// corrected returns the gravity of m, which must have one, in SG: the
// original-gravity point as wort, a refractometer reading by Terrill's
// formula against og, the raw original gravity, and a hydrometer reading as
// is.
func (l Log) corrected(m Measurement, b Batch, og density.Density) density.Density {
	switch {
	case m.Point == OriginalPoint:
		return *l.wort(OriginalPoint, b)
	case m.Gravity.Unit() == density.Brix.Symbol():
		return density.NewInSG(density.RefractometerCorrection(og, *m.Gravity, b.WortCorrection).InSG())
	default:
		return density.NewInSG(m.Gravity.InSG())
	}
}

// finalGravity returns the final-gravity point corrected as a reading, or
// nil; plannedOG stands for the original gravity when it is not measured.
func (l Log) finalGravity(b Batch, plannedOG density.Density) *density.Density {
	m, ok := l.Measurement(FinalPoint)
	if !ok || m.Gravity == nil {
		return nil
	}

	sg := l.corrected(m, b, l.rawOriginal(plannedOG))

	return &sg
}

// pitchedAt returns when the yeast was pitched (see
// [FermentationReport.PitchedAt]).
func (l Log) pitchedAt(readings []Reading) time.Time {
	if step, ok := l.Step(PitchingStage); ok {
		if !step.CompletedAt.IsZero() {
			return step.CompletedAt
		}

		return step.StartedAt
	}

	if m, ok := l.Measurement(OriginalPoint); ok {
		return m.TakenAt
	}

	if len(readings) > 0 {
		return readings[0].TakenAt
	}

	return time.Time{}
}

// project fits the readings, timed from pitchedAt, down to fg, and returns
// the curve and when it comes within one point of fg, or nil and zero.
func project(readings []Reading, pitchedAt time.Time, fg density.Density) (*fermentation.Curve, time.Time) {
	points := make([]fermentation.Reading, len(readings))
	for i, r := range readings {
		points[i] = fermentation.Reading{Elapsed: r.TakenAt.Sub(pitchedAt), Gravity: r.SG}
	}

	curve, err := fermentation.Fit(points, fg)
	if err != nil {
		return nil, time.Time{}
	}

	elapsed, ok := curve.TimeTo(density.NewInSG(fg.InSG() + donePoints))
	if !ok {
		return &curve, time.Time{}
	}

	return &curve, pitchedAt.Add(elapsed)
}

// stability compares the latest fermentation reading (or the final-gravity
// point) with the most recent one taken at least two days before it; the
// original-gravity point is left out.
func stability(readings []Reading) Stability {
	var fermenting []Reading

	for _, r := range readings {
		if r.Point != OriginalPoint {
			fermenting = append(fermenting, r)
		}
	}

	if len(fermenting) == 0 {
		return Stability{}
	}

	latest := fermenting[len(fermenting)-1]
	s := Stability{Latest: &latest}

	for i := len(fermenting) - 2; i >= 0; i-- {
		r := fermenting[i]
		if Date(latest.TakenAt).Sub(Date(r.TakenAt)) >= stableDays*24*time.Hour {
			s.Previous = &r
			s.Stable = math.Abs(latest.SG.InSG()-r.SG.InSG()) <= stablePoints+gravityEpsilon

			break
		}
	}

	return s
}

// eventDay returns the day Dn of t, or nil for a zero time or without a
// brew day.
func eventDay(b Batch, t time.Time) *int {
	if t.IsZero() {
		return nil
	}

	n, ok := b.Day(t)
	if !ok {
		return nil
	}

	return &n
}
