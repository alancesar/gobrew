// Package fermentation projects the gravity of a fermenting beer from the
// readings taken so far down to its expected final gravity.
package fermentation

import (
	"errors"
	"math"
	"time"

	"gobrew/pkg/measure/density"
)

// day is the time unit of the decay rate.
const (
	day = 24 * time.Hour
)

var (
	// ErrNotEnoughReadings is returned when fewer than two readings above the
	// final gravity, taken at different times, are available.
	ErrNotEnoughReadings = errors.New("fermentation: at least two readings above the final gravity are needed")

	// ErrNotFermenting is returned when the readings do not fall over time.
	ErrNotFermenting = errors.New("fermentation: the gravity is not falling")
)

type (
	// Reading is a gravity reading taken some time after the yeast was pitched.
	// Refractometer readings must be corrected for alcohol first
	// ([density.RefractometerCorrection]).
	Reading struct {
		Elapsed time.Duration
		Gravity density.Density
	}

	// Curve is a first-order model of the gravity during fermentation: the
	// gravity above the final gravity decays exponentially,
	//
	//	G(t) = FG + (G₀ − FG) × e^(−k·t)
	//
	// with t in days since pitching.
	Curve struct {
		finalGravity float64 // SG
		excess       float64 // G₀ − FG, in SG
		rate         float64 // k, per day
	}
)

// FinalGravity returns the asymptote of the curve.
func (c Curve) FinalGravity() density.Density {
	return density.NewInSG(c.finalGravity)
}

// GravityAt returns the projected gravity at elapsed time since pitching.
func (c Curve) GravityAt(elapsed time.Duration) density.Density {
	return density.NewInSG(c.finalGravity + c.excess*math.Exp(-c.rate*days(elapsed)))
}

// TimeTo returns the time since pitching at which the curve reaches g:
//
//	t = ln((G₀ − FG) / (g − FG)) / k
//
// A g above G₀ gives zero. The curve never reaches the final gravity, so it
// returns false when g is at or below it; ask for a gravity just above it
// (FG + 0.001, one point) to know when fermentation should be done.
func (c Curve) TimeTo(g density.Density) (time.Duration, bool) {
	excess := g.InSG() - c.finalGravity
	if excess <= 0 {
		return 0, false
	}

	t := math.Log(c.excess/excess) / c.rate
	if t < 0 {
		return 0, true
	}

	return time.Duration(t * float64(day)), true
}

// Fit fits a [Curve] to the readings, with fg as the asymptote (the expected
// final gravity). G₀ and k come from a least-squares line through
// ln(G − FG) against t, each point weighted by (G − FG)² so that readings
// close to the final gravity, whose logarithm a single gravity point swings
// widely, count less.
//
// Readings at or below fg carry no information on the rate and are left
// out. It returns [ErrNotEnoughReadings] when fewer than two readings at
// different times remain, and [ErrNotFermenting] when the fitted rate is not
// positive.
func Fit(readings []Reading, fg density.Density) (Curve, error) {
	fgSG := fg.InSG()

	var w, st, sy, stt, sty float64

	for _, r := range readings {
		excess := r.Gravity.InSG() - fgSG
		if excess <= 0 {
			continue
		}

		t := days(r.Elapsed)
		y := math.Log(excess)
		weight := excess * excess

		w += weight
		st += weight * t
		sy += weight * y
		stt += weight * t * t
		sty += weight * t * y
	}

	denominator := w*stt - st*st
	if w == 0 || denominator <= 1e-12*w*stt {
		return Curve{}, ErrNotEnoughReadings
	}

	slope := (w*sty - st*sy) / denominator
	if slope >= 0 {
		return Curve{}, ErrNotFermenting
	}

	return Curve{
		finalGravity: fgSG,
		excess:       math.Exp((sy - slope*st) / w),
		rate:         -slope,
	}, nil
}

func days(d time.Duration) float64 {
	return d.Hours() / 24
}
