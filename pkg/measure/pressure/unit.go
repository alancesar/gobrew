package pressure

// Supported pressure units.
const (
	PSI    Unit = iota // pounds per square inch
	Bar                // bar
	Kgfcm2             // kilogram-force per square centimeter

	psiInKgfcm2 = 0.070307
	barInKgfcm2 = 1.01972
)

var (
	symbols = map[Unit]string{
		PSI:    "PSI",
		Bar:    "Bar",
		Kgfcm2: "kgf/cm²",
	}
)

type (
	// Unit is a pressure unit.
	Unit int
)

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}

func (u Unit) inKgfcm2() float64 {
	switch u {
	case Bar:
		return barInKgfcm2
	case Kgfcm2:
		return 1
	case PSI:
		return psiInKgfcm2
	default:
		return 0
	}
}
