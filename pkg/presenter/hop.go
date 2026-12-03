package presenter

import "gobrew/pkg/recipe/hop"

// Hop is the JSON representation of a hop addition in API requests.
type Hop struct {
	Quantity Mass `json:"quantity"`
	// AlphaAcids is a decimal fraction (0.125 means 12.5%).
	AlphaAcids  float64        `json:"alpha_acids" validate:"required,gt=0,lte=1"`
	Form        string         `json:"form"        validate:"required,oneof=pellet whole"`
	Application HopApplication `json:"application"`
}

// HopApplication is the JSON representation of when and for how long a hop
// is used.
type HopApplication struct {
	Type string `json:"type" validate:"required,oneof=boil dry_hopping"`
	// Duration is in minutes for "boil" and in days for "dry_hopping".
	Duration int `json:"duration" validate:"gte=0"`
}

// CalculateBitternessRequest is the body of POST /recipe/calculate/bitterness.
type CalculateBitternessRequest struct {
	Method string `json:"method" validate:"required,oneof=tinseth rager daniels"`
	// WortGravity is the gravity at the end of the boil.
	WortGravity Density `json:"wort_gravity"`
	// WortVolume is the volume at the end of the boil.
	WortVolume Volume `json:"wort_volume"`
	// BatchSize is the final batch volume, larger than WortVolume when water
	// is added after the boil. Optional: defaults to WortVolume.
	BatchSize *Volume `json:"batch_size,omitempty" validate:"omitempty"`
	Hops      []Hop   `json:"hops"                 validate:"required,min=1,dive"`
}

// CalculateBitternessResponse is the response of
// POST /recipe/calculate/bitterness.
type CalculateBitternessResponse struct {
	Method string `json:"method"`
	// IBU is the estimated bitterness, rounded to the nearest integer.
	IBU float64 `json:"ibu"`
}

// ToDomain converts h to a [hop.Hop].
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
