package presenter

import (
	"fmt"
)

type (
	Measurable interface {
		fmt.Stringer
		Unit() string
		Amount() float64
	}

	Measure struct {
		Unit   string  `json:"unit"`
		Amount float64 `json:"amount"`
		Pretty string  `json:"pretty"`
	}
)

func NewMeasure(measurable Measurable) Measure {
	return Measure{
		Unit:   measurable.Unit(),
		Amount: measurable.Amount(),
		Pretty: measurable.String(),
	}
}
