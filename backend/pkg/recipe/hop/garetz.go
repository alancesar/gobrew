package hop

import (
	"math"
)

const (
	// feetPerMeter converts an elevation in meters to feet.
	feetPerMeter = 1 / 0.3048
)

// expectedGaretzBitterness implements Mark Garetz's formula for each
// addition of h:
//
//	U   = max(0, 7.2994 + 15.0746 × tanh((t − 21.86) / 24.71))
//	IBU = (U × AA% × W_oz × 0.749) / (V_gal × GF × HF × TF)
//
// U is in percent, V_gal is [BitternessRequest.finalVolume], GF and TF come
// from [garetzFactors] and HF from [hoppingRateFactor], solved once from the
// total of every boil addition so the additions add up to it. The result is
// aligned with h, 0 for non-boil additions.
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
// minutes, clamped at 0 for boils under about 9 minutes.
func garetzUtilization(minutes int) float64 {
	t := float64(minutes)

	return max(0, 7.2994+(15.0746*math.Tanh((t-21.86)/24.71)))
}

// garetzFactors returns the gravity factor GF and the temperature
// (elevation) factor TF of Garetz's formula:
//
//	GF = 1 + GA
//	TF = elevation_ft / 550 × 0.02 + 1
func garetzFactors(r BitternessRequest) (gravityFactor, temperatureFactor float64) {
	gravityFactor = 1 + calculateGravityAdjustment(r.WortGravity.InSG())
	temperatureFactor = (r.ElevationInMeters*feetPerMeter/550)*0.02 + 1

	return gravityFactor, temperatureFactor
}
