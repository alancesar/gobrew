package hop

import (
	"math"
)

// expectedRagerBitterness implements Jackie Rager's formula for each
// addition of h:
//
//	U   = (18.11 + 13.86 × tanh((t − 31.32) / 18.27)) / 100
//	IBU = (U × W_oz × AA × 7462) / (V_gal × (1 + GA))
//
// U is a continuous fit of Rager's utilization table, and 7462 its constant.
// V_gal is [BitternessRequest.finalVolume]. The result is aligned with h, 0
// for non-boil additions.
func (h Hops) expectedRagerBitterness(r BitternessRequest) []float64 {
	ga := calculateGravityAdjustment(r.WortGravity.InSG())
	gallons := r.finalVolume().InUSGallons()

	return h.perBoilAddition(func(addition Hop) float64 {
		t := float64(addition.Application.Duration)
		u := (18.11 + (13.86 * math.Tanh((t-31.32)/18.27))) / 100

		return (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7462) / (gallons * (1 + ga))
	})
}
