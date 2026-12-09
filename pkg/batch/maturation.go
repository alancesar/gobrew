package batch

import (
	"errors"
	"slices"
	"strings"
	"time"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
)

const (
	// PrimaryVessel keeps the beer in the primary fermenter during maturation
	// (no racking).
	PrimaryVessel Vessel = "primary"
	// SecondaryVessel racks the beer to a secondary vessel (carboy, tank or
	// keg) for maturation.
	SecondaryVessel Vessel = "secondary"
	// BarrelVessel racks the beer to a wood barrel for aging.
	BarrelVessel Vessel = "barrel"
)

var (
	vessels = []Vessel{PrimaryVessel, SecondaryVessel, BarrelVessel}

	maturationUnits = []recipe.MiscUnit{recipe.GramMisc, recipe.MilliliterMisc, recipe.ItemMisc}
)

type (
	// Vessel is the container used during maturation.
	Vessel string

	// Maturation records the optional maturation step of a batch after
	// fermentation: vessel (primary, secondary racking or wood barrel), barrel
	// details, start date, target duration, temperature, completion date and
	// notes. A batch has at most one maturation record.
	Maturation struct {
		// Vessel is where the beer matures (primary, secondary or barrel);
		// empty when not given.
		Vessel Vessel
		// Barrel describes the wood barrel (wood, toast, previous spirit or
		// wine, fill count); only valid when Vessel is [BarrelVessel].
		Barrel string
		// StartedOn is the day maturation or racking began, at midnight UTC
		// (see [Date]); zero when not started yet.
		StartedOn time.Time
		// Days is the target maturation duration in days; zero when not given.
		Days int
		// Temperature is the target or cellar maturation temperature; nil when
		// not given.
		Temperature *temperature.Temperature
		// EndedOn is the day maturation was explicitly completed, at midnight
		// UTC (see [Date]); zero when not explicitly ended.
		EndedOn time.Time
		// Notes holds maturation observations; empty when not given.
		Notes string
	}

	// MaturationAddition records an ingredient added during maturation (fruit,
	// coffee, vanilla, oak cubes, spices). It may refer to a secondary misc of
	// the recipe or be recorded ad hoc.
	MaturationAddition struct {
		// ID identifies a stored addition; zero means not stored yet.
		ID int64
		// Misc is the optional index of a [recipe.SecondaryMisc] ingredient in
		// [recipe.Recipe.Misc]; nil for an ad-hoc addition.
		Misc *int
		// Name is the ingredient added; required when Misc is nil, optional
		// override otherwise (falls back to the recipe misc's name in the
		// report).
		Name string
		// Amount is the quantity added, in Unit; zero when not given (falls
		// back to the recipe misc's amount when Misc is set). Must be paired
		// with Unit.
		Amount float64
		// Unit is the unit of Amount (g, ml or item); empty when Amount is
		// zero (falls back to the recipe misc's unit when Misc is set).
		Unit recipe.MiscUnit
		// AddedAt is when the ingredient went in; required.
		AddedAt time.Time
		// RemovedAt is when the ingredient was removed; zero while still in or
		// not removed.
		RemovedAt time.Time
		// Notes holds observations about the addition; empty when not given.
		Notes string
	}

	// MaturationReport is the optional maturation of a batch, derived by
	// [NewReport]. Values are not rounded.
	MaturationReport struct {
		// Active reports whether maturation has any recorded data (the
		// maturation record, additions or maturation-stage measurements).
		Active bool
		// Status is pending before StartedOn, current while maturing, and done
		// once EndedOn or [Batch.PackagedOn] (on or after StartedOn) is set.
		Status StepStatus
		// Maturation is the recorded maturation step; nil while not recorded.
		Maturation *Maturation
		// StartedOn is Maturation.StartedOn; zero while not started.
		StartedOn time.Time
		// StartedDay is n in "Dn", from the brew day (D0) to StartedOn; nil
		// when either date is zero.
		StartedDay *int
		// Days is Maturation.Days; zero when not given.
		Days int
		// ReadyOn is StartedOn plus Days; zero when StartedOn or Days is zero.
		ReadyOn time.Time
		// ReadyDay is n in "Dn" for ReadyOn; nil when ReadyOn or BrewedOn is
		// zero.
		ReadyDay *int
		// EndedOn is the effective completion day when Status is [DoneStep]:
		// Maturation.EndedOn, else [Batch.PackagedOn] when on or after
		// StartedOn; zero while not done.
		EndedOn time.Time
		// EndedDay is n in "Dn" for EndedOn; nil when EndedOn or BrewedOn is
		// zero.
		EndedDay *int
		// ElapsedDays is the whole days from StartedOn to EndedOn when done or
		// to now while current, clamped to at least 0; nil while pending or
		// without StartedOn.
		ElapsedDays *int
		// RemainingDays is the days left until ReadyOn (0 when done or ReadyOn
		// is reached); nil when Days is zero or Status is [PendingStep].
		RemainingDays *int
		// Progress is the unrounded completion fraction in [0, 1]: 1 when
		// Status is [DoneStep], min(ElapsedDays / Days, 1) when current with
		// Days > 0, and nil otherwise.
		Progress *float64
		// Additions holds the maturation additions of the log, by addition
		// time, with resolved recipe details, days Dn and contact duration.
		Additions []MaturationAdditionState
		// Readings holds the gravity measurements of [MaturationStage], by
		// time, corrected as fermentation readings.
		Readings []Reading
		// Gravity is the latest corrected gravity in [MaturationStage], in SG;
		// nil before any.
		Gravity *density.Density
		// PHReadings holds the pH measurements of [MaturationStage], by time.
		PHReadings []PHReading
		// PH is the latest pH measured in [MaturationStage]; nil before any.
		PH *float64
		// Temperature is the latest temperature measured in [MaturationStage];
		// nil before any.
		Temperature *temperature.Temperature
		// TargetTemperature is Maturation.Temperature; nil when not set.
		TargetTemperature *temperature.Temperature
		// InRange reports Temperature within TargetTemperature ±1 °C, limits
		// included; false when either temperature is missing.
		InRange bool
	}

	// MaturationAdditionState is a maturation addition with its resolved
	// ingredient details, days Dn and contact duration.
	MaturationAdditionState struct {
		// Addition is the recorded addition.
		Addition MaturationAddition
		// Name is Addition.Name when set, else the referenced recipe misc's
		// name.
		Name string
		// Amount is Addition.Amount when positive, else the referenced recipe
		// misc's amount when Addition.Unit is also empty.
		Amount float64
		// Unit is Addition.Unit when set, else the referenced recipe misc's
		// unit when Addition.Amount is also zero.
		Unit recipe.MiscUnit
		// AddedDay is n in "Dn" for AddedAt; nil without a brew day.
		AddedDay *int
		// RemovedDay is n in "Dn" for RemovedAt; nil while not removed or
		// without a brew day.
		RemovedDay *int
		// ContactDays is the whole calendar days from AddedAt to RemovedAt
		// (or to the effective end of maturation when done, or to now while
		// still in), clamped to at least 0.
		ContactDays int
	}

	// PHReading is a pH measurement with its day Dn.
	PHReading struct {
		Measurement
		// Day is n in "Dn", from the brew day (see [Batch.Day]); nil without a
		// brew day.
		Day *int
		// PH is the measured pH value.
		PH float64
	}
)

