package presenter

import (
	"gobrew/pkg/measure/volume"
)

var (
	volumeUnit = map[string]volume.Unit{
		"ml":        volume.Milliliter,
		"l":         volume.Liter,
		"gal":       volume.USGallon,
		"fl_oz":     volume.USOunce,
		"qt":        volume.USQuart,
		"pt":        volume.USPint,
		"imp_gal":   volume.Gallon,
		"imp_fl_oz": volume.Ounce,
		"imp_qt":    volume.Quart,
		"imp_pt":    volume.Pint,
	}
)

type (
	Volume struct {
		Unit   string  `json:"unit" validate:"oneof=ml l gal fl_oz qt pt imp_gal imp_fl_oz imp_qt imp_pt,required"`
		Amount float64 `json:"amount" validate:"required"`
	}
)

func (v Volume) ToDomain() volume.Volume {
	unit := volumeUnit[v.Unit]
	return volume.New(v.Amount, unit)
}
