package hop

import (
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

// Method is a bitterness estimation formula.
type Method string

// Supported bitterness estimation methods.
const (
	// TinsethMethod uses Glenn Tinseth's formula, the most widely used one.
	TinsethMethod Method = "tinseth"
	// RagerMethod uses Jackie Rager's formula, which tends to give higher
	// values than Tinseth for long boils.
	RagerMethod Method = "rager"
	// DanielsMethod uses Ray Daniels' table-based utilization.
	DanielsMethod Method = "daniels"
)

// cutoffGravity is the boil gravity above which Rager, Daniels and Garetz
// apply a gravity adjustment to the utilization.
const cutoffGravity = 1.050

// rangeValue maps the half-open interval [lower, upper) to value.
type rangeValue struct {
	lower int
	upper int
	value float64
}

func (r rangeValue) contains(target int) bool {
	return target >= r.lower && target < r.upper
}

// rangeTable is a lookup table of contiguous, ascending ranges. Targets below
// the first range return below; targets past the last range return above.
type rangeTable struct {
	ranges []rangeValue
	below  float64
	above  float64
}

func (t rangeTable) get(target int) float64 {
	if len(t.ranges) == 0 {
		return 0
	}

	if target < t.ranges[0].lower {
		return t.below
	}

	for _, r := range t.ranges {
		if r.contains(target) {
			return r.value
		}
	}

	return t.above
}

// calculateGravityBoiling returns the gravity the boil would have if all the
// batch volume were boiled (used when water is added after the boil).
func calculateGravityBoiling(wortGravity density.Density, wortVolume, batchSize volume.Volume) float64 {
	return (wortGravity.InSG()-1)*batchSize.InUSGallons()/wortVolume.InUSGallons() + 1
}

// calculateGravityAdjustment returns the Rager/Daniels gravity adjustment for
// boil gravity gb. Worts at or below cutoffGravity need no adjustment, so it
// is never negative.
func calculateGravityAdjustment(gb float64) float64 {
	return max(0, (gb-cutoffGravity)/0.2)
}

// calculateBignessFactor returns Tinseth's bigness factor, which accounts for
// lower utilization in higher-gravity worts.
func calculateBignessFactor(sg float64) float64 {
	return 1.65 * math.Pow(0.000125, sg-1)
}

// calculateBoilTimeFactor returns Tinseth's boil time factor for a boil of
// minutes.
func calculateBoilTimeFactor(minutes float64) float64 {
	return 1 - math.Exp(-0.04*minutes)
}
