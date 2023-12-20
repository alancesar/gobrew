package volume

const (
	Milliliter Unit = iota
	Liter
	Gallon
	Ounce
	Quart
	Pint
	USGallon
	USOunce
	USQuart
	USPint

	gallonInLiters    = 4.54609
	usGallonInLitters = 3.78541

	milliliterSymbol = "ml"
	literSymbol      = "l"
	gallonSymbol     = "gal"
	ounceSymbol      = "fl. oz"
	quartSymbol      = "qt"
	pintSymbol       = "pt"
)

var (
	symbols = map[Unit]string{
		Milliliter: "ml",
		Liter:      "l",
		Gallon:     "gal",
		USGallon:   "gal",
		Ounce:      "fl. oz",
		USOunce:    "fl. oz",
		Quart:      "qt ",
		USQuart:    "qt",
		Pint:       "pt",
		USPint:     "pt",
	}
)

type (
	Unit uint8
)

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
		return Gallon.inLiters() / 160
	case Quart:
		return Gallon.inLiters() / 4
	case Pint:
		return Gallon.inLiters() / 8
	case USGallon:
		return usGallonInLitters
	case USOunce:
		return USGallon.inLiters() / 128
	case USQuart:
		return USQuart.inLiters() / 4
	case USPint:
		return USGallon.inLiters() / 8
	default:
		return 0
	}
}
