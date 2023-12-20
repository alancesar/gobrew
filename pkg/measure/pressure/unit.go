package pressure

const (
	PSI Unit = iota
	Bar
	Kgfcm2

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

type Unit int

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
