// Package hop models hop additions and estimates the bitterness, in IBU
// (International Bitterness Units), they contribute to a beer.
//
// Three estimation methods are supported — Tinseth, Rager and Daniels — see
// [Method]. The formulas are documented in the project README.
package hop

import (
	"iter"
	"slices"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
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

// ExpectedBitterness estimates the bitterness of the boil additions, in IBU,
// using method. The result is not rounded; round it when presenting it. It
// returns 0 for an unknown method.
//
// wortGravity is the gravity at the end of the boil, before any water is
// added; it is used as is as the boil gravity by the gravity adjustment (it
// is not a diluted original gravity). wortVolume is the volume at the end of
// the boil and batchSize the volume in the fermenter, after any water is
// added. The formulas use the larger of the two as the final volume, as
// Daniels prescribes (see [finalVolume]).
func (h Hops) ExpectedBitterness(
	wortGravity density.Density,
	wortVolume, batchSize volume.Volume,
	method Method,
) float64 {
	v := finalVolume(wortVolume, batchSize)

	switch method {
	case DanielsMethod:
		return h.expectedDanielsBitterness(wortGravity, v)
	case RagerMethod:
		return h.expectedRagerBitterness(wortGravity, v)
	case TinsethMethod:
		return h.expectedTinsethBitterness(wortGravity, v)
	default:
		return 0
	}
}
