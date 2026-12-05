package hop

import "gobrew/pkg/measure/density"

// BUGU returns the bitterness-to-gravity ratio (BU:GU): IBU divided by the
// gravity units of the original gravity, (OG − 1) × 1000. It is a common
// measure of how malty (low) or hoppy (high) a beer is; 0.5 is balanced.
//
// An OG of 1.000 has no gravity units, so the result is ±Inf (or NaN when ibu
// is also 0). The result is not rounded.
func BUGU(ibu float64, og density.Density) float64 {
	return ibu / ((og.InSG() - 1) * 1000)
}
