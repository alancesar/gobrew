package hop

// expectedTinsethBitterness implements Glenn Tinseth's formula, in metric
// units, for each addition of h:
//
//	U   = bigness factor × boil time factor
//	IBU = (AA × W_g × 1000 / V_l) × U / 4.15
//
// The bigness factor takes the end-of-boil gravity and V_l is
// [BitternessRequest.finalVolume]. The hop form is ignored. The result is
// aligned with h, 0 for non-boil additions.
func (h Hops) expectedTinsethBitterness(r BitternessRequest) []float64 {
	bignessFactor := calculateBignessFactor(r.WortGravity.InSG())
	liters := r.finalVolume().InLiters()

	return h.perBoilAddition(func(addition Hop) float64 {
		u := bignessFactor * calculateBoilTimeFactor(float64(addition.Application.Duration))

		return (addition.AlphaAcids * addition.Quantity.InGrams() * 1000 / liters) * u / 4.15
	})
}
