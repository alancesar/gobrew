package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"math"
)

const (
	TinsethMethod Method = "tinseth"
	RagerMethod   Method = "rager"
	DanielsMethod Method = "daniels"
	//GaretzMethod  Method = "Garetz"

	cutoffGravity = 1.050
)

type (
	Method string

	minMaxValue struct {
		min   int
		max   int
		Value float64
	}

	minMaxTable struct {
		items []minMaxValue
		min   float64
		max   float64
	}
)

func (t minMaxTable) get(target int) float64 {
	if len(t.items) == 0 {
		return 0
	}

	if target < t.items[0].min {
		return t.min
	}

	for _, factor := range t.items {
		if factor.between(target) {
			return factor.Value
		}
	}

	return t.max
}

func (t minMaxValue) between(target int) bool {
	return target >= t.min && target < t.max
}

func calculateGravityBoiling(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	return (wortGravity.InSG()-1)*batchSize.InUSGallons()/wortVolume.InUSGallons() + 1
}

func calculateGravityAdjustment(gb float64) float64 {
	return (gb - 1.05) / .2
}

func calculateBignessFactor(sg float64) float64 {
	return 1.65 * math.Pow(0.000125, sg-1)
}

func calculateBoilTimeFactor(t float64) float64 {
	return 1 - math.Pow(math.E, -(0.04*t))
}
