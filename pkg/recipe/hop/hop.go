// Package hop models hop additions and estimates the bitterness, in IBU
// (International Bitterness Units), they contribute to a beer.
//
// Three estimation methods are supported — Tinseth, Rager and Daniels — see
// [Method]. The formulas are documented in the project README.
package hop

import (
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

// Filter returns the additions whose application type is applicationType,
// preserving their order. It returns nil if none match.
func (h Hops) Filter(applicationType ApplicationType) Hops {
	var output Hops

	for _, input := range h {
		if input.Application.Type == applicationType {
			output = append(output, input)
		}
	}

	return output
}

// ExpectedBitterness estimates the bitterness of the boil additions, in IBU
// rounded to the nearest integer, using method. It returns 0 for an unknown
// method.
//
// wortGravity and wortVolume describe the wort at the end of the boil.
// batchSize is the final batch volume, which is larger than wortVolume when
// water is added after the boil; pass wortVolume when no water is added.
func (h Hops) ExpectedBitterness(
	wortGravity density.Density,
	wortVolume, batchSize volume.Volume,
	method Method,
) float64 {
	switch method {
	case DanielsMethod:
		return h.expectedDanielsBitterness(wortGravity, wortVolume, batchSize)
	case RagerMethod:
		return h.expectedRagerBitterness(wortGravity, wortVolume, batchSize)
	case TinsethMethod:
		return h.expectedTinsethBitterness(wortGravity, batchSize)
	default:
		return 0
	}
}
