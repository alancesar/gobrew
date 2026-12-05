// Package temperature models temperatures in Celsius and Fahrenheit and
// converts between them.
package temperature

import (
	"gobrew/pkg/numeric"
)

type (
	// Temperature is an immutable temperature measurement expressed in a given
	// [Unit]. The zero value is 0 °C.
	Temperature struct {
		amount float64
		unit   Unit
	}
)

// New returns a Temperature of value expressed in unit.
func New(value float64, unit Unit) Temperature {
	return Temperature{
		amount: value,
		unit:   unit,
	}
}

// NewInCelsius returns a Temperature expressed in degrees Celsius.
func NewInCelsius(value float64) Temperature {
	return New(value, Celsius)
}

// NewInFahrenheit returns a Temperature expressed in degrees Fahrenheit.
func NewInFahrenheit(value float64) Temperature {
	return New(value, Fahrenheit)
}

// Unit returns the symbol of the unit the temperature was created with.
func (t Temperature) Unit() string {
	return t.unit.Symbol()
}

// Amount returns the value in the unit the temperature was created with.
func (t Temperature) Amount() float64 {
	return t.amount
}

// In converts the temperature to unit. It returns 0 for an unknown unit.
func (t Temperature) In(unit Unit) float64 {
	switch unit {
	case t.unit:
		return t.amount
	case Celsius:
		return (t.amount - 32) / 1.8
	case Fahrenheit:
		return (t.amount * 1.8) + 32
	default:
		return 0
	}
}

// InCelsius converts the temperature to degrees Celsius.
func (t Temperature) InCelsius() float64 {
	return t.In(Celsius)
}

// InFahrenheit converts the temperature to degrees Fahrenheit.
func (t Temperature) InFahrenheit() float64 {
	return t.In(Fahrenheit)
}

// To returns the temperature converted to unit.
func (t Temperature) To(unit Unit) Temperature {
	return New(t.In(unit), unit)
}

// String formats the temperature for display, e.g. "20°C".
func (t Temperature) String() string {
	return numeric.Format(t.amount) + t.unit.Symbol()
}
