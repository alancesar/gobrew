package batch

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/alcohol"
)

const (
	// minStrengthOG and maxStrengthOG bound the valid specific gravity range
	// of [alcohol.CalculateStrength]: at 1.000 attenuation is 0/0, and at or
	// above 1.775 the ABV denominator reaches zero or turns negative.
	minStrengthOG = 1.0
	maxStrengthOG = 1.775
)

type (
	// ResultReport is the final result of a batch, derived by [NewReport]
	// from the original gravity (measured, else planned) and the recorded
	// final-gravity point. Values are not rounded.
	ResultReport struct {
		// OriginalGravity is the recipe's planned original gravity and the
		// measured original-gravity point, in SG.
		OriginalGravity Comparison[density.Density]
		// FinalGravity is the recipe's planned final gravity and the
		// recorded final-gravity point, corrected as a reading, in SG.
		FinalGravity Comparison[density.Density]
		// AlcoholByVolume is the planned and actual ABV, as decimal
		// fractions (0.05 means 5%); Actual is nil until the final-gravity
		// point is recorded.
		AlcoholByVolume Comparison[float64]
		// AlcoholByWeight is the planned and actual ABW, as decimal
		// fractions; Actual is nil until the final-gravity point is recorded.
		AlcoholByWeight Comparison[float64]
		// Attenuation is the planned and actual apparent attenuation, as
		// decimal fractions; Actual is nil until the final-gravity point is
		// recorded.
		Attenuation Comparison[float64]
	}
)

// newResultReport derives the final result of a batch from the recipe's
// planned statistics stats and the original and final gravity comparisons.
func newResultReport(stats recipe.Stats, og, fg Comparison[density.Density]) ResultReport {
	report := ResultReport{
		OriginalGravity: og,
		FinalGravity:    fg,
		AlcoholByVolume: Comparison[float64]{Planned: stats.Strength.AlcoholByVolume},
		AlcoholByWeight: Comparison[float64]{Planned: stats.Strength.AlcoholByWeight},
		Attenuation:     Comparison[float64]{Planned: stats.Strength.Attenuation},
	}

	if fg.Actual == nil {
		return report
	}

	original := og.Planned
	if og.Actual != nil {
		original = *og.Actual
	}

	if ogSG := original.InSG(); ogSG <= minStrengthOG || ogSG >= maxStrengthOG {
		return report
	}

	strength := alcohol.CalculateStrength(original, *fg.Actual)
	if !finite(strength.AlcoholByVolume) || !finite(strength.AlcoholByWeight) || !finite(strength.Attenuation) {
		return report
	}

	report.AlcoholByVolume.Actual = &strength.AlcoholByVolume
	report.AlcoholByWeight.Actual = &strength.AlcoholByWeight
	report.Attenuation.Actual = &strength.Attenuation

	return report
}
