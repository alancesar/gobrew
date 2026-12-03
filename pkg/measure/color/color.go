package color

import (
	"fmt"
	"gobrew/pkg/numeric"
	"math"
)

const (
	ebcInSrm = 0.508
	srmInEbc = 1.97

	srmToLovibondFactor     = 1.3546
	srmToLovibondCorrection = 0.76

	maxSRMValue = 40
	minSRMValue = 1
)

type (
	Color struct {
		amount float64
		unit   Unit
	}
)

func New(value float64, unit Unit) Color {
	return Color{
		amount: value,
		unit:   unit,
	}
}

func NewInSRM(amount float64) Color {
	return New(amount, SRM)
}

func NewInEBC(amount float64) Color {
	return New(amount, EBC)
}

func NewInLovibond(amount float64) Color {
	return New(amount, Lovibond)
}

func (c Color) Unit() string {
	return c.unit.Symbol()
}

func (c Color) Amount() float64 {
	return c.amount
}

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

func (c Color) InSRM() float64 {
	return c.In(SRM)
}

func (c Color) InEBC() float64 {
	return c.In(EBC)
}

func (c Color) InLovibond() float64 {
	return c.In(Lovibond)
}

func (c Color) RGBA() (r, g, b, a uint32) {
	srm := int(math.Round(c.In(SRM)))
	var rgb RGB

	if srm > maxSRMValue {
		rgb = srmToRGB[maxSRMValue]
	} else if srm < minSRMValue {
		rgb = srmToRGB[minSRMValue]
	} else {
		rgb = srmToRGB[srm]
	}

	return rgb.ToRGBA()
}

func (c Color) String() string {
	formatted := numeric.FormatWithPrecision(c.amount, 0)
	if c.unit == Lovibond {
		// degree-style symbol (°L) is written attached to the value
		return fmt.Sprintf("%s%s", formatted, c.unit.Symbol())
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
