package presenter

import "gobrew/pkg/recipe/hop"

type (
	Hop struct {
		Quantity    Mass           `json:"quantity"`
		AlphaAcids  float64        `json:"alpha_acids"`
		Form        string         `json:"form" validate:"oneof=pellet whole,required"`
		Application HopApplication `json:"application"`
	}

	HopApplication struct {
		Type     string `json:"type" validate:"oneof=boil dry_hopping,required"`
		Duration int    `json:"duration"`
	}

	CalculateBitternessRequest struct {
		Method      string  `json:"method" validate:"oneof=tinseth rager daniels"`
		WortGravity Density `json:"wort_gravity" validate:"required"`
		WortVolume  Volume  `json:"wort_volume" validate:"required"`
		BatchSize   *Volume `json:"batch_size,omitempty"`
		Hops        []Hop   `json:"hops" validate:"required"`
	}
)

func (h Hop) ToDomain() hop.Hop {
	return hop.Hop{
		Quantity:   h.Quantity.ToDomain(),
		AlphaAcids: h.AlphaAcids,
		Form:       hop.Form(h.Form),
		Application: hop.Application{
			Type:     hop.ApplicationType(h.Application.Type),
			Duration: h.Application.Duration,
		},
	}
}
