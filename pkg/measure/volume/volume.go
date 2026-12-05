// Package volume models liquid volumes in metric, US customary and imperial
// units, and converts between them.
//
// "Gallon", "Quart", "Pint" and "Ounce" are imperial units; their US
// counterparts are prefixed with "US". Most brewing formulas assume US units.
package volume

import (
	"gobrew/pkg/numeric"
)

type (
	// Volume is an immutable volume measurement expressed in a given [Unit].
	// The zero value is 0 ml.
	Volume struct {
		amount float64
		unit   Unit
	}
)

// New returns a Volume of amount expressed in unit.
func New(amount float64, unit Unit) Volume {
	return Volume{
		amount: amount,
		unit:   unit,
	}
}

// NewInLiter returns a Volume expressed in liters.
func NewInLiter(value float64) Volume {
	return New(value, Liter)
}

// NewInGallon returns a Volume expressed in imperial gallons (~4.546 l).
func NewInGallon(value float64) Volume {
	return New(value, Gallon)
}

// NewInUSGallon returns a Volume expressed in US gallons (~3.785 l).
func NewInUSGallon(value float64) Volume {
	return New(value, USGallon)
}

// Unit returns the symbol of the unit the volume was created with. US and
// imperial units share the same symbol.
func (v Volume) Unit() string {
	return v.unit.Symbol()
}

// Amount returns the value in the unit the volume was created with.
func (v Volume) Amount() float64 {
	return v.amount
}

// InLiters converts the volume to liters.
func (v Volume) InLiters() float64 {
	return v.In(Liter)
}

// InGallons converts the volume to imperial gallons (~4.546 l).
func (v Volume) InGallons() float64 {
	return v.In(Gallon)
}

// InUSGallons converts the volume to US gallons (~3.785 l), the unit assumed
// by most brewing formulas (PPG, MCU, Rager, Daniels, Garetz).
func (v Volume) InUSGallons() float64 {
	return v.In(USGallon)
}

// In converts the volume to unit.
func (v Volume) In(unit Unit) float64 {
	return v.amount * v.unit.inLiters() / unit.inLiters()
}

// To returns the volume converted to unit.
func (v Volume) To(unit Unit) Volume {
	return New(v.In(unit), unit)
}

// String formats the volume for display, e.g. "20l" or "5gal".
func (v Volume) String() string {
	return numeric.Format(v.amount) + v.unit.Symbol()
}
