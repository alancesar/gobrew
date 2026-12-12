// Package numeric provides small float64 helpers for formatting, rounding and
// comparing measurement values.
package numeric

import (
	"math"
	"strconv"
)

const (
	formatter        = 'f'
	defaultPrecision = -1
	bitSize          = 64
)

// Format formats value in decimal notation using the smallest number of
// digits needed to represent it exactly (e.g. 1.5 -> "1.5", 20 -> "20").
func Format(value float64) string {
	return FormatWithPrecision(value, defaultPrecision)
}

// FormatWithPrecision formats value in decimal notation with exactly precision
// digits after the decimal point. A negative precision behaves like [Format].
func FormatWithPrecision(value float64, precision int) string {
	return strconv.FormatFloat(value, formatter, precision, bitSize)
}

// Compare reports whether a and b are equal once both are rounded to
// precision decimal places. Use it instead of == to compare results of
// floating-point formulas.
func Compare(a, b float64, precision int) bool {
	if a == b {
		return true
	}

	return Round(a, precision) == Round(b, precision)
}

// Round rounds input half away from zero to the given number of decimal
// places. A negative decimal rounds to the left of the decimal point
// (e.g. Round(1234, -2) == 1200).
func Round(input float64, decimal int) float64 {
	factor := math.Pow10(decimal)

	return math.Round(input*factor) / factor
}
