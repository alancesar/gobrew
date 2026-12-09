package batch

import (
	"errors"
	"strings"
	"time"

	"gobrew/pkg/measure/temperature"
)

type (
	// Conditioning records the conditioning of a batch after packaging: target
	// duration, temperature, explicit completion date and notes. A batch has at
	// most one conditioning record. Conditioning starts on [Batch.PackagedOn].
	Conditioning struct {
		// Days is the target conditioning duration in days; zero falls back in
		// the report to [Carbonation.Days] when positive.
		Days int
		// Temperature is the conditioning temperature; nil falls back in the
		// report to [Carbonation.Temperature] for forced carbonation only.
		Temperature *temperature.Temperature
		// EndedOn is the day conditioning was explicitly completed, at
		// midnight UTC (see [Date]); zero means not explicitly ended.
		EndedOn time.Time
		// Notes holds conditioning observations; empty when not given.
		Notes string
	}

	// ConditioningReport is the conditioning of a batch, derived by
	// [NewReport].
	ConditioningReport struct {
		// Status is pending before packaging (or before PackagedOn), current
		// while conditioning, and done once EndedOn or CompletedOn is set or
		// ReadyOn is reached.
		Status StepStatus
		// StartedOn is [Batch.PackagedOn]; zero while not packaged.
		StartedOn time.Time
		// StartedDay is n in "Dn", from the brew day (D0) to StartedOn; nil
		// when either date is zero.
		StartedDay *int
		// Conditioning is the recorded conditioning step; nil while not
		// recorded.
		Conditioning *Conditioning
		// Days is the effective target duration in days (Conditioning.Days,
		// else Carbonation.Days); zero when neither is set.
		Days int
		// Temperature is the effective conditioning temperature
		// (Conditioning.Temperature, else Carbonation.Temperature for forced
		// carbonation only); nil when neither is available.
		Temperature *temperature.Temperature
		// ReadyOn is StartedOn plus Days; zero when StartedOn is zero or Days
		// is zero.
		ReadyOn time.Time
		// ReadyDay is n in "Dn" for ReadyOn; nil when ReadyOn or BrewedOn is
		// zero.
		ReadyDay *int
		// EndedOn is the effective completion day when Status is [DoneStep]:
		// Conditioning.EndedOn, else the earlier of ReadyOn and
		// [Batch.CompletedOn] when reached or set; zero while not done.
		EndedOn time.Time
		// EndedDay is n in "Dn" for EndedOn; nil when EndedOn or BrewedOn is
		// zero.
		EndedDay *int
		// ElapsedDays is the whole days from StartedOn to EndedOn when done or
		// to now while current, clamped to at least 0; nil while pending or
		// without StartedOn.
		ElapsedDays *int
		// RemainingDays is the days left until ReadyOn (0 when done); nil when
		// Days is zero or Status is [PendingStep].
		RemainingDays *int
		// Progress is the unrounded completion fraction in [0, 1]: 1 when
		// Status is [DoneStep], ElapsedDays / Days when current with Days > 0,
		// and nil otherwise.
		Progress *float64
	}
)

// newConditioningReport derives the conditioning of b from its log on the day
// now.
func newConditioningReport(b Batch, log Log, now time.Time) ConditioningReport {
	report := ConditioningReport{
		Status:      PendingStep,
		StartedOn:   b.PackagedOn,
		StartedDay:  eventDay(b, b.PackagedOn),
		Days:        conditioningDays(log),
		Temperature: conditioningTemperature(log),
	}

	if log.Conditioning != nil {
		c := *log.Conditioning
		report.Conditioning = &c
	}

	if !b.PackagedOn.IsZero() && report.Days > 0 {
		report.ReadyOn = Date(b.PackagedOn).AddDate(0, 0, report.Days)
		report.ReadyDay = eventDay(b, report.ReadyOn)
	}

	today := Date(now)

	if ended := conditioningEnd(b, log, report.ReadyOn, today); !ended.IsZero() {
		report.Status = DoneStep
		report.EndedOn = ended
		report.EndedDay = eventDay(b, ended)
		report.Progress = new(1.0)

		if !b.PackagedOn.IsZero() {
			elapsed := max(daysBetween(b.PackagedOn, ended), 0)
			report.ElapsedDays = &elapsed
		}

		if report.Days > 0 {
			report.RemainingDays = new(0)
		}

		return report
	}

	if b.PackagedOn.IsZero() || today.Before(Date(b.PackagedOn)) {
		return report
	}

	report.Status = CurrentStep

	elapsed := daysBetween(b.PackagedOn, today)
	report.ElapsedDays = &elapsed

	if report.Days > 0 {
		remaining := max(report.Days-elapsed, 0)
		progress := float64(elapsed) / float64(report.Days)
		report.RemainingDays = &remaining
		report.Progress = &progress
	}

	return report
}

// Validate returns every problem in the conditioning, joined, each wrapping
// [ErrInvalidLog]. Days must not be negative; temperature, when given, must be
// finite; end date, when given, must be a day at midnight UTC (see [Date]); and
// at least one of days, temperature, end date or notes must be set.
func (c Conditioning) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if c.Days < 0 {
		invalid("days must not be negative, got %d", c.Days)
	}

	if c.Temperature != nil && !finite(c.Temperature.Amount()) {
		invalid("temperature must be a number, got %v", c.Temperature.Amount())
	}

	if !c.EndedOn.IsZero() && !Date(c.EndedOn).Equal(c.EndedOn.UTC()) {
		invalid("end date must be a day at midnight UTC (see Date), got %v", c.EndedOn)
	}

	if c.Days <= 0 && c.Temperature == nil && c.EndedOn.IsZero() && strings.TrimSpace(c.Notes) == "" {
		invalid("conditioning has no duration, temperature, end date or notes")
	}

	return errors.Join(errs...)
}

// conditioningDays returns the target conditioning duration in days from the
// conditioning record, falling back to the carbonation record when positive.
func conditioningDays(log Log) int {
	if log.Conditioning != nil && log.Conditioning.Days > 0 {
		return log.Conditioning.Days
	}

	if log.Carbonation != nil && log.Carbonation.Days > 0 {
		return log.Carbonation.Days
	}

	return 0
}

// conditioningTemperature returns the conditioning temperature from the
// conditioning record, falling back to forced carbonation temperature only.
func conditioningTemperature(log Log) *temperature.Temperature {
	if log.Conditioning != nil && log.Conditioning.Temperature != nil {
		t := *log.Conditioning.Temperature

		return &t
	}

	if log.Carbonation != nil && log.Carbonation.Method == ForcedCarbonation && log.Carbonation.Temperature != nil {
		t := *log.Carbonation.Temperature

		return &t
	}

	return nil
}

// conditioningEnd returns the effective completion day of conditioning, or the
// zero time while it is not done.
func conditioningEnd(b Batch, log Log, readyOn, today time.Time) time.Time {
	if log.Conditioning != nil && !log.Conditioning.EndedOn.IsZero() {
		return Date(log.Conditioning.EndedOn)
	}

	if !b.CompletedOn.IsZero() {
		completed := Date(b.CompletedOn)
		if !readyOn.IsZero() && readyOn.Before(completed) {
			return readyOn
		}

		return completed
	}

	if !readyOn.IsZero() && !today.Before(readyOn) {
		return readyOn
	}

	return time.Time{}
}

// daysBetween returns the whole calendar days between start and end, using
// [Date].
func daysBetween(start, end time.Time) int {
	return int(Date(end).Sub(Date(start)).Hours() / 24)
}
