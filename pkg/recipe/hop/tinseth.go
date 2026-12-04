package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

// expectedTinsethBitterness implements Glenn Tinseth's formula, in metric
// units:
//
//	U   = bigness factor × boil time factor
//	IBU = (AA × W_g × 1000 / V_l) × U / 4.15
//
// wortGravity is the gravity at the end of the boil. No pellet adjustment is
// applied: there is no published factor from Tinseth for it.
func (h Hops) expectedTinsethBitterness(wortGravity density.Density, batchSize volume.Volume) float64 {
	bignessFactor := calculateBignessFactor(wortGravity.InSG())
	liters := batchSize.InLiters()

	var ibu float64
	for addition := range h.OfApplication(BoilApplication) {
		u := bignessFactor * calculateBoilTimeFactor(float64(addition.Application.Duration))
		ibu += (addition.AlphaAcids * addition.Quantity.InGrams() * 1000 / liters) * u / 4.15
	}

	return ibu
}
