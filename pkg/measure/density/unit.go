package density

const (
	Brix Unit = iota
	SG

	brixPrecisionDecimalPlaces = 1
	sgPrecisionDecimalPlaces   = 3
)

var (
	symbols = map[Unit]string{
		Brix: "Brix",
		SG:   "SG",
		// TODO: Plato: °L
	}
)

type (
	Unit uint8
)

func (u Unit) Symbol() string {
	switch u {
	case Brix:
		return "Brix"
	case SG:
		return "SG"
	default:
		return ""
	}
}
