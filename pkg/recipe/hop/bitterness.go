package hop

import (
	"math"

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

// calculateGravityAdjustment returns the Rager/Daniels/Garetz gravity
// adjustment for boil gravity gb. Worts at or below cutoffGravity need no
// adjustment, so it is never negative.
//
// gb is the gravity of the wort in the boil kettle. Daniels ("Designing Great
// Beers", chapter 9, the C_gravity correction of equation IBU #1) defines it
// as the specific gravity of the wort in the kettle and states that the
// correction is never below 1. For a full boil it is the original gravity;
// for a concentrated boil topped up in the fermenter it is the higher kettle
// gravity. The callers pass the gravity at the end of the boil, before any
// water is added, which already is that kettle gravity, so it must not be
// scaled by the final/boil volume ratio.
func calculateGravityAdjustment(gb float64) float64 {
	return max(0, (gb-cutoffGravity)/0.2)
}

// finalVolume returns the volume V used by the IBU formulas. Daniels
// ("Designing Great Beers", chapter 9, equation IBU #1) defines it as the
// larger of the final kettle volume and the volume in the fermenter: water
// added after the boil dilutes the iso-alpha acids, but wort lost after the
// boil (trub, hops, kettle dead space) does not concentrate them.
func finalVolume(wortVolume, batchSize volume.Volume) volume.Volume {
	if wortVolume.InLiters() > batchSize.InLiters() {
		return wortVolume
	}

	return batchSize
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
