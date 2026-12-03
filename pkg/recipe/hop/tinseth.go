package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

// expectedTinsethBitterness implements Glenn Tinseth's formula, in metric
// units:
//
//	U   = bigness factor × boil time factor
//	IBU = (AA × W_g × 1000 / V_l) × U / 4.15
func (h Hops) expectedTinsethBitterness(wortGravity density.Density, batchSize volume.Volume) float64 {
	bignessFactor := calculateBignessFactor(wortGravity.InSG())
	liters := batchSize.InLiters()

	var ibu float64
	for _, addition := range h.Filter(BoilApplication) {
		u := bignessFactor * calculateBoilTimeFactor(float64(addition.Application.Duration))
		ibu += (addition.AlphaAcids * addition.Quantity.InGrams() * 1000 / liters) * u / 4.15
	}

	return numeric.Round(ibu, 0)
}
