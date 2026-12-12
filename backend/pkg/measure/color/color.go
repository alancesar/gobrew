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
	// ebcPerSRM is the standard EBC = SRM * 1.97 relation. It is the single
	// source of truth: SRM = EBC / ebcPerSRM, so the conversions are reciprocal.
	ebcPerSRM = 1.97

	// Lovibond ↔ SRM uses the Morey approximation:
	// SRM = 1.3546 × °L − 0.76.
	srmToLovibondFactor     = 1.3546
	srmToLovibondCorrection = 0.76

	// maxSRMValue and minSRMValue bound the srmToRGB lookup table.
	maxSRMValue = 40
	minSRMValue = 1
)

type (
	// Color is an immutable color measurement expressed in a given [Unit].
	// The zero value is 0 EBC.
	Color struct {
		amount float64
		unit   Unit
	}
)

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

// MaltRating returns the color rating of a malt, in degrees Lovibond, for
// the MCU (malt color units) calculation. For malts SRM and °L are the same
// scale, so a rating in SRM or °L is returned as is and one in EBC is
// divided by 1.97. The beer-color Lovibond ↔ SRM formula of [Color.In] does
// not apply.
func (c Color) MaltRating() float64 {
	if c.unit == EBC {
		return c.amount / ebcPerSRM
	}

	return c.amount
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

// RGBA implements [image/color.Color], so a Color can be used directly with
// the standard image packages (e.g. [image/color.NRGBAModel] or
// [image/draw]). It returns the alpha-premultiplied 16-bit (0–0xffff)
// components of the beer shade for this color; the color is always fully
// opaque.
//
// The shade is interpolated between the table entries of the two nearest
// integer SRM values (see [Color.RGB8]) and computed at 16-bit precision, so
// it is not rounded to 8 bits first.
func (c Color) RGBA() (r, g, b, a uint32) {
	rf, gf, bf := c.shade()

	return to16(rf), to16(gf), to16(bf), 0xffff
}

// RGB8 returns the 8-bit (0–255) red, green and blue components of the beer
// shade for this color.
//
// The shade table holds one color per integer SRM from 1 to 40. A fractional
// SRM is linearly interpolated between its two neighbors, so the color
// changes smoothly instead of in 1 SRM (about 2 EBC) steps; an integer SRM
// returns its table entry exactly. The SRM value is clamped to the 1–40 range
// first, so very pale or very dark colors map to the palest or darkest shade
// available.
func (c Color) RGB8() (r, g, b uint8) {
	rf, gf, bf := c.shade()

	return to8(rf), to8(gf), to8(bf)
}

// Hex returns the approximate beer shade for this color in "#RRGGBB"
// uppercase hexadecimal notation, formatted from [Color.RGB8].
func (c Color) Hex() string {
	r, g, b := c.RGB8()

	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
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

// shade returns the beer shade for c as 8-bit-scale channel values
// (0–255, not rounded), interpolated in sRGB between the table entries of the
// two integer SRM values around c. The table is itself an approximation and
// neighbors are close, so interpolating in a linear-light space would not
// make a visible difference. A NaN SRM maps to the palest shade.
func (c Color) shade() (r, g, b float64) {
	srm := c.In(SRM)
	if math.IsNaN(srm) {
		srm = minSRMValue
	}

	srm = max(minSRMValue, min(srm, maxSRMValue))
	lower := int(srm) // srm >= 1, so the conversion floors it
	upper := min(lower+1, maxSRMValue)
	t := srm - float64(lower)

	r0, g0, b0 := srmToRGB[lower].RGB8()
	r1, g1, b1 := srmToRGB[upper].RGB8()

	return lerp(r0, r1, t), lerp(g0, g1, t), lerp(b0, b1, t)
}

func (c Color) toSRM() float64 {
	switch c.unit {
	case EBC:
		return c.amount / ebcPerSRM
	case Lovibond:
		return lovibondToSRM(c.amount)
	default:
		return c.amount
	}
}

func (c Color) toEBC() float64 {
	switch c.unit {
	case SRM:
		return c.amount * ebcPerSRM
	case Lovibond:
		return lovibondToSRM(c.amount) * ebcPerSRM
	default:
		return c.amount
	}
}

func (c Color) toLovibond() float64 {
	switch c.unit {
	case SRM:
		return srmToLovibond(c.amount)
	case EBC:
		return srmToLovibond(c.amount / ebcPerSRM)
	default:
		return c.amount
	}
}

// lerp returns the value t (0–1) of the way from a to b.
func lerp(a, b uint8, t float64) float64 {
	return float64(a) + (float64(b)-float64(a))*t
}

// to8 rounds an 8-bit-scale channel value (0–255) to uint8.
func to8(v float64) uint8 {
	return uint8(math.Round(v))
}

// to16 scales an 8-bit-scale channel value (0–255) to 16 bits (0–0xffff).
func to16(v float64) uint32 {
	return uint32(math.Round(v * 0x101))
}

func srmToLovibond(srm float64) float64 {
	return (srm + srmToLovibondCorrection) / srmToLovibondFactor
}

func lovibondToSRM(lovibond float64) float64 {
	return (srmToLovibondFactor * lovibond) - srmToLovibondCorrection
}
