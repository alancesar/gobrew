// Package presenter holds the JSON request and response models of the HTTP
// API and converts them to and from the domain types in gobrew/pkg/measure and
// gobrew/pkg/recipe.
//
// Request models carry `validate` tags for github.com/go-playground/validator.
// ToDomain methods assume the model has already been validated: an unknown
// unit string maps to the zero value of the domain unit.
package presenter

import (
	"fmt"
)

// Measurable is implemented by every domain measurement type (mass, volume,
// density, color...).
type Measurable interface {
	fmt.Stringer
	Unit() string
	Amount() float64
}

// Measure is the JSON representation of a measurement in API responses.
type Measure struct {
	Unit   string  `json:"unit"`
	Amount float64 `json:"amount"`
	// Pretty is the human-readable form, e.g. "20l" or "1.050 SG".
	Pretty string `json:"pretty"`
}

// NewMeasure returns the API representation of m.
func NewMeasure(m Measurable) Measure {
	return Measure{
		Unit:   m.Unit(),
		Amount: m.Amount(),
		Pretty: m.String(),
	}
}
