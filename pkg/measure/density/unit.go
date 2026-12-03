package density

// Unit is a wort density scale.
type Unit uint8

// Supported density scales.
//
// TODO: add Plato (°P).
const (
	Brix Unit = iota // degrees Brix, as read on a refractometer
	SG               // specific gravity, as read on a hydrometer (e.g. 1.050)
)

const (
	brixPrecisionDecimalPlaces = 1
	sgPrecisionDecimalPlaces   = 3
)

var symbols = map[Unit]string{
	Brix: "Brix",
	SG:   "SG",
}

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}
