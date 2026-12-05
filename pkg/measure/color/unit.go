package color

// Supported color scales.
const (
	EBC      Unit = iota // European Brewery Convention
	SRM                  // Standard Reference Method
	Lovibond             // degrees Lovibond (°L), mostly used for malts
)

var (
	symbols = map[Unit]string{
		EBC:      "EBC",
		SRM:      "SRM",
		Lovibond: "°L",
	}
)

type (
	// Unit is a color scale.
	Unit int
)

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}