// newMaturationReport derives the optional maturation of b from its log,
// brewing rec with the statistics stats, on the day now.
func newMaturationReport(b Batch, rec recipe.Recipe, stats recipe.Stats, log Log, now time.Time) MaturationReport {
	readings, phReadings, temp, hasMeasurement := maturationMeasurements(b, stats.Gravity.Original, log)

	report := MaturationReport{
		Active:      log.Maturation != nil || len(log.MaturationAdditions) > 0 || hasMeasurement,
		Status:      PendingStep,
		Readings:    readings,
		PHReadings:  phReadings,
		Temperature: temp,
	}

	if len(readings) > 0 {
		sg := readings[len(readings)-1].SG
		report.Gravity = &sg
	}

	if len(phReadings) > 0 {
		ph := phReadings[len(phReadings)-1].PH
		report.PH = &ph
	}

	today := Date(now)

	if log.Maturation != nil {
		m := cloneMaturation(*log.Maturation)
		report.Maturation = &m
		report.StartedOn = m.StartedOn
		report.StartedDay = eventDay(b, m.StartedOn)
		report.Days = m.Days
		report.TargetTemperature = cloneTemperature(m.Temperature)

		if report.Temperature != nil && report.TargetTemperature != nil {
			target := report.TargetTemperature.InCelsius()
			actual := report.Temperature.InCelsius()
			report.InRange = actual >= target-targetTolerance && actual <= target+targetTolerance
		}

		applyMaturationTimeline(&report, b, m, today)
	}

	report.Additions = maturationAdditionStates(b, rec, log.MaturationAdditions, report.Status, report.EndedOn, today)

	return report
}

