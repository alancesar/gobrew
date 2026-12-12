package batch

import (
	"errors"
	"strings"
	"time"
)

const (
	// maxTastingScore is the top of the 0–5 tasting scale.
	maxTastingScore = 5.0
)

type (
	// Tasting records the sensory evaluation of a batch: tasting date, scores
	// on a 0–5 scale for appearance, aroma, flavor, body and carbonation, an
	// optional overall score override, impressions and adjustments for the
	// next brew. A batch has at most one tasting record.
	Tasting struct {
		// TastedOn is the day the batch was tasted, at midnight UTC (see
		// [Date]); zero falls back in the report to [Batch.CompletedOn].
		TastedOn time.Time
		// Appearance is the appearance score in [0, 5]; nil when not scored.
		Appearance *float64
		// Aroma is the aroma score in [0, 5]; nil when not scored.
		Aroma *float64
		// Flavor is the flavor score in [0, 5]; nil when not scored.
		Flavor *float64
		// Body is the body / mouthfeel score in [0, 5]; nil when not scored.
		Body *float64
		// Carbonation is the carbonation score in [0, 5]; nil when not scored.
		Carbonation *float64
		// Overall is an explicit overall score in [0, 5]; nil falls back in
		// the report to the arithmetic mean of the scored criteria.
		Overall *float64
		// Impressions holds sensory impressions; empty when not given.
		Impressions string
		// NextTime holds adjustments to make on the next brew; empty when not
		// given.
		NextTime string
	}

	// TastingReport is the tasting evaluation of a batch, derived by
	// [NewReport]. Values are not rounded.
	TastingReport struct {
		// TastedOn is Tasting.TastedOn when set, else [Batch.CompletedOn] when
		// a tasting is recorded; zero when no tasting or date is available.
		TastedOn time.Time
		// Day is n in "Dn", from the brew day (D0) to TastedOn; nil when
		// either date is zero.
		Day *int
		// DaysAfterPackaging is the whole days from [Batch.PackagedOn] to
		// TastedOn when both are set and TastedOn is on or after PackagedOn;
		// nil otherwise.
		DaysAfterPackaging *int
		// Tasting is the recorded tasting evaluation; nil while not recorded.
		Tasting *Tasting
		// Overall is Tasting.Overall when recorded, else the unrounded
		// arithmetic mean of the scored criteria (Appearance, Aroma, Flavor,
		// Body, Carbonation); nil while neither is available.
		Overall *float64
	}
)

// newTastingReport derives the tasting evaluation of b from its log.
func newTastingReport(b Batch, log Log) TastingReport {
	if log.Tasting == nil {
		return TastingReport{}
	}

	t := cloneTasting(*log.Tasting)

	tastedOn := t.TastedOn
	if tastedOn.IsZero() {
		tastedOn = b.CompletedOn
	}

	report := TastingReport{
		TastedOn: tastedOn,
		Day:      eventDay(b, tastedOn),
		Tasting:  &t,
		Overall:  tastingOverall(t),
	}

	if !b.PackagedOn.IsZero() && !tastedOn.IsZero() && !Date(tastedOn).Before(Date(b.PackagedOn)) {
		days := daysBetween(b.PackagedOn, tastedOn)
		report.DaysAfterPackaging = &days
	}

	return report
}

// Validate returns every problem in the tasting, joined, each wrapping
// [ErrInvalidLog]. The tasting date, when given, must be a day at midnight UTC
// (see [Date]); each score, when given, must be finite and in [0, 5]; and at
// least one of tasting date, a score, impressions or next-time notes must be
// set.
func (t Tasting) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if !t.TastedOn.IsZero() && !Date(t.TastedOn).Equal(t.TastedOn.UTC()) {
		invalid("tasting date must be a day at midnight UTC (see Date), got %v", t.TastedOn)
	}

	hasScore := false

	for _, s := range []struct {
		name  string
		value *float64
	}{
		{"appearance", t.Appearance},
		{"aroma", t.Aroma},
		{"flavor", t.Flavor},
		{"body", t.Body},
		{"carbonation", t.Carbonation},
		{"overall", t.Overall},
	} {
		if s.value == nil {
			continue
		}

		hasScore = true

		if !finite(*s.value) || *s.value < 0 || *s.value > maxTastingScore {
			invalid("%s score must be in [0, %g], got %v", s.name, maxTastingScore, *s.value)
		}
	}

	if t.TastedOn.IsZero() && !hasScore &&
		strings.TrimSpace(t.Impressions) == "" && strings.TrimSpace(t.NextTime) == "" {
		invalid("tasting has no date, score, impressions or next-time notes")
	}

	return errors.Join(errs...)
}

// cloneTasting returns a copy of t with independent score pointers.
func cloneTasting(t Tasting) Tasting {
	t.Appearance = cloneFloat(t.Appearance)
	t.Aroma = cloneFloat(t.Aroma)
	t.Flavor = cloneFloat(t.Flavor)
	t.Body = cloneFloat(t.Body)
	t.Carbonation = cloneFloat(t.Carbonation)
	t.Overall = cloneFloat(t.Overall)

	return t
}

// cloneFloat returns a copy of p, or nil.
func cloneFloat(p *float64) *float64 {
	if p == nil {
		return nil
	}

	v := *p

	return &v
}

// tastingOverall returns the explicit overall score of t, or the unrounded
// arithmetic mean of its scored criteria, or nil when none is scored.
func tastingOverall(t Tasting) *float64 {
	if t.Overall != nil {
		return cloneFloat(t.Overall)
	}

	var sum float64

	count := 0

	for _, s := range []*float64{t.Appearance, t.Aroma, t.Flavor, t.Body, t.Carbonation} {
		if s == nil {
			continue
		}

		sum += *s
		count++
	}

	if count == 0 {
		return nil
	}

	mean := sum / float64(count)

	return &mean
}
