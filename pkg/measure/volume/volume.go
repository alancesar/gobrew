package volume

import (
	"fmt"
	"gobrew/pkg/numeric"
)

type Volume struct {
	amount float64
	unit   Unit
}

func New(amount float64, unity Unit) Volume {
	return Volume{
		amount: amount,
		unit:   unity,
	}
}

func (v Volume) Unit() string {
	return v.unit.Symbol()
}

func (v Volume) Amount() float64 {
	return v.amount
}

func NewInLiter(value float64) Volume {
	return New(value, Liter)
}

// NewInGallon creates a volume in imperial gallons (~4.546 l).
func NewInGallon(value float64) Volume {
	return New(value, Gallon)
}

// NewInUSGallon creates a volume in US gallons (~3.785 l).
func NewInUSGallon(value float64) Volume {
	return New(value, USGallon)
}

func (v Volume) InLiters() float64 {
	return v.In(Liter)
}

// InGallons returns the volume in imperial gallons (~4.546 l).
func (v Volume) InGallons() float64 {
	return v.In(Gallon)
}

// InUSGallons returns the volume in US gallons (~3.785 l), the unit assumed
// by most brewing formulas (PPG, MCU, Rager, Daniels, Garetz).
func (v Volume) InUSGallons() float64 {
	return v.In(USGallon)
}

func (v Volume) In(unit Unit) float64 {
	return v.amount * v.unit.inLiters() / unit.inLiters()
}

func (v Volume) String() string {
	rawValue := numeric.Format(v.amount)
	return fmt.Sprintf("%s%s", rawValue, v.unit.Symbol())
}
