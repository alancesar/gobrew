package density

// Supported density scales.
//
// TODO: add Plato (°P).
const (
	Brix Unit = iota // degrees Brix, as read on a refractometer
	SG               // specific gravity, as read on a hydrometer (e.g. 1.050)

	brixPrecisionDecimalPlaces = 1
	sgPrecisionDecimalPlaces   = 3
)

var (
	symbols = map[Unit]string{
		Brix: "Brix",
		SG:   "SG",
	}
)

type (
	// Unit is a wort density scale.
	Unit uint8
)

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}
