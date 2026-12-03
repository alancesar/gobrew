package temperature

// Unit is a temperature scale.
type Unit uint8

// Supported temperature scales.
const (
	Celsius Unit = iota
	Fahrenheit
)

var symbols = map[Unit]string{
	Celsius:    "°C",
	Fahrenheit: "°F",
}

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}
