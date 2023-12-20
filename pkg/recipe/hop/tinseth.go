package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func (h Hops) expectedTinsethBitterness(wortGravity density.Density, batchSize volume.Volume) float64 {
	var ibu float64
	for _, hop := range h.Filter(BoilApplication) {
		a := hop.AlphaAcids
		w := hop.Quantity.InGrams()
		sg := wortGravity.InSG()
		t := float64(hop.Application.Duration)
		vf := batchSize.InLiters()

		bf := calculateBignessFactor(sg)
		btf := calculateBoilTimeFactor(t)
		uf := bf * btf

		ibu += (a * w * 1000 * (uf / 4.15)) / vf
	}

	return numeric.Round(ibu, 0)
}