// Validate returns every problem in the maturation, joined, each wrapping
// [ErrInvalidLog]. Vessel, when given, must be a known vessel; barrel details
// require [BarrelVessel]; dates, when given, must be days at midnight UTC (see
// [Date]); end date needs a start date and must not come before it; days must
// not be negative; temperature, when given, must be finite; and at least one
// field must be set.
func (m Maturation) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if m.Vessel != "" && !slices.Contains(vessels, m.Vessel) {
		invalid("unknown vessel %q", m.Vessel)
	}

	if strings.TrimSpace(m.Barrel) != "" && m.Vessel != BarrelVessel {
		invalid("barrel details require vessel %q", BarrelVessel)
	}

	m.validateDates(invalid)

	if m.Days < 0 {
		invalid("days must not be negative, got %d", m.Days)
	}

	if m.Temperature != nil && !finite(m.Temperature.Amount()) {
		invalid("temperature must be a number, got %v", m.Temperature.Amount())
	}

	if m.Vessel == "" && strings.TrimSpace(m.Barrel) == "" && m.StartedOn.IsZero() &&
		m.Days <= 0 && m.Temperature == nil && m.EndedOn.IsZero() && strings.TrimSpace(m.Notes) == "" {
		invalid("maturation has no vessel, dates, duration, temperature or notes")
	}

	return errors.Join(errs...)
}

// Validate returns every problem in the maturation addition, joined, each
// wrapping [ErrInvalidLog]. When Misc is set it must refer to a
// [recipe.SecondaryMisc] of rec; when nil, Name is required. Amount and Unit
// must be given or omitted together, with a positive amount and a known unit.
// AddedAt is required, and RemovedAt, when given, must not come before it.
func (a MaturationAddition) Validate(rec recipe.Recipe) error {
	var errs []error

	invalid := reporter(&errs)

	switch {
	case a.Misc == nil:
		if strings.TrimSpace(a.Name) == "" {
			invalid("maturation addition has no name")
		}
	case *a.Misc < 0 || *a.Misc >= len(rec.Misc):
		invalid("misc %d is not in the recipe, which has %d", *a.Misc, len(rec.Misc))
	case rec.Misc[*a.Misc].Use != recipe.SecondaryMisc:
		invalid("misc %d is not a secondary addition", *a.Misc)
	}

	a.validateAmount(invalid)

	if a.AddedAt.IsZero() {
		invalid("maturation addition has no addition time")
	}

	if !a.RemovedAt.IsZero() && !a.AddedAt.IsZero() && a.RemovedAt.Before(a.AddedAt) {
		invalid("maturation addition removed at %v, before it was added at %v", a.RemovedAt, a.AddedAt)
	}

	return errors.Join(errs...)
}

// validateDates reports invalid start or end dates of m.
func (m Maturation) validateDates(invalid func(format string, args ...any)) {
	if !m.StartedOn.IsZero() && !Date(m.StartedOn).Equal(m.StartedOn.UTC()) {
		invalid("start date must be a day at midnight UTC (see Date), got %v", m.StartedOn)
	}

	if !m.EndedOn.IsZero() && !Date(m.EndedOn).Equal(m.EndedOn.UTC()) {
		invalid("end date must be a day at midnight UTC (see Date), got %v", m.EndedOn)
	}

	if !m.EndedOn.IsZero() {
		switch {
		case m.StartedOn.IsZero():
			invalid("end date needs a start date")
		case m.EndedOn.Before(m.StartedOn):
			invalid("end date %s is before the start date %s", day(m.EndedOn), day(m.StartedOn))
		}
	}
}

// validateAmount reports an invalid or unpaired amount and unit on a.
func (a MaturationAddition) validateAmount(invalid func(format string, args ...any)) {
	if a.Amount != 0 && !positive(a.Amount) {
		invalid("amount must be positive, got %v", a.Amount)
	}

	if a.Unit != "" && !slices.Contains(maturationUnits, a.Unit) {
		invalid("unknown unit %q", a.Unit)
	}

	if a.Amount > 0 && a.Unit == "" {
		invalid("amount needs a unit")
	}

	if a.Amount == 0 && a.Unit != "" {
		invalid("unit needs a positive amount")
	}
}

// applyMaturationTimeline populates the status, ready/end dates, elapsed and
// remaining days and progress on report from m.
func applyMaturationTimeline(report *MaturationReport, b Batch, m Maturation, today time.Time) {
	if !m.StartedOn.IsZero() && m.Days > 0 {
		report.ReadyOn = Date(m.StartedOn).AddDate(0, 0, m.Days)
		report.ReadyDay = eventDay(b, report.ReadyOn)
	}

	if ended := maturationEnd(b, m); !ended.IsZero() {
		report.Status = DoneStep
		report.EndedOn = ended
		report.EndedDay = eventDay(b, ended)
		report.Progress = new(1.0)

		if !m.StartedOn.IsZero() {
			elapsed := max(daysBetween(m.StartedOn, ended), 0)
			report.ElapsedDays = &elapsed
		}

		if m.Days > 0 {
			report.RemainingDays = new(0)
		}

		return
	}

	if m.StartedOn.IsZero() || today.Before(Date(m.StartedOn)) {
		return
	}

	report.Status = CurrentStep

	elapsed := daysBetween(m.StartedOn, today)
	report.ElapsedDays = &elapsed

	if m.Days > 0 {
		remaining := max(m.Days-elapsed, 0)
		progress := min(float64(elapsed)/float64(m.Days), 1.0)
		report.RemainingDays = &remaining
		report.Progress = &progress
	}
}

