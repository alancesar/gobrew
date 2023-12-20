package temperature

import (
	"fmt"
	"gobrew/pkg/numeric"
)

type Temperature struct {
	amount float64
	unit   Unit
}

func New(value float64, unit Unit) Temperature {
	return Temperature{
		amount: value,
		unit:   unit,
	}
}

func NewInCelsius(value float64) Temperature {
	return New(value, Celsius)
}

func NewInFahrenheit(value float64) Temperature {
	return New(value, Fahrenheit)
}

func (t Temperature) Unit() string {
	return t.unit.Symbol()
}

func (t Temperature) Amount() float64 {
	return t.amount
}

func (t Temperature) In(unit Unit) float64 {
	switch unit {
	case t.unit:
		return t.amount
	case Celsius:
		return (t.amount - 32) / 1.8
	case Fahrenheit:
		return (t.amount * 1.8) + 32
	}

	return 0
}

func (t Temperature) InCelsius() float64 {
	return t.In(Celsius)
}

func (t Temperature) InFahrenheit() float64 {
	return t.In(Fahrenheit)
}

func (t Temperature) String() string {
	rawValue := numeric.Format(t.amount)
	return fmt.Sprintf("%s%s", rawValue, t.unit.Symbol())
}
