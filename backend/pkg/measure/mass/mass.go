// Package mass models weights of ingredients (malts, hops, adjuncts) in
// metric and avoirdupois units, and converts between them.
package mass

import (
	"gobrew/pkg/numeric"
)

type (
	// Mass is an immutable mass measurement expressed in a given [Unit].
	// The zero value is 0 mg.
	Mass struct {
		amount float64
		unit   Unit
	}
)

// New returns a Mass of amount expressed in unit.
func New(amount float64, unit Unit) Mass {
	return Mass{
		amount: amount,
		unit:   unit,
	}
}

// NewInGram returns a Mass expressed in grams.
func NewInGram(value float64) Mass {
	return New(value, Gram)
}

// NewInKilogram returns a Mass expressed in kilograms.
func NewInKilogram(value float64) Mass {
	return New(value, Kilogram)
}

// NewInPound returns a Mass expressed in avoirdupois pounds.
func NewInPound(value float64) Mass {
	return New(value, Pound)
}

// Unit returns the symbol of the unit the mass was created with.
func (m Mass) Unit() string {
	return m.unit.Symbol()
}

// Amount returns the value in the unit the mass was created with.
func (m Mass) Amount() float64 {
	return m.amount
}

// InGrams converts the mass to grams.
func (m Mass) InGrams() float64 {
	return m.In(Gram)
}

// InMilligrams converts the mass to milligrams.
func (m Mass) InMilligrams() float64 {
	return m.In(Milligram)
}

// InPounds converts the mass to avoirdupois pounds.
func (m Mass) InPounds() float64 {
	return m.In(Pound)
}

// InOunces converts the mass to avoirdupois ounces.
func (m Mass) InOunces() float64 {
	return m.In(Ounce)
}

// In converts the mass to unit.
func (m Mass) In(unit Unit) float64 {
	return m.amount * m.unit.inGrams() / unit.inGrams()
}

// To returns the mass converted to unit.
func (m Mass) To(unit Unit) Mass {
	return New(m.In(unit), unit)
}

// String formats the mass for display, e.g. "40g" or "1.5lb".
func (m Mass) String() string {
	return numeric.Format(m.amount) + m.unit.Symbol()
}
