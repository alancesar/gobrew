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

func NewInGallon(value float64) Volume {
	return New(value, Gallon)
}

func (v Volume) InLiters() float64 {
	return v.In(Liter)
}

func (v Volume) InGallons() float64 {
	return v.In(Gallon)

}

func (v Volume) In(unit Unit) float64 {
	return v.amount * v.unit.inLiters() / unit.inLiters()
}

func (v Volume) String() string {
	rawValue := numeric.Format(v.amount)
	return fmt.Sprintf("%s%s", rawValue, v.unit.Symbol())
}
