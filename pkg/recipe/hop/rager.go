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
// GA is the gravity adjustment of the end-of-boil gravity and V_gal the final
// volume (see [BitternessRequest.finalVolume]). The result is aligned with h,
// 0 for non-boil additions. Rager's article uses the same boil gravity rule
// as Daniels: a 1.048 OG boiled as half the batch gives a boil gravity of
// 1.096, with the batch volume in the denominator.
//
// The tanh curve is a later fit to the stair-step utilization table Rager
// published (Zymurgy, special issue 1990), not the table itself. The two
// differ slightly: at 60 minutes the fit gives 30.8% where the table gives
// 30.0%. The constant 7462 comes with that fit; Hall ("What's Your IBU",
// Zymurgy, special issue 1997) uses the table with 7489, the constant of
// Daniels' equation IBU #1. The fit and its constant were kept on purpose:
// the curve has no jumps between one minute and the next.
func (h Hops) expectedRagerBitterness(r BitternessRequest) []float64 {
	ga := calculateGravityAdjustment(r.WortGravity.InSG())
	gallons := r.finalVolume().InUSGallons()

	return h.perBoilAddition(func(addition Hop) float64 {
		t := float64(addition.Application.Duration)
		u := (18.11 + (13.86 * math.Tanh((t-31.32)/18.27))) / 100

		return (u * addition.Quantity.InOunces() * addition.AlphaAcids * 7462) / (gallons * (1 + ga))
	})
}
