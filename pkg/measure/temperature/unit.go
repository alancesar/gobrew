package temperature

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
	Unit uint8
)

func (u Unit) Symbol() string {
	return symbols[u]
}
