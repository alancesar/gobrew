// Package hop models hop additions and estimates the bitterness, in IBU
// (International Bitterness Units), they contribute to a beer.
//
// Four estimation methods are supported — Tinseth, Rager, Daniels and
// Garetz — see [Method] and [Hops.ExpectedBitterness]. The formulas are
// documented in the project README.
package hop

import (
	"fmt"
	"iter"
	"slices"

	"gobrew/pkg/measure/mass"
)

// Form is the physical form of a hop.
type Form string

// Supported hop forms.
const (
	PelletHopForm Form = "pellet"
	WholeHopForm  Form = "whole"
)

// ApplicationType is the brewing stage in which a hop is added.
type ApplicationType string

// Supported application types. Only [BoilApplication] contributes bitterness.
const (
	BoilApplication       ApplicationType = "boil"
	DryHoppingApplication ApplicationType = "dry_hopping"
)

// Application describes when and for how long a hop is used.
type Application struct {
	Type ApplicationType
	// Duration is the boil time in minutes for [BoilApplication], or the
	// contact time in days for [DryHoppingApplication].
	Duration int
}

// Hop is a single hop addition.
type Hop struct {
	Quantity mass.Mass
	// AlphaAcids is the alpha acid content as a decimal fraction
	// (0.125 means 12.5%).
	AlphaAcids  float64
	Form        Form
	Application Application
}

// Hops is the list of hop additions of a recipe.
type Hops []Hop

// OfApplication returns an iterator over the additions whose application type
// is applicationType, in their original order. Unlike [Hops.Filter] it does not
// allocate.
func (h Hops) OfApplication(applicationType ApplicationType) iter.Seq[Hop] {
	return func(yield func(Hop) bool) {
		for _, input := range h {
			if input.Application.Type != applicationType {
				continue
			}

			if !yield(input) {
				return
			}
		}
	}
}

// Filter returns the additions whose application type is applicationType,
// preserving their order. It returns nil if none match.
func (h Hops) Filter(applicationType ApplicationType) Hops {
	return slices.Collect(h.OfApplication(applicationType))
}

// ExpectedBitterness estimates the bitterness, in IBU, of the boil additions
// using r.Method. The values are not rounded; round them when presenting
// them. It returns an error wrapping [ErrUnknownMethod] if r.Method is not
// one of the supported methods.
//
// [Bitterness.Additions] is aligned with h: element i is the bitterness of
// h[i], and 0 for additions that are not [BoilApplication] (dry hops add no
// bitterness). [Bitterness.Total] is their sum.
//
// A zero WortVolume or BatchSize gives ±Inf or NaN values: the formulas
// divide by the final volume, and Garetz (and Daniels with
// HopConcentration) also by WortVolume. Validate the inputs before calling.
func (h Hops) ExpectedBitterness(r BitternessRequest) (Bitterness, error) {
	var additions []float64

	switch r.Method {
	case DanielsMethod:
		additions = h.expectedDanielsBitterness(r)
	case RagerMethod:
		additions = h.expectedRagerBitterness(r)
	case TinsethMethod:
		additions = h.expectedTinsethBitterness(r)
	case GaretzMethod:
		additions = h.expectedGaretzBitterness(r)
	default:
		return Bitterness{}, fmt.Errorf("%w: %q", ErrUnknownMethod, r.Method)
	}

	return Bitterness{Additions: additions, Total: sum(additions)}, nil
}

// perBoilAddition returns a slice aligned with h whose element i is ibu(h[i])
// for boil additions and 0 for the others.
func (h Hops) perBoilAddition(ibu func(Hop) float64) []float64 {
	additions := make([]float64, len(h))

	for i, addition := range h {
		if addition.Application.Type == BoilApplication {
			additions[i] = ibu(addition)
		}
	}

	return additions
}
