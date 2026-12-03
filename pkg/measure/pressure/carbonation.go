package pressure

import (
	"math"

	"gobrew/pkg/measure/temperature"
)

const (
	atmosphericPressureAtSeaLevelInPSI = 14.695
	fudgeFactor                        = 0.003342
)

// VolumesOfCarbonation returns the volumes of CO₂ dissolved in beer held at
// gauge pressure p and temperature t once it reaches equilibrium (forced
// carbonation). It assumes the vessel is at sea level.
func VolumesOfCarbonation(p Pressure, t temperature.Temperature) float64 {
	absolutePSI := p.InPSI() + atmosphericPressureAtSeaLevelInPSI
	solubility := 0.01821 + (0.090115 * math.Exp(-((t.InCelsius() * 1.8) / 43.11)))

	return (absolutePSI * solubility) - fudgeFactor
}
