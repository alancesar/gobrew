package presenter

import (
	"gobrew/pkg/measure/density"
)

// TODO: accept "p" (Plato) once density supports it.
var densityUnit = map[string]density.Unit{
	"sg": density.SG,
	"bx": density.Brix,
}

// Density is the JSON representation of a gravity reading in API requests.
type Density struct {
	Unit   string  `json:"unit"   validate:"required,oneof=sg bx"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

// ToDomain converts d to a [density.Density].
func (d Density) ToDomain() density.Density {
	return density.New(d.Amount, densityUnit[d.Unit])
}
