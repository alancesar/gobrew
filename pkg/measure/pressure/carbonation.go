package pressure

import (
	"math"

	"gobrew/pkg/measure/temperature"
)

const (
	atmosphericPressureAtSeaLevelInPSI = 14.695
	fudgeFactor                        = 0.003342

	// Standard barometric formula: P = P0 × (1 − 2.25577e-5 × h)^5.25588.
	barometricLapseCoefficient = 2.25577e-5
	barometricExponent         = 5.25588
)

// AtmosphericPressureAtElevation returns the standard atmospheric pressure, in
// PSI, at elevationMeters above sea level. It applies the standard barometric
// formula to this package's sea level reference (14.695 PSI), so at 0 m it
// matches that reference exactly. The formula's own 101325 Pa is 14.696 PSI;
// the 0.001 PSI difference is far below the precision of the carbonation
// formula.
func AtmosphericPressureAtElevation(elevationMeters float64) float64 {
	return atmosphericPressureAtSeaLevelInPSI *
		math.Pow(1-barometricLapseCoefficient*elevationMeters, barometricExponent)
}

// VolumesOfCarbonation returns the volumes of CO₂ dissolved in beer held at
// gauge pressure p and temperature t once it reaches equilibrium (forced
// carbonation). It assumes the vessel is at sea level; see
// [VolumesOfCarbonationAtElevation].
func VolumesOfCarbonation(p Pressure, t temperature.Temperature) float64 {
	return VolumesOfCarbonationAtElevation(p, t, 0)
}

// VolumesOfCarbonationAtElevation is like [VolumesOfCarbonation], but accounts
// for the lower atmospheric pressure at elevationMeters above sea level: at the
// same gauge pressure, the beer holds less CO₂.
func VolumesOfCarbonationAtElevation(p Pressure, t temperature.Temperature, elevationMeters float64) float64 {
	absolutePSI := p.InPSI() + AtmosphericPressureAtElevation(elevationMeters)
	solubility := 0.01821 + (0.090115 * math.Exp(-((t.InCelsius() * 1.8) / 43.11)))

	return (absolutePSI * solubility) - fudgeFactor
}
