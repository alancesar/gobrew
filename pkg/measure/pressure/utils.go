package pressure

import (
	"gobrew/pkg/measure/temperature"
	"math"
)

const (
	atmosphericPressureAtSeaLevelInPSI = 14.695
	fudgeFactor                        = 0.003342
)

func VolumesOfCarbonation(pressure Pressure, temperature temperature.Temperature) float64 {
	x := pressure.InPSI() + atmosphericPressureAtSeaLevelInPSI
	y := 0.01821 + (0.090115 * math.Exp(-((temperature.InCelsius() * 1.8) / 43.11)))
	return (x * y) - fudgeFactor
}
