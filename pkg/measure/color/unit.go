package color

const (
	EBC Unit = iota
	SRM
	Lovibond
)

var (
	symbols = map[Unit]string{
		EBC:      "EBC",
		SRM:      "SRM",
		Lovibond: "°L",
	}
)

type (
	Unit int
)

func (u Unit) Symbol() string {
	return symbols[u]
}
