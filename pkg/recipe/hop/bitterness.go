package hop

import (
	"errors"
	"fmt"
	"math"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

const (
	// Supported bitterness estimation methods.

	// TinsethMethod uses Glenn Tinseth's formula, the most widely used one.
	TinsethMethod Method = "tinseth"
	// RagerMethod uses Jackie Rager's formula, which tends to give higher
	// values than Tinseth for long boils.
	RagerMethod Method = "rager"
	// DanielsMethod uses Ray Daniels' table-based utilization, optionally
	// with the hop concentration factor (see
	// [BitternessRequest.HopConcentration]).
	DanielsMethod Method = "daniels"
	// GaretzMethod uses Mark Garetz's formula, with gravity, elevation
	// (see [BitternessRequest.ElevationInMeters]) and hopping rate factors.
	GaretzMethod Method = "garetz"

	// cutoffGravity is the boil gravity above which Rager, Daniels and Garetz
	// apply a gravity adjustment to the utilization.
	cutoffGravity = 1.050

	// hoppingRateMaxIterations and hoppingRateTolerance bound the fixed-point
	// iteration that solves the hopping rate (hop concentration) factor, which
	// depends on the IBU being computed.
	hoppingRateMaxIterations = 20
	hoppingRateTolerance     = 0.01
)

var (
	// ErrUnknownMethod is returned, wrapped, for a [Method] that is not one of
	// the supported methods.
	ErrUnknownMethod = errors.New("unknown bitterness method")

	// formulas maps each supported [Method] to its implementation. It is the
	// single source of truth for [ParseMethod] and [Hops.ExpectedBitterness]:
	// supporting a new method means adding a constant and an entry here.
	formulas = map[Method]func(Hops, BitternessRequest) []float64{
		TinsethMethod: Hops.expectedTinsethBitterness,
		RagerMethod:   Hops.expectedRagerBitterness,
		DanielsMethod: Hops.expectedDanielsBitterness,
		GaretzMethod:  Hops.expectedGaretzBitterness,
	}
)

type (
	// Method is a bitterness estimation formula.
	Method string

	// BitternessRequest holds the inputs of [Hops.ExpectedBitterness].
	BitternessRequest struct {
		// WortGravity is the boil gravity: the gravity in the kettle at the end
		// of the boil, before any water is added. For a full boil it equals the
		// original gravity; for a concentrated boil topped up it is higher.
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
		// HopConcentration applies the hop concentration factor to every boil
		// addition. Only [DanielsMethod] uses it; it is off by default.
		HopConcentration bool
	}

	// Bitterness is the result of [Hops.ExpectedBitterness], in IBU, unrounded.
	Bitterness struct {
		// Additions is aligned with the hops passed to
		// [Hops.ExpectedBitterness]: element i is the bitterness of hop i, and
		// 0 for additions that are not boiled (dry hops).
		Additions []float64
	}

	// rangeValue maps the half-open interval [lower, upper) to value.
	rangeValue struct {
		lower int
		upper int
		value float64
	}

	// rangeTable is a lookup table of contiguous, ascending ranges. Targets below
	// the first range return below; targets past the last range return above.
	rangeTable struct {
		ranges []rangeValue
		below  float64
		above  float64
	}
)

// Total returns the sum of Additions, in IBU. It is computed on each call, so
// it always agrees with Additions.
func (b Bitterness) Total() float64 {
	return sum(b.Additions)
}

// finalVolume returns the volume V used by the IBU formulas:
//
//	V = max(WortVolume, BatchSize)
//
// Water added after the boil dilutes the bitterness; wort lost after the boil
// does not concentrate it.
func (r BitternessRequest) finalVolume() volume.Volume {
	if r.WortVolume.InLiters() > r.BatchSize.InLiters() {
		return r.WortVolume
	}

	return r.BatchSize
}

func (r rangeValue) contains(target int) bool {
	return target >= r.lower && target < r.upper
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

// concentrationRatio returns the ratio of the final volume (see
// [BitternessRequest.finalVolume]) to the end-of-boil volume, which is never
// below 1. It is +Inf or NaN for a zero end-of-boil volume.
func (r BitternessRequest) concentrationRatio() float64 {
	return r.finalVolume().InUSGallons() / r.WortVolume.InUSGallons()
}

// ParseMethod returns the [Method] named s ("tinseth", "rager", "daniels" or
// "garetz", case-sensitive). Any other value returns an error wrapping
// [ErrUnknownMethod].
func ParseMethod(s string) (Method, error) {
	if m := Method(s); formulas[m] != nil {
		return m, nil
	}

	return "", fmt.Errorf("%w: %q", ErrUnknownMethod, s)
}

// calculateGravityAdjustment returns the gravity adjustment used by Rager,
// Daniels and Garetz for the boil gravity gb:
//
//	GA = max(0, (gb − 1.050) / 0.2)
//
// gb is the end-of-boil kettle gravity, used as is.
func calculateGravityAdjustment(gb float64) float64 {
	return max(0, (gb-cutoffGravity)/0.2)
}

// calculateBignessFactor returns Tinseth's bigness factor,
// 1.65 × 0.000125^(sg − 1), which lowers utilization as gravity rises.
func calculateBignessFactor(sg float64) float64 {
	return 1.65 * math.Pow(0.000125, sg-1)
}

// calculateBoilTimeFactor returns Tinseth's boil time factor,
// 1 − e^(−0.04 × minutes).
func calculateBoilTimeFactor(minutes float64) float64 {
	return 1 - math.Exp(-0.04*minutes)
}

// hoppingRateFactor solves the hopping rate factor (Garetz), also called the
// hop concentration factor (Daniels):
//
//	HF = concentration × IBU / 260 + 1
//
// IBU is the total of every boil addition, base / HF, where base is that total
// without HF. Since HF depends on the IBU, it is solved by fixed-point
// iteration starting from base. concentration is
// [BitternessRequest.concentrationRatio].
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
