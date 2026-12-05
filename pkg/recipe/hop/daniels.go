package hop

// Daniels' utilization tables map boil time, in minutes, to hop utilization,
// for whole hops and for pellets. 75 minutes or more use the last value.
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

// expectedDanielsBitterness implements Ray Daniels' formula for each
// addition of h:
//
//	IBU = (U × W_oz × AA × 7489) / (V_gal × (1 + GA) [× HCF])
//
// U comes from the whole or pellet table, by hop form, and V_gal is
// [BitternessRequest.finalVolume]. With r.HopConcentration every boil
// addition is also divided by HCF (see [hoppingRateFactor]). The result is
// aligned with h, 0 for non-boil additions.
func (h Hops) expectedDanielsBitterness(r BitternessRequest) []float64 {
	ga := calculateGravityAdjustment(r.WortGravity.InSG())
	gallons := r.finalVolume().InUSGallons()

	additions := h.perBoilAddition(func(addition Hop) float64 {
		u := danielsUtilizationTable(addition.Form).get(addition.Application.Duration)

		return (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7489) / (gallons * (1 + ga))
	})

	if r.HopConcentration {
		applyHoppingRateFactor(additions, r.concentrationRatio())
	}

	return additions
}