// maturationEnd returns the effective completion day of maturation, or zero
// while it has not ended.
func maturationEnd(b Batch, m Maturation) time.Time {
	if !m.EndedOn.IsZero() {
		return Date(m.EndedOn)
	}

	if !m.StartedOn.IsZero() && !b.PackagedOn.IsZero() && !Date(b.PackagedOn).Before(Date(m.StartedOn)) {
		return Date(b.PackagedOn)
	}

	return time.Time{}
}

// maturationMeasurements extracts gravity readings, pH readings and the latest
// temperature from measurements of [MaturationStage].
func maturationMeasurements(b Batch, plannedOG density.Density, log Log) (
	readings []Reading,
	phReadings []PHReading,
	latestTemp *temperature.Temperature,
	hasAny bool,
) {
	og := log.rawOriginal(plannedOG)

	for _, m := range log.Measurements {
		if m.Stage != MaturationStage {
			continue
		}

		hasAny = true

		if m.Gravity != nil {
			r := Reading{Measurement: m, SG: log.corrected(m, b, og)}
			r.Day, _ = b.Day(m.TakenAt)
			readings = append(readings, r)
		}

		if m.PH != nil {
			phReadings = append(phReadings, PHReading{
				Measurement: m,
				Day:         eventDay(b, m.TakenAt),
				PH:          *m.PH,
			})
		}

		if m.Temperature != nil {
			latestTemp = cloneTemperature(m.Temperature)
		}
	}

	return readings, phReadings, latestTemp, hasAny
}

// maturationAdditionStates resolves each addition against rec and derives its
// days Dn and contact duration.
func maturationAdditionStates(
	b Batch,
	rec recipe.Recipe,
	additions []MaturationAddition,
	status StepStatus,
	endedOn, today time.Time,
) []MaturationAdditionState {
	if len(additions) == 0 {
		return nil
	}

	states := make([]MaturationAdditionState, len(additions))

	for i, a := range additions {
		cloned := cloneMaturationAddition(a)
		name, amount, unit := resolveAdditionDetails(cloned, rec)

		end := today
		switch {
		case !cloned.RemovedAt.IsZero():
			end = cloned.RemovedAt
		case status == DoneStep && !endedOn.IsZero():
			end = endedOn
		}

		states[i] = MaturationAdditionState{
			Addition:    cloned,
			Name:        name,
			Amount:      amount,
			Unit:        unit,
			AddedDay:    eventDay(b, cloned.AddedAt),
			RemovedDay:  eventDay(b, cloned.RemovedAt),
			ContactDays: max(daysBetween(cloned.AddedAt, end), 0),
		}
	}

	return states
}

// resolveAdditionDetails returns the effective name, amount and unit of a,
// falling back to rec.Misc[*a.Misc] when omitted.
func resolveAdditionDetails(a MaturationAddition, rec recipe.Recipe) (string, float64, recipe.MiscUnit) {
	name, amount, unit := a.Name, a.Amount, a.Unit
	if a.Misc == nil || *a.Misc < 0 || *a.Misc >= len(rec.Misc) {
		return name, amount, unit
	}

	m := rec.Misc[*a.Misc]
	if strings.TrimSpace(name) == "" {
		name = m.Name
	}

	if amount == 0 && unit == "" {
		amount = m.Amount
		unit = m.Unit
	}

	return name, amount, unit
}

// cloneMaturation returns a copy of m with an independent temperature pointer.
func cloneMaturation(m Maturation) Maturation {
	m.Temperature = cloneTemperature(m.Temperature)

	return m
}

// cloneMaturationAddition returns a copy of a with an independent misc pointer.
func cloneMaturationAddition(a MaturationAddition) MaturationAddition {
	if a.Misc != nil {
		idx := *a.Misc
		a.Misc = &idx
	}

	return a
}

// cloneTemperature returns a copy of p, or nil.
func cloneTemperature(p *temperature.Temperature) *temperature.Temperature {
	if p == nil {
		return nil
	}

	t := *p

	return &t
}
