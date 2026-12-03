package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
	"math"
)

func (h Hops) expectedRagerBitterness(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	gb := calculateGravityBoiling(wortGravity, wortVolume, batchSize)
	ga := calculateGravityAdjustment(gb)

	var ibu float64
	for _, hop := range h.Filter(BoilApplication) {
		w := hop.Quantity.InOunces()
		a := hop.AlphaAcids
		bv := batchSize.InUSGallons()
		t := float64(hop.Application.Duration)
		u := (18.11 + (13.86 * math.Tanh((t-31.32)/18.27))) / 100

		ibu += (u * w * a * 7462) / (bv * (1 + ga))
	}

	return numeric.Round(ibu, 0)
}
