package hop

import (
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

// expectedRagerBitterness implements Jackie Rager's formula:
//
//	U   = (18.11 + 13.86 × tanh((t − 31.32) / 18.27)) / 100
//	IBU = (U × W_oz × AA × 7462) / (V_gal × (1 + GA))
//
// wortGravity is the gravity at the end of the boil and is used directly as
// the boil gravity for GA; batchSize is the final volume V_gal.
func (h Hops) expectedRagerBitterness(wortGravity density.Density, batchSize volume.Volume) float64 {
	ga := calculateGravityAdjustment(wortGravity.InSG())
	gallons := batchSize.InUSGallons()

	var ibu float64
	for addition := range h.OfApplication(BoilApplication) {
		t := float64(addition.Application.Duration)
		u := (18.11 + (13.86 * math.Tanh((t-31.32)/18.27))) / 100

		ibu += (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7462) / (gallons * (1 + ga))
	}

	return ibu
}
