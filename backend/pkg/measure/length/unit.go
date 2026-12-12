package length

// Supported length units. Foot is the international foot (0.3048 m).
const (
	Meter Unit = iota
	Foot

	footInMeters = 0.3048
)

var (
	symbols = map[Unit]string{
		Meter: "m",
		Foot:  "ft",
	}
)

type (
	// Unit is a length unit.
	Unit uint8
)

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
