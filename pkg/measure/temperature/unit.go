package temperature

// Supported temperature scales.
const (
	Celsius Unit = iota
	Fahrenheit
)

var (
	symbols = map[Unit]string{
		Celsius:    "°C",
		Fahrenheit: "°F",
	}
)

type (
	// Unit is a temperature scale.
	Unit uint8
)

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}
