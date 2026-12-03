package presenter

import (
	"gobrew/pkg/measure/volume"
)

// volumeUnit maps API unit names to domain units. Unprefixed gallons, quarts,
// pints and fluid ounces are US customary units; imperial ones use the "imp_"
// prefix.
var volumeUnit = map[string]volume.Unit{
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

// Volume is the JSON representation of a volume in API requests.
type Volume struct {
	Unit   string  `json:"unit"   validate:"required,oneof=ml l gal fl_oz qt pt imp_gal imp_fl_oz imp_qt imp_pt"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

// ToDomain converts v to a [volume.Volume].
func (v Volume) ToDomain() volume.Volume {
	return volume.New(v.Amount, volumeUnit[v.Unit])
}
