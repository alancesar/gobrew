package hop

import (
	"math"
)

// feetPerMeter converts an elevation in meters to feet.
const feetPerMeter = 1 / 0.3048

// expectedGaretzBitterness implements Mark Garetz's formula for each
// addition of h:
//
//	U   = max(0, 7.2994 + 15.0746 × tanh((t − 21.86) / 24.71))
//	IBU = (U × AA% × W_oz × 0.749) / (V_gal × GF × HF × TF)
//
// V_gal is the final volume (see [BitternessRequest.finalVolume]) and GF, HF
// and TF are the factors of [garetzFactors]. HF is computed once from the total IBU of
// every boil addition, the "desired IBU" of Daniels' table 9.5, and solved by
// fixed-point iteration (see [hoppingRateFactor]); each addition is divided
// by the same factors, so the additions add up to the total. The result is
// aligned with h, 0 for non-boil additions.
//
// The tanh curve is a later fit to the stair-step utilization table in
// Garetz's own book, not the table itself. The two differ slightly: at 60
// minutes the fit gives 21.1% where the table gives 20% (52.5 to 60
// minutes). It was kept on purpose: the curve has no jumps between one
// minute and the next.
func (h Hops) expectedGaretzBitterness(r BitternessRequest) []float64 {
	gallons := r.finalVolume().InUSGallons()
	gravityFactor, temperatureFactor := garetzFactors(r)

	additions := h.perBoilAddition(func(addition Hop) float64 {
		unadjusted := garetzUtilization(addition.Application.Duration) *
			(addition.AlphaAcids * 100) * addition.Quantity.InOunces() * 0.749 / gallons

		return unadjusted / (gravityFactor * temperatureFactor)
	})

	applyHoppingRateFactor(additions, r.concentrationRatio())

	return additions
}

// garetzUtilization returns Garetz's utilization, in percent, for a boil of
// minutes. The tanh fit goes negative under about 9 minutes, where Garetz's
// table gives 0%, so it is clamped at 0.
func garetzUtilization(minutes int) float64 {
	t := float64(minutes)

	return max(0, 7.2994+(15.0746*math.Tanh((t-21.86)/24.71)))
}

// garetzFactors returns the gravity factor GF and the temperature
// (elevation) factor TF of Garetz's formula:
//
//	GF = 1 + GA(boil gravity), which is 1 at or below 1.050
//	TF = (elevation_ft / 550 × 0.02) + 1
//
// The hopping rate factor HF = (CF × IBU / 260) + 1 uses the concentration
// ratio CF = V_final / V_boil (see [BitternessRequest.concentrationRatio]),
// which is never below 1.
func garetzFactors(r BitternessRequest) (gravityFactor, temperatureFactor float64) {
	gravityFactor = 1 + calculateGravityAdjustment(r.WortGravity.InSG())
	temperatureFactor = (r.ElevationInMeters*feetPerMeter/550)*0.02 + 1

	return gravityFactor, temperatureFactor
}
