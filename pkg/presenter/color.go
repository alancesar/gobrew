package presenter

import (
	"gobrew/pkg/measure/color"
)

var (
	colorUnit = map[string]color.Unit{
		"srm": color.SRM,
		"ebc": color.EBC,
		"l":   color.Lovibond,
	}
)

type (
	Color struct {
		Unit   string  `json:"unit" validate:"oneof=mg g kg lb oz,required"`
		Amount float64 `json:"amount" validate:"required"`
	}
)

func (m Color) ToDomain() color.Color {
	unit := colorUnit[m.Unit]
	return color.New(m.Amount, unit)
}
