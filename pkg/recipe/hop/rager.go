package hop

import (
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

// expectedRagerBitterness implements Jackie Rager's formula:
//
//	U   = (18.11 + 13.86 × tanh((t − 31.32) / 18.27)) / 100
//	IBU = (U × W_oz × AA × 7462) / (V_gal × (1 + GA))
func (h Hops) expectedRagerBitterness(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	ga := calculateGravityAdjustment(calculateGravityBoiling(wortGravity, wortVolume, batchSize))
	gallons := batchSize.InUSGallons()

	var ibu float64
	for _, addition := range h.Filter(BoilApplication) {
		t := float64(addition.Application.Duration)
		u := (18.11 + (13.86 * math.Tanh((t-31.32)/18.27))) / 100

		ibu += (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7462) / (gallons * (1 + ga))
	}

	return numeric.Round(ibu, 0)
}
