package mass

const (
	Milligram Unit = iota
	Gram
	Kilogram
	Pound
	Ounce

	poundInGrams = 453.592
)

var (
	symbols = map[Unit]string{
		Milligram: "mg",
		Gram:      "g",
		Kilogram:  "kg",
		Pound:     "lb",
		Ounce:     "oz",
	}
)

type (
	Unit uint8
)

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
		return Pound.inGrams() / 16
	default:
		return 0
	}
}
