package hop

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

// expectedDanielsBitterness implements Ray Daniels' formula ("Designing
// Great Beers", chapter 9, equation IBU #1) for each addition of h:
//
//	IBU = (U × W_oz × AA × 7489) / (V_gal × C_gravity [× HCF])
//
// U comes from table 9.3, whole or pellet column according to the hop form;
// C_gravity = 1 + GA of the end-of-boil gravity; V_gal is the final volume
// (see [finalVolume]). The result is aligned with h, 0 for non-boil
// additions.
//
// With r.HopConcentration, the denominator of every boil addition is also
// multiplied by the book's hop concentration factor (table 9.5):
//
//	HCF = (final vol. ÷ boil vol.) × IBU / 260 + 1
//
// where IBU is the book's "desired IBU", the total of every boil addition,
// solved by fixed-point iteration (see [hoppingRateFactor]).
func (h Hops) expectedDanielsBitterness(r BitternessRequest) []float64 {
	ga := calculateGravityAdjustment(r.WortGravity.InSG())
	gallons := finalVolume(r.WortVolume, r.BatchSize).InUSGallons()

	additions := h.perBoilAddition(func(addition Hop) float64 {
		u := danielsUtilizationTable(addition.Form).get(addition.Application.Duration)

		return (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7489) / (gallons * (1 + ga))
	})

	if r.HopConcentration {
		applyHoppingRateFactor(additions, concentrationRatio(r))
	}

	return additions
}
