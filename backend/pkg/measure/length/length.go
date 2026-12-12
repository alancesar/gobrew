// Package length models lengths, such as the elevation of a brewery, in
// meters and feet, and converts between them.
package length

import (
	"gobrew/pkg/numeric"
)

type (
	// Length is an immutable length measurement expressed in a given [Unit].
	// The zero value is 0 m.
	Length struct {
		amount float64
		unit   Unit
	}
)

// New returns a Length of amount expressed in unit.
func New(amount float64, unit Unit) Length {
	return Length{
		amount: amount,
		unit:   unit,
	}
}

// NewInMeters returns a Length expressed in meters.
func NewInMeters(value float64) Length {
	return New(value, Meter)
}

// NewInFeet returns a Length expressed in feet.
func NewInFeet(value float64) Length {
	return New(value, Foot)
}

// Unit returns the symbol of the unit the length was created with.
func (l Length) Unit() string {
	return l.unit.Symbol()
}

// Amount returns the value in the unit the length was created with.
func (l Length) Amount() float64 {
	return l.amount
}

// InMeters converts the length to meters.
func (l Length) InMeters() float64 {
	return l.In(Meter)
}

// InFeet converts the length to feet.
func (l Length) InFeet() float64 {
	return l.In(Foot)
}

// In converts the length to unit.
func (l Length) In(unit Unit) float64 {
	return l.amount * l.unit.inMeters() / unit.inMeters()
}

// To returns the length converted to unit.
func (l Length) To(unit Unit) Length {
	return New(l.In(unit), unit)
}

// String formats the length for display, e.g. "760m" or "2493ft".
func (l Length) String() string {
	return numeric.Format(l.amount) + l.unit.Symbol()
}
