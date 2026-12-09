// Package style models a beer style and checks a recipe's vital statistics
// against the style's ranges.
package style

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/numeric"
)

// Verdict values.
const (
	// Unknown means the style defines no range for the statistic.
	Unknown Verdict = iota
	Below
	Within
	Above

	// comparePrecision is the number of decimal places kept when comparing a
	// statistic with a range limit, so floating-point noise (1.0600000000000001
	// against 1.06) does not push a value out of range.
	comparePrecision = 6
)

type (
	// Range is an inclusive interval. A Style leaves a range nil when the style
	// does not define it.
	Range[T any] struct {
		Min, Max T
	}

	// Style holds the BJCP 2021 vital statistics of a beer style. A nil range
	// means the guidelines give no figure (the statistics vary with the base
	// beer, as in 28A Brett Beer).
	Style struct {
		// ID is the BJCP code (for example "18B", or "X4" for a local style).
		// Sub-styles of 21B and 27A share it.
		ID string
		// Slug is the unique name of the style in the catalog
		// ("american-pale-ale"). Recipes refer to their style by it.
		Slug     string
		Name     string
		Category string

		OG, FG *Range[density.Density]
		// Bitterness is in IBU.
		Bitterness *Range[float64]
		Color      *Range[color.Color]
		// AlcoholByVolume uses decimal fractions (0.045 means 4.5%), like
		// alcohol.Strength.AlcoholByVolume.
		AlcoholByVolume *Range[float64]
		// Carbonation is the target dissolved CO₂, in volumes of CO₂.
		Carbonation *Range[float64]
	}

	// Stats are the vital statistics of a recipe or a finished beer.
	Stats struct {
		OG, FG density.Density
		// Bitterness is in IBU.
		Bitterness float64
		Color      color.Color
		// AlcoholByVolume is a decimal fraction (0.05 means 5%).
		AlcoholByVolume float64
	}

	// Verdict tells where a statistic lies relative to its style range.
	Verdict int

	// Result holds one verdict per vital statistic.
	Result struct {
		OG, FG, Bitterness, Color, AlcoholByVolume Verdict
	}
)

// String returns the verdict in lower case.
func (v Verdict) String() string {
	switch v {
	case Below:
		return "below"
	case Within:
		return "within"
	case Above:
		return "above"
	default:
		return "unknown"
	}
}

// InStyle reports whether every statistic the style defines is within its
// range. Statistics without a range (Unknown) do not count against the beer.
func (r Result) InStyle() bool {
	for _, v := range []Verdict{r.OG, r.FG, r.Bitterness, r.Color, r.AlcoholByVolume} {
		if v == Below || v == Above {
			return false
		}
	}

	return true
}

// Check compares stats with the style's ranges. Limits are inclusive: a value
// equal to Min or Max is Within. Gravity is compared in SG and color in SRM.
func (s Style) Check(stats Stats) Result {
	return Result{
		OG:              verdict(s.OG, stats.OG.InSG(), density.Density.InSG),
		FG:              verdict(s.FG, stats.FG.InSG(), density.Density.InSG),
		Bitterness:      verdict(s.Bitterness, stats.Bitterness, identity),
		Color:           verdict(s.Color, stats.Color.InSRM(), color.Color.InSRM),
		AlcoholByVolume: verdict(s.AlcoholByVolume, stats.AlcoholByVolume, identity),
	}
}

// CheckCarbonation compares volumes of CO₂ with the style's carbonation range.
// Limits are inclusive: a value equal to Min or Max is Within.
func (s Style) CheckCarbonation(volumes float64) Verdict {
	return verdict(s.Carbonation, volumes, identity)
}

func identity(v float64) float64 { return v }

func verdict[T any](r *Range[T], value float64, toFloat func(T) float64) Verdict {
	if r == nil {
		return Unknown
	}

	value = numeric.Round(value, comparePrecision)

	switch {
	case value < numeric.Round(toFloat(r.Min), comparePrecision):
		return Below
	case value > numeric.Round(toFloat(r.Max), comparePrecision):
		return Above
	default:
		return Within
	}
}
