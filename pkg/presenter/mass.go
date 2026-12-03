package presenter

import (
	"gobrew/pkg/measure/mass"
)

var (
	massUnit = map[string]mass.Unit{
		"mg": mass.Milligram,
		"g":  mass.Gram,
		"kg": mass.Kilogram,
		"lb": mass.Pound,
		"oz": mass.Ounce,
	}
)

type (
	Mass struct {
		Unit   string  `json:"unit" validate:"oneof=mg g kg lb oz,required"`
		Amount float64 `json:"amount" validate:"required"`
	}
)

func (m Mass) ToDomain() mass.Mass {
	unit := massUnit[m.Unit]
	return mass.New(m.Amount, unit)
}
