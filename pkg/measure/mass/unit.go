package mass

// Unit is a mass unit.
type Unit uint8

// Supported mass units. Pound and Ounce are avoirdupois units.
const (
	Milligram Unit = iota
	Gram
	Kilogram
	Pound
	Ounce
)

const (
	poundInGrams  = 453.592
	ouncesInPound = 16
)

var symbols = map[Unit]string{
	Milligram: "mg",
	Gram:      "g",
	Kilogram:  "kg",
	Pound:     "lb",
	Ounce:     "oz",
}

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}

func (u Unit) inGrams() float64 {
	switch u {
	case Milligram:
		return 0.001
	case Gram:
		return 1
	case Kilogram:
		return 1000
	case Pound:
		return poundInGrams
	case Ounce:
		return poundInGrams / ouncesInPound
	default:
		return 0
	}
}
