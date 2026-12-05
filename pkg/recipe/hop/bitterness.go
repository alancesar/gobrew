package hop

import (
	"errors"
	"fmt"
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
	// DanielsMethod uses Ray Daniels' table-based utilization ("Designing
	// Great Beers", chapter 9). With [BitternessRequest.HopConcentration]
	// it also applies the book's hop concentration factor.
	DanielsMethod Method = "daniels"
	// GaretzMethod uses Mark Garetz's formula, with gravity, elevation
	// (see [BitternessRequest.ElevationInMeters]) and hopping rate factors.
	GaretzMethod Method = "garetz"
)

// ErrUnknownMethod is returned, wrapped, for a [Method] that is not one of
// the supported methods.
var ErrUnknownMethod = errors.New("unknown bitterness method")

// ParseMethod returns the [Method] named s ("tinseth", "rager", "daniels" or
// "garetz", case-sensitive). Any other value returns an error wrapping
// [ErrUnknownMethod].
func ParseMethod(s string) (Method, error) {
	if m := Method(s); formulas[m] != nil {
		return m, nil
	}

	return "", fmt.Errorf("%w: %q", ErrUnknownMethod, s)
}

// formulas maps each supported [Method] to its implementation. It is the
// single source of truth for [ParseMethod] and [Hops.ExpectedBitterness]:
// supporting a new method means adding a constant and an entry here.
var formulas = map[Method]func(Hops, BitternessRequest) []float64{
	TinsethMethod: Hops.expectedTinsethBitterness,
	RagerMethod:   Hops.expectedRagerBitterness,
	DanielsMethod: Hops.expectedDanielsBitterness,
	GaretzMethod:  Hops.expectedGaretzBitterness,
}

// BitternessRequest holds the inputs of [Hops.ExpectedBitterness].
type BitternessRequest struct {
	// WortGravity is the gravity in the boil kettle at the end of the boil,
	// before any water is added. It is used as is as the boil gravity
	// (Daniels, "Designing Great Beers", chapter 9, C_gravity of equation
	// IBU #1); it is not a diluted original gravity. For a full boil it
	// equals the original gravity.
	WortGravity density.Density
	// WortVolume is the volume at the end of the boil.
	WortVolume volume.Volume
	// BatchSize is the volume in the fermenter, after any water is added.
	// The formulas use the larger of it and WortVolume as the final volume
	// (see [BitternessRequest.finalVolume]).
	BatchSize volume.Volume
	// Method is the estimation formula.
	Method Method
	// ElevationInMeters is the brewery elevation above sea level, in
	// meters; zero means sea level. Only [GaretzMethod] uses it.
	ElevationInMeters float64
	// HopConcentration applies Daniels' hop concentration factor (chapter
	// 9, table 9.5) to every boil addition. Only [DanielsMethod] uses it;
	// the default, false, leaves it out, as the book presents it as an
	// optional refinement.
	HopConcentration bool
}

// Bitterness is the result of [Hops.ExpectedBitterness], in IBU, unrounded.
type Bitterness struct {
	// Additions is aligned with the hops passed to
	// [Hops.ExpectedBitterness]: element i is the bitterness of hop i, and
	// 0 for additions that are not boiled (dry hops).
	Additions []float64
}

// Total returns the sum of Additions, in IBU. It is computed on each call, so
// it always agrees with Additions.
func (b Bitterness) Total() float64 {
	return sum(b.Additions)
}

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
func (r BitternessRequest) finalVolume() volume.Volume {
	if r.WortVolume.InLiters() > r.BatchSize.InLiters() {
		return r.WortVolume
	}

	return r.BatchSize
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

// hoppingRateMaxIterations and hoppingRateTolerance bound the fixed-point
// iteration that solves the hopping rate (hop concentration) factor, which
// depends on the IBU being computed.
const (
	hoppingRateMaxIterations = 20
	hoppingRateTolerance     = 0.01
)

// concentrationRatio returns the ratio of the final volume (see
// [BitternessRequest.finalVolume]) to the end-of-boil volume, which is never
// below 1. It is +Inf or NaN for a zero end-of-boil volume.
func (r BitternessRequest) concentrationRatio() float64 {
	return r.finalVolume().InUSGallons() / r.WortVolume.InUSGallons()
}

// hoppingRateFactor solves Garetz's hopping rate factor, which Daniels calls
// the hop concentration factor ("Designing Great Beers", chapter 9, table
// 9.5):
//
//	HF = (final vol. ÷ boil vol.) × IBU / 260 + 1
//
// where IBU is the book's "desired IBU", the total of every boil addition.
// base is that total without HF, so IBU = base / HF; since HF depends on the
// IBU, it is solved by fixed-point iteration, starting from base.
// concentration is the final to boil volume ratio (see
// [BitternessRequest.concentrationRatio]).
func hoppingRateFactor(base, concentration float64) float64 {
	hf := 1.0
	ibu := base

	for range hoppingRateMaxIterations {
		hf = (concentration * ibu / 260) + 1
		next := base / hf

		done := math.Abs(next-ibu) < hoppingRateTolerance
		ibu = next

		if done {
			break
		}
	}

	return hf
}

// applyHoppingRateFactor divides every addition by the hopping rate factor
// solved from their total (see [hoppingRateFactor]), in place, so the
// adjusted additions still add up to the adjusted total.
func applyHoppingRateFactor(additions []float64, concentration float64) {
	hf := hoppingRateFactor(sum(additions), concentration)
	for i := range additions {
		additions[i] /= hf
	}
}

// sum returns the sum of values.
func sum(values []float64) float64 {
	var total float64
	for _, v := range values {
		total += v
	}

	return total
}
