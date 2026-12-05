// Package pressure models gas pressure (e.g. keg or fermenter head pressure)
// in PSI, bar and kgf/cm², and derives carbonation levels from it.
package pressure

import (
	"gobrew/pkg/numeric"
)

type (
	// Pressure is an immutable gauge pressure measurement expressed in a given
	// [Unit]. The zero value is 0 PSI.
	Pressure struct {
		amount float64
		unit   Unit
	}
)

// New returns a Pressure of amount expressed in unit.
func New(amount float64, unit Unit) Pressure {
	return Pressure{
		amount: amount,
		unit:   unit,
	}
}

// NewInPSI returns a Pressure expressed in pounds per square inch.
func NewInPSI(value float64) Pressure {
	return New(value, PSI)
}

// NewInKgfcm2 returns a Pressure expressed in kilogram-force per square
// centimeter.
func NewInKgfcm2(value float64) Pressure {
	return New(value, Kgfcm2)
}

// NewInBar returns a Pressure expressed in bar.
func NewInBar(value float64) Pressure {
	return New(value, Bar)
}

// Unit returns the symbol of the unit the pressure was created with.
func (p Pressure) Unit() string {
	return p.unit.Symbol()
}

// Amount returns the value in the unit the pressure was created with.
func (p Pressure) Amount() float64 {
	return p.amount
}

// InPSI converts the pressure to pounds per square inch.
func (p Pressure) InPSI() float64 {
	return p.In(PSI)
}

// InKgfcm2 converts the pressure to kilogram-force per square centimeter.
func (p Pressure) InKgfcm2() float64 {
	return p.In(Kgfcm2)
}

// InBar converts the pressure to bar.
func (p Pressure) InBar() float64 {
	return p.In(Bar)
}

// In converts the pressure to unit.
func (p Pressure) In(unit Unit) float64 {
	return p.amount * p.unit.inKgfcm2() / unit.inKgfcm2()
}

// To returns the pressure converted to unit.
func (p Pressure) To(unit Unit) Pressure {
	return New(p.In(unit), unit)
}

// String formats the pressure for display, e.g. "12PSI".
func (p Pressure) String() string {
	return numeric.Format(p.amount) + p.unit.Symbol()
}
