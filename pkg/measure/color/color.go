// Package color models beer and malt color in the SRM, EBC and Lovibond
// scales, converts between them, and maps a color to the approximate RGB
// shade of a beer with that color.
package color

import (
	"fmt"
	"math"

	"gobrew/pkg/numeric"
)

const (
	// ebcInSrm and srmInEbc are the linear factors between EBC and SRM.
	ebcInSrm = 0.508
	srmInEbc = 1.97

	// Lovibond ↔ SRM uses the Morey approximation:
	// SRM = 1.3546 × °L − 0.76.
	srmToLovibondFactor     = 1.3546
	srmToLovibondCorrection = 0.76

	// maxSRMValue and minSRMValue bound the srmToRGB lookup table.
	maxSRMValue = 40
	minSRMValue = 1
)

// Color is an immutable color measurement expressed in a given [Unit].
// The zero value is 0 EBC.
type Color struct {
	amount float64
	unit   Unit
}

// New returns a Color of value expressed in unit.
func New(value float64, unit Unit) Color {
	return Color{
		amount: value,
		unit:   unit,
	}
}

// NewInSRM returns a Color expressed in SRM.
func NewInSRM(amount float64) Color {
	return New(amount, SRM)
}

// NewInEBC returns a Color expressed in EBC.
func NewInEBC(amount float64) Color {
	return New(amount, EBC)
}

// NewInLovibond returns a Color expressed in degrees Lovibond.
func NewInLovibond(amount float64) Color {
	return New(amount, Lovibond)
}

// Unit returns the symbol of the unit the color was created with.
func (c Color) Unit() string {
	return c.unit.Symbol()
}

// Amount returns the value in the unit the color was created with.
func (c Color) Amount() float64 {
	return c.amount
}

// In converts the color to unit. It returns 0 for an unknown unit.
func (c Color) In(unit Unit) float64 {
	switch unit {
	case SRM:
		return c.toSRM()
	case EBC:
		return c.toEBC()
	case Lovibond:
		return c.toLovibond()
	default:
		return 0
	}
}

// InSRM converts the color to SRM.
func (c Color) InSRM() float64 {
	return c.In(SRM)
}

// InEBC converts the color to EBC.
func (c Color) InEBC() float64 {
	return c.In(EBC)
}

// InLovibond converts the color to degrees Lovibond.
func (c Color) InLovibond() float64 {
	return c.In(Lovibond)
}

// RGBA returns the 8-bit (0–255) red, green, blue and alpha components of the
// beer shade for this color. The SRM value is rounded and clamped to the 1–40
// range before the lookup, so very pale or very dark colors map to the palest
// or darkest shade available.
//
// Although the signature matches [image/color.Color], the components are
// 8-bit, not the 16-bit (0–65535) values that interface expects.
func (c Color) RGBA() (r, g, b, a uint32) {
	srm := int(math.Round(c.In(SRM)))
	srm = max(minSRMValue, min(srm, maxSRMValue))

	return srmToRGB[srm].ToRGBA()
}

// String formats the color for display, e.g. "10 SRM", "8 EBC" or "9°L".
func (c Color) String() string {
	formatted := numeric.FormatWithPrecision(c.amount, 0)
	if c.unit == Lovibond {
		// degree-style symbol (°L) is written attached to the value
		return formatted + c.unit.Symbol()
	}

	return fmt.Sprintf("%s %s", formatted, c.unit.Symbol())
}

func (c Color) toSRM() float64 {
	switch c.unit {
	case EBC:
		return ebcInSrm * c.amount
	case Lovibond:
		return lovibondToSRM(c.amount)
	default:
		return c.amount
	}
}

func (c Color) toEBC() float64 {
	switch c.unit {
	case SRM:
		return srmInEbc * c.amount
	case Lovibond:
		return lovibondToSRM(c.amount) * srmInEbc
	default:
		return c.amount
	}
}

func (c Color) toLovibond() float64 {
	switch c.unit {
	case SRM:
		return srmToLovibond(c.amount)
	case EBC:
		return srmToLovibond(c.amount * ebcInSrm)
	default:
		return c.amount
	}
}

func srmToLovibond(srm float64) float64 {
	return (srm + srmToLovibondCorrection) / srmToLovibondFactor
}

func lovibondToSRM(lovibond float64) float64 {
	return (srmToLovibondFactor * lovibond) - srmToLovibondCorrection
}
