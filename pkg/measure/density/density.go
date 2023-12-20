package density

import (
	"fmt"
	"gobrew/pkg/numeric"
)

type (
	Density struct {
		amount float64
		unit   Unit
	}
)

func New(value float64, unit Unit) Density {
	return Density{
		amount: value,
		unit:   unit,
	}
}

func NewInSG(value float64) Density {
	return New(value, SG)
}

func NewInBrix(value float64) Density {
	return New(value, Brix)
}

func (d Density) Unit() string {
	return d.unit.Symbol()
}

func (d Density) Amount() float64 {
	return d.amount
}

func (d Density) In(unit Unit) float64 {
	switch unit {
	case d.unit:
		return d.amount
	case Brix:
		return sgToBrix(d.amount)
	case SG:
		return brixToSG(d.amount)
	default:
		return 0
	}
}

func (d Density) InSG() float64 {
	return d.In(SG)
}

func (d Density) InBrix() float64 {
	return d.In(Brix)
}

func (d Density) String() string {
	var formatted string
	switch d.unit {
	case SG:
		formatted = numeric.FormatWithPrecision(d.amount, sgPrecisionDecimalPlaces)
	case Brix:
		formatted = numeric.FormatWithPrecision(d.amount, brixPrecisionDecimalPlaces)
	default:
		return formatted
	}

	return fmt.Sprintf("%s %s", formatted, d.unit.Symbol())
}

func sgToBrix(sg float64) float64 {
	return (((((182.4601 * sg) - 775.6821) * sg) + 1262.7794) * sg) - 669.5622
}

func brixToSG(brix float64) float64 {
	return (brix / (258.6 - ((brix / 258.2) * 227.1))) + 1
}
