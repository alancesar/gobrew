package hop

import (
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

// Garetz is not exposed through [Method] yet: it needs the brewery elevation,
// which [Hops.ExpectedBitterness] does not take.
const (
	// feetPerMeter converts an elevation in meters to feet.
	feetPerMeter = 1 / 0.3048

	// garetzMaxIterations and garetzTolerance bound the fixed-point
	// iteration that solves the hopping rate factor, which depends on the
	// IBU being computed.
	garetzMaxIterations = 20
	garetzTolerance     = 0.01
)

// garetzRequest holds the inputs of Garetz's formula.
type garetzRequest struct {
	Hops Hops
	// WortGravity is the gravity at the end of the boil, before any water
	// is added. It is used as the boil gravity.
	WortGravity density.Density
	// WortVolume is the volume at the end of the boil.
	WortVolume volume.Volume
	// BatchSize is the volume in the fermenter, after any water is added.
	// The formula uses the larger of it and WortVolume (see [finalVolume]).
	BatchSize volume.Volume
	// ElevationInMeters is the brewery elevation above sea level. Zero
	// means sea level.
	ElevationInMeters float64
}

// expectedGaretzBitterness implements Mark Garetz's formula:
//
//	U   = max(0, 7.2994 + 15.0746 × tanh((t − 21.86) / 24.71))
//	IBU = (U × AA% × W_oz × 0.749) / (V_gal × CA)
//
// where CA = GF × HF × TF (see [garetzFactors]). HF depends on the IBU being
// computed, so the IBU is solved by fixed-point iteration, starting from the
// value without HF.
func expectedGaretzBitterness(request garetzRequest) float64 {
	gallons := finalVolume(request.WortVolume, request.BatchSize).InUSGallons()

	var unadjusted float64
	for addition := range request.Hops.OfApplication(BoilApplication) {
		unadjusted += garetzUtilization(addition.Application.Duration) *
			(addition.AlphaAcids * 100) * addition.Quantity.InOunces() * 0.749 / gallons
	}

	gravityFactor, temperatureFactor, concentration := garetzFactors(request)

	ibu := unadjusted / (gravityFactor * temperatureFactor)
	for range garetzMaxIterations {
		hoppingFactor := (concentration * ibu / 260) + 1
		next := unadjusted / (gravityFactor * hoppingFactor * temperatureFactor)

		done := math.Abs(next-ibu) < garetzTolerance
		ibu = next

		if done {
			break
		}
	}

	return ibu
}

// garetzUtilization returns Garetz's utilization, in percent, for a boil of
// minutes. The tanh fit goes negative under about 9 minutes, where Garetz's
// table gives 0%, so it is clamped at 0.
func garetzUtilization(minutes int) float64 {
	t := float64(minutes)

	return max(0, 7.2994+(15.0746*math.Tanh((t-21.86)/24.71)))
}

// garetzFactors returns the gravity factor GF, the temperature (elevation)
// factor TF and the concentration factor CF of Garetz's formula:
//
//	CF = V_final / V_boil, where V_final is the larger of the end-of-boil
//	     and fermenter volumes (see [finalVolume]), so CF is never below 1
//	GF = 1 + GA(boil gravity), which is 1 at or below 1.050
//	TF = (elevation_ft / 550 × 0.02) + 1
//
// CF feeds the hopping rate factor HF = (CF × IBU / 260) + 1.
func garetzFactors(request garetzRequest) (gravityFactor, temperatureFactor, concentration float64) {
	concentration = finalVolume(request.WortVolume, request.BatchSize).InUSGallons() /
		request.WortVolume.InUSGallons()
	gravityFactor = 1 + calculateGravityAdjustment(request.WortGravity.InSG())
	temperatureFactor = (request.ElevationInMeters*feetPerMeter/550)*0.02 + 1

	return gravityFactor, temperatureFactor, concentration
}
