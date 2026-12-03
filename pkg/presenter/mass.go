package presenter

import (
	"gobrew/pkg/measure/mass"
)

var massUnit = map[string]mass.Unit{
	"mg": mass.Milligram,
	"g":  mass.Gram,
	"kg": mass.Kilogram,
	"lb": mass.Pound,
	"oz": mass.Ounce,
}

// Mass is the JSON representation of a mass in API requests.
type Mass struct {
	Unit   string  `json:"unit"   validate:"required,oneof=mg g kg lb oz"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

// ToDomain converts m to a [mass.Mass].
func (m Mass) ToDomain() mass.Mass {
	return mass.New(m.Amount, massUnit[m.Unit])
}
