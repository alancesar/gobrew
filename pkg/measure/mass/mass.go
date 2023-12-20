package mass

import (
	"fmt"
	"gobrew/pkg/numeric"
)

type Mass struct {
	amount float64
	unit   Unit
}

func New(amount float64, unit Unit) Mass {
	return Mass{
		amount: amount,
		unit:   unit,
	}
}

func NewInGram(value float64) Mass {
	return New(value, Gram)
}

func NewInKilogram(value float64) Mass {
	return New(value, Kilogram)
}

func NewInPound(value float64) Mass {
	return New(value, Pound)
}

func (m Mass) Unit() string {
	return m.unit.Symbol()
}

func (m Mass) Amount() float64 {
	return m.amount
}

func (m Mass) InGrams() float64 {
	return m.In(Gram)
}

func (m Mass) InMilligrams() float64 {
	return m.In(Milligram)
}

func (m Mass) InPounds() float64 {
	return m.In(Pound)
}

func (m Mass) InOunces() float64 {
	return m.In(Ounce)
}

func (m Mass) In(unit Unit) float64 {
	return m.amount * m.unit.inGrams() / unit.inGrams()
}

func (m Mass) String() string {
	rawValue := numeric.Format(m.amount)
	return fmt.Sprintf("%s%s", rawValue, m.unit.Symbol())
}
