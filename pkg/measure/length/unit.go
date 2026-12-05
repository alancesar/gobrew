package length

// Unit is a length unit.
type Unit uint8

// Supported length units. Foot is the international foot (0.3048 m).
const (
	Meter Unit = iota
	Foot
)

const footInMeters = 0.3048

var symbols = map[Unit]string{
	Meter: "m",
	Foot:  "ft",
}

// Symbol returns the display symbol of u, or "" for an unknown unit.
func (u Unit) Symbol() string {
	return symbols[u]
}

func (u Unit) inMeters() float64 {
	switch u {
	case Meter:
		return 1
	case Foot:
		return footInMeters
	default:
		return 0
	}
}
