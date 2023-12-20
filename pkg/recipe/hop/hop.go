package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
)

const (
	PelletHopForm Form = "pellet"
	WholeHopForm  Form = "whole"

	BoilApplication       ApplicationType = "boil"
	DryHoppingApplication ApplicationType = "dry_hopping"
)

type (
	Form            string
	ApplicationType string

	Application struct {
		Type     ApplicationType
		Duration int
	}

	Hop struct {
		Quantity    mass.Mass
		AlphaAcids  float64
		Form        Form
		Application Application
	}

	Hops []Hop
)

func (h Hops) Filter(applicationType ApplicationType) Hops {
	var output Hops

	for _, input := range h {
		if input.Application.Type == applicationType {
			output = append(output, input)
		}
	}

	return output
}

func (h Hops) ExpectedBitterness(wortGravity density.Density, wortVolume, batchSize volume.Volume, method Method) float64 {
	switch method {
	case DanielsMethod:
		return h.expectedDanielsBitterness(wortGravity, wortVolume, batchSize)
	case RagerMethod:
		return h.expectedRagerBitterness(wortGravity, wortVolume, batchSize)
	case TinsethMethod:
		return h.expectedTinsethBitterness(wortGravity, wortVolume)
	default:
		return 0
	}
}
