package presenter

import (
	"gobrew/pkg/measure/density"
)

var (
	densityUnit = map[string]density.Unit{
		"sg": density.SG,
		"bx": density.Brix,
		// TODO "p": density.Plato
	}
)

type (
	Density struct {
		Unit   string  `json:"unit" validate:"oneof=sg bx p,required"`
		Amount float64 `json:"amount" validate:"required"`
	}
)

func (d Density) ToDomain() density.Density {
	unit := densityUnit[d.Unit]
	return density.New(d.Amount, unit)
}
