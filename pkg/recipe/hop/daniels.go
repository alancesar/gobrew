package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

// Ray Daniels' utilization tables ("Designing Great Beers", Brewers
// Publications, 1996, chapter 9, table 9.3 "Basic hop utilization values")
// map boil time (minutes) to hop utilization, with one column for whole hops
// and another for pellets. Both columns were checked against the book. The
// book's last row is "75 or more", hence the open-ended above value.
var (
	danielsWholeUtilizationTable = rangeTable{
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

	danielsPelletUtilizationTable = rangeTable{
		ranges: []rangeValue{
			{lower: 0, upper: 10, value: 0.06},
			{lower: 10, upper: 20, value: 0.15},
			{lower: 20, upper: 30, value: 0.19},
			{lower: 30, upper: 45, value: 0.24},
			{lower: 45, upper: 60, value: 0.27},
			{lower: 60, upper: 75, value: 0.30},
			{lower: 75, upper: 90, value: 0.34},
		},
		below: 0,
		above: 0.34,
	}
)

// danielsUtilizationTable returns the utilization table for form: the pellet
// table for [PelletHopForm] and the whole hop table otherwise.
func danielsUtilizationTable(form Form) rangeTable {
	if form == PelletHopForm {
		return danielsPelletUtilizationTable
	}

	return danielsWholeUtilizationTable
}

// expectedDanielsBitterness implements Ray Daniels' formula:
//
//	IBU = (U × W_oz × AA × 7489) / (V_gal × (1 + GA))
//
// U comes from the whole or pellet table according to the hop form.
// wortGravity is the gravity at the end of the boil and is used directly as
// the boil gravity for GA; batchSize is the final volume V_gal.
func (h Hops) expectedDanielsBitterness(wortGravity density.Density, batchSize volume.Volume) float64 {
	ga := calculateGravityAdjustment(wortGravity.InSG())
	gallons := batchSize.InUSGallons()

	var ibu float64
	for addition := range h.OfApplication(BoilApplication) {
		u := danielsUtilizationTable(addition.Form).get(addition.Application.Duration)
		ibu += (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7489) / (gallons * (1 + ga))
	}

	return ibu
}
