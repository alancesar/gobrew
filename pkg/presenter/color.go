package presenter

import (
	"gobrew/pkg/measure/color"
)

var colorUnit = map[string]color.Unit{
	"srm": color.SRM,
	"ebc": color.EBC,
	"l":   color.Lovibond,
}

// Color is the JSON representation of a color in API requests.
type Color struct {
	Unit   string  `json:"unit"   validate:"required,oneof=srm ebc l"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

// ToDomain converts c to a [color.Color].
func (c Color) ToDomain() color.Color {
	return color.New(c.Amount, colorUnit[c.Unit])
}
