package presenter

import (
	"gobrew/pkg/measure/color"
)

type (
	// Color is a beer color expressed in SRM, EBC and an approximate RGB hex
	// shade for rendering swatches and glassware fills.
	Color struct {
		SRM float64 `json:"srm"`
		EBC float64 `json:"ebc"`
		Hex string  `json:"hex"`
	}

	// ColorRange is an inclusive beer color interval in JSON responses.
	ColorRange struct {
		Min Color `json:"min"`
		Max Color `json:"max"`
	}
)

// NewColor returns the JSON representation of c.
func NewColor(c color.Color) Color {
	return Color{
		SRM: c.InSRM(),
		EBC: c.InEBC(),
		Hex: c.Hex(),
	}
}
