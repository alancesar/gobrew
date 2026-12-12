package presenter

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/recipe/alcohol"
)

type (
	// AlcoholResult is the strength a calculator estimates from the original
	// and final gravities, as unrounded decimal fractions.
	AlcoholResult struct {
		ABV         float64 `json:"abv"`
		ABW         float64 `json:"abw"`
		Attenuation float64 `json:"attenuation"`
	}

	// RefractometerResult holds the gravities, in SG, a refractometer
	// calculator reads. FG is left out when no final reading is given.
	RefractometerResult struct {
		OG float64  `json:"og_sg"`
		FG *float64 `json:"fg_sg,omitempty"`
	}

	// ForcedCarbonationResult is the CO₂ dissolved in beer at equilibrium.
	ForcedCarbonationResult struct {
		VolumesCO2 float64 `json:"volumes_co2"`
	}

	// PrimingResult is the sugar that primes a volume of beer: the CO₂
	// already dissolved, the sugar and its mass in grams.
	PrimingResult struct {
		ResidualCO2 float64 `json:"residual_co2"`
		Sugar       string  `json:"sugar"`
		SugarG      float64 `json:"sugar_g"`
	}

	// BitternessResult is the bitterness of a hop schedule. PerHop is aligned
	// with the request's hops (0 for a dry hop).
	BitternessResult struct {
		IBU    float64   `json:"ibu"`
		PerHop []float64 `json:"per_hop"`
		BUGU   float64   `json:"bu_gu"`
	}

	// ColorResult is the estimated color of a beer.
	ColorResult struct {
		Color Color `json:"color"`
	}

	// EfficiencyResult is the brewhouse efficiency a gravity reading implies,
	// as a decimal fraction.
	EfficiencyResult struct {
		Efficiency float64 `json:"efficiency"`
	}
)

// NewAlcoholResult returns the JSON representation of s.
func NewAlcoholResult(s alcohol.Strength) AlcoholResult {
	return AlcoholResult{
		ABV:         s.AlcoholByVolume,
		ABW:         s.AlcoholByWeight,
		Attenuation: s.Attenuation,
	}
}

// NewColorResult returns the JSON representation of c.
func NewColorResult(c color.Color) ColorResult {
	return ColorResult{Color: NewColor(c)}
}
