// Package density models wort and beer density in specific gravity (SG) and
// degrees Brix, converts between them, and corrects refractometer readings
// taken after fermentation has started.
package density

import (
	"fmt"

	"gobrew/pkg/numeric"
)

type (
	// Density is an immutable density measurement expressed in a given [Unit].
	// The zero value is 0 Brix.
	Density struct {
		amount float64
		unit   Unit
	}
)

// New returns a Density of value expressed in unit.
func New(value float64, unit Unit) Density {
	return Density{
		amount: value,
		unit:   unit,
	}
}

// NewInSG returns a Density expressed in specific gravity.
func NewInSG(value float64) Density {
	return New(value, SG)
}

// NewInBrix returns a Density expressed in degrees Brix.
func NewInBrix(value float64) Density {
	return New(value, Brix)
}

// Unit returns the symbol of the unit the density was created with.
func (d Density) Unit() string {
	return d.unit.Symbol()
}

// Amount returns the value in the unit the density was created with.
func (d Density) Amount() float64 {
	return d.amount
}

// In converts the density to unit. It returns 0 for an unknown unit.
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

// InSG converts the density to specific gravity.
func (d Density) InSG() float64 {
	return d.In(SG)
}

// InBrix converts the density to degrees Brix.
func (d Density) InBrix() float64 {
	return d.In(Brix)
}

// String formats the density for display, e.g. "1.050 SG" or "12.4 Brix".
// It returns "" for an unknown unit.
func (d Density) String() string {
	var formatted string

	switch d.unit {
	case SG:
		formatted = numeric.FormatWithPrecision(d.amount, sgPrecisionDecimalPlaces)
	case Brix:
		formatted = numeric.FormatWithPrecision(d.amount, brixPrecisionDecimalPlaces)
	default:
		return ""
	}

	return fmt.Sprintf("%s %s", formatted, d.unit.Symbol())
}

// sgToBrix uses the cubic polynomial fit commonly used by brewing software
// (valid for typical wort gravities).
func sgToBrix(sg float64) float64 {
	return (((((182.4601 * sg) - 775.6821) * sg) + 1262.7794) * sg) - 669.5622
}

// brixToSG uses the inverse empirical approximation of sgToBrix.
func brixToSG(brix float64) float64 {
	return (brix / (258.6 - ((brix / 258.2) * 227.1))) + 1
}
