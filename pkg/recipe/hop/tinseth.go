package hop

// expectedTinsethBitterness implements Glenn Tinseth's formula, in metric
// units, for each addition of h:
//
//	U   = bigness factor × boil time factor
//	IBU = (AA × W_g × 1000 / V_l) × U / 4.15
//
// The bigness factor uses the end-of-boil gravity and V_l is the final
// volume (see [BitternessRequest.finalVolume]). The result is aligned with h,
// 0 for non-boil additions. Tinseth's page asked for the average boil
// gravity, but his own calculators used the post-boil gravity (Homebrew
// Digest #2695, 1998); the end-of-boil gravity keeps the input shared with
// the other methods (see TODO.md item 4). No pellet adjustment is applied:
// there is no published factor from Tinseth for it.
func (h Hops) expectedTinsethBitterness(r BitternessRequest) []float64 {
	bignessFactor := calculateBignessFactor(r.WortGravity.InSG())
	liters := r.finalVolume().InLiters()

	return h.perBoilAddition(func(addition Hop) float64 {
		u := bignessFactor * calculateBoilTimeFactor(float64(addition.Application.Duration))

		return (addition.AlphaAcids * addition.Quantity.InGrams() * 1000 / liters) * u / 4.15
	})
}
