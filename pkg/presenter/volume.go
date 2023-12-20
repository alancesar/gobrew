package presenter

import (
	"gobrew/pkg/measure/volume"
)

var (
	volumeUnit = map[string]volume.Unit{
		"ml":    volume.Milliliter,
		"l":     volume.Liter,
		"gal":   volume.Gallon,
		"fl_oz": volume.Ounce,
		"qt":    volume.Quart,
		"pt":    volume.Pint,
	}
)

type (
	Volume struct {
		Unit   string  `json:"unit" validate:"oneof=ml l gal fl_oz qt pt,required"`
		Amount float64 `json:"amount" validate:"required"`
	}
)

func (v Volume) ToDomain() volume.Volume {
	unit := volumeUnit[v.Unit]
	return volume.New(v.Amount, unit)
}
