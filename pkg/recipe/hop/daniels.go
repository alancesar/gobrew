package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

// danielsUtilizationTable maps boil time (minutes) to hop utilization.
var danielsUtilizationTable = rangeTable{
	ranges: []rangeValue{
		{lower: 0, upper: 10, value: 0.05},
		{lower: 10, upper: 20, value: 0.12},
		{lower: 20, upper: 30, value: 0.15},
		{lower: 30, upper: 45, value: 0.19},
		{lower: 45, upper: 60, value: 0.22},
		{lower: 60, upper: 75, value: 0.24},
		{lower: 75, upper: 90, value: 0.27},
	},
	below: 0,
	above: 0.27,
}

// expectedDanielsBitterness implements Ray Daniels' formula:
//
//	IBU = (U × W_oz × AA × 7489) / (V_gal × (1 + GA))
func (h Hops) expectedDanielsBitterness(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	ga := calculateGravityAdjustment(calculateGravityBoiling(wortGravity, wortVolume, batchSize))
	gallons := batchSize.InUSGallons()

	var ibu float64
	for _, addition := range h.Filter(BoilApplication) {
		u := danielsUtilizationTable.get(addition.Application.Duration)
		ibu += (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7489) / (gallons * (1 + ga))
	}

	return numeric.Round(ibu, 0)
}
