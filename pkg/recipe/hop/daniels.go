package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

var (
	danielsUtilizationFactorTable = newMinMaxTable([]minMaxValue{
		{
			min:   0,
			max:   10,
			Value: 0.05,
		},
		{
			min:   10,
			max:   20,
			Value: 0.12,
		},
		{
			min:   20,
			max:   30,
			Value: 0.15,
		},
		{
			min:   30,
			max:   45,
			Value: 0.19,
		},
		{
			min:   45,
			max:   60,
			Value: 0.22,
		},
		{
			min:   60,
			max:   75,
			Value: 0.24,
		},
		{
			min:   75,
			max:   90,
			Value: 0.27,
		},
	}, 0, .27)
)

func newMinMaxTable(items []minMaxValue, min, max float64) *minMaxTable {
	return &minMaxTable{
		items: items,
		min:   min,
		max:   max,
	}
}

func (h Hops) expectedDanielsBitterness(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	gb := calculateGravityBoiling(wortGravity, wortVolume, batchSize)
	ga := calculateGravityAdjustment(gb)

	var ibu float64
	for _, input := range h.Filter(BoilApplication) {
		t := input.Application.Duration
		u := danielsUtilizationFactorTable.get(t)
		w := input.Quantity.InOunces()
		a := input.AlphaAcids
		bv := batchSize.InUSGallons()

		ibu += (u * w * a * 7489) / (bv * (1 + ga))
	}

	return numeric.Round(ibu, 0)
}
