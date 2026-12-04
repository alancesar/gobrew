// Package alcohol estimates the alcohol content and attenuation of a beer
// from its original and final gravities.
package alcohol

import (
	"gobrew/pkg/measure/density"
)

// ethanolDensity is the density of ethanol in g/mL at 20 °C (0.78924 per the
// CRC Handbook of Chemistry and Physics), rounded to 0.789. Since
// ABW = ABV * ρ_ethanol / ρ_beer, and the beer density in g/mL is
// approximated by its final gravity, ABW = ABV * 0.789 / FG.
const ethanolDensity = 0.789

// Strength holds the estimated alcohol content of a beer. All fields are
// decimal fractions (0.05 means 5%).
type Strength struct {
	AlcoholByVolume float64
	AlcoholByWeight float64
	// Attenuation is the apparent attenuation: the fraction of the original
	// gravity points consumed by fermentation.
	Attenuation float64
}

// CalculateStrength estimates the alcohol content from the original (og) and
// final (fg) gravities, in any density unit.
//
// ABV uses the "alternate" formula, which is more accurate than the simple
// (OG−FG)×131.25 approximation for strong beers:
//
//	ABV = 76.08 × (OG − FG) / (1.775 − OG) × (FG / 0.794)
//
// Degenerate inputs are not guarded: an OG of 1.000 makes the attenuation
// NaN (0/0), and an OG of 1.775 or above makes the ABV infinite or invalid
// (the denominator reaches zero or turns negative).
func CalculateStrength(og, fg density.Density) Strength {
	ogSG, fgSG := og.InSG(), fg.InSG()

	abv := (((76.08 * (ogSG - fgSG)) / (1.775 - ogSG)) * (fgSG / 0.794)) / 100
	abw := abv * ethanolDensity / fgSG
	attenuation := (ogSG - fgSG) / (ogSG - 1)

	return Strength{
		AlcoholByVolume: abv,
		AlcoholByWeight: abw,
		Attenuation:     attenuation,
	}
}
