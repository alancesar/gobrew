package pressure

import (
	"fmt"
	"gobrew/pkg/numeric"
)

type Pressure struct {
	amount float64
	unit   Unit
}

func New(amount float64, unity Unit) Pressure {
	return Pressure{
		amount: amount,
		unit:   unity,
	}
}

func NewInPSI(value float64) Pressure {
	return New(value, PSI)
}

func NewInKgfcm2(value float64) Pressure {
	return New(value, Kgfcm2)
}

func NewInBar(value float64) Pressure {
	return New(value, Bar)
}

func (p Pressure) Unit() string {
	return p.unit.Symbol()
}

func (p Pressure) Amount() float64 {
	return p.amount
}

func (p Pressure) InPSI() float64 {
	return p.In(PSI)
}

func (p Pressure) InKgfcm2() float64 {
	return p.In(Kgfcm2)
}

func (p Pressure) InBar() float64 {
	return p.In(Bar)
}

func (p Pressure) In(unit Unit) float64 {
	return p.amount * p.unit.inKgfcm2() / unit.inKgfcm2()
}

func (p Pressure) String() string {
	rawValue := numeric.Format(p.amount)
	return fmt.Sprintf("%s%s", rawValue, p.unit.Symbol())
}
