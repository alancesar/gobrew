package presenter

import (
	"fmt"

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
)

// NewColor returns the JSON representation of c.
func NewColor(c color.Color) Color {
	r, g, b := c.RGB8()

	return Color{
		SRM: c.InSRM(),
		EBC: c.InEBC(),
		Hex: fmt.Sprintf("#%02X%02X%02X", r, g, b),
	}
}
