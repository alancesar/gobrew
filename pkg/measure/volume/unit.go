package volume

// Supported volume units. Unprefixed Gallon, Ounce, Quart and Pint are
// imperial units; the US-prefixed ones are US customary units.
const (
	Milliliter Unit = iota
	Liter
	Gallon // imperial gallon (~4.546 l)
	Ounce  // imperial fluid ounce (1/160 imperial gallon)
	Quart  // imperial quart (1/4 imperial gallon)
	Pint   // imperial pint (1/8 imperial gallon)
	USGallon
	USOunce // US fluid ounce (1/128 US gallon)
	USQuart // US quart (1/4 US gallon)
	USPint  // US pint (1/8 US gallon)

	gallonInLiters   = 4.54609
	usGallonInLiters = 3.78541
)

var (
	symbols = map[Unit]string{
		Milliliter: "ml",
		Liter:      "l",
		Gallon:     "gal",
		USGallon:   "gal",
		Ounce:      "fl. oz",
		USOunce:    "fl. oz",
		Quart:      "qt",
		USQuart:    "qt",
		Pint:       "pt",
		USPint:     "pt",
	}
)

type (
	// Unit is a volume unit.
	Unit uint8
)

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}

func (u Unit) inLiters() float64 {
	switch u {
	case Milliliter:
		return 0.001
	case Liter:
		return 1
	case Gallon:
		return gallonInLiters
	case Ounce:
		return gallonInLiters / 160
	case Quart:
		return gallonInLiters / 4
	case Pint:
		return gallonInLiters / 8
	case USGallon:
		return usGallonInLiters
	case USOunce:
		return usGallonInLiters / 128
	case USQuart:
		return usGallonInLiters / 4
	case USPint:
		return usGallonInLiters / 8
	default:
		return 0
	}
}
