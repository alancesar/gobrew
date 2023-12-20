package alcohol

import (
	"gobrew/pkg/measure/density"
)

type (
	Strength struct {
		AlcoholByVolume float64
		AlcoholByWeight float64
		Attenuation     float64
	}
)

func CalculateStrength(og, fg density.Density) Strength {
	abv := (((76.08 * (og.InSG() - fg.InSG())) / (1.775 - og.InSG())) * (fg.InSG() / 0.794)) / 100
	abw := abv * 0.8
	attenuation := (og.InSG() - fg.InSG()) / (og.InSG() - 1)

	return Strength{
		AlcoholByVolume: abv,
		AlcoholByWeight: abw,
		Attenuation:     attenuation,
	}
}
