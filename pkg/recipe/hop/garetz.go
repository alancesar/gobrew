package hop

import (
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

// Garetz is not exposed through [Method] yet: its hopping and temperature
// factors depend on the desired IBU and on the brewery elevation, which are
// still hard-coded below.
//
// TODO: take desiredIBU and elevation as inputs and add a GaretzMethod.
const (
	garetzDesiredIBU      = 25
	garetzElevationInFeet = 2500.0
)

type garetzRequest struct {
	Hops          Hops
	WortGravity   density.Density
	WortCollected volume.Volume
	BatchSize     volume.Volume
}

// expectedGaretzBitterness implements Mark Garetz's formula:
//
//	U   = 7.2994 + 15.0746 × tanh((t − 21.86) / 24.71)
//	IBU = (U × AA% × W_oz × 0.749) / (V_gal × CA)
func expectedGaretzBitterness(request garetzRequest) float64 {
	caFactor := request.BatchSize.InUSGallons() * calculateCombinedAdjustment(request)

	var ibu float64
	for _, addition := range request.Hops.Filter(BoilApplication) {
		t := float64(addition.Application.Duration)
		u := 7.2994 + (15.0746 * math.Tanh((t-21.86)/24.71))

		ibu += (u * (addition.AlphaAcids * 100) * addition.Quantity.InOunces() * 0.749) / caFactor
	}

	return numeric.Round(ibu, 0)
}

// calculateCombinedAdjustment returns Garetz's combined adjustment
// CA = GF × HF × TF (gravity, hopping rate and temperature/elevation factors).
func calculateCombinedAdjustment(request garetzRequest) float64 {
	concentration := request.BatchSize.InUSGallons() / request.WortCollected.InUSGallons()
	boilGravity := (concentration * (request.WortGravity.InSG() - 1)) + 1

	gravityFactor := (boilGravity-cutoffGravity)/0.2 + 1
	hoppingFactor := ((concentration * garetzDesiredIBU) / 260) + 1
	temperatureFactor := ((garetzElevationInFeet / 550) * 0.02) + 1

	return gravityFactor * hoppingFactor * temperatureFactor
}
