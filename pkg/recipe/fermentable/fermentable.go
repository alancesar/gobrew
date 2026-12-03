package fermentable

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"math"
)

type (
	Fermentable struct {
		Quantity mass.Mass
		Color    color.Color
		PPG      float64
		Mashed   bool
	}

	FermentableList []Fermentable
)

func (fl FermentableList) ExpectedGravity(efficiency, attenuation float64, batchSize volume.Volume) (og, fg density.Density) {
	ppgMashedPoints := 0.0
	ppgNotMashedPoints := 0.0

	for _, fermentable := range fl {
		if fermentable.Mashed {
			ppgMashedPoints += fermentable.PPG * fermentable.Quantity.InPounds()
		} else {
			ppgNotMashedPoints += fermentable.PPG * fermentable.Quantity.InPounds()
		}
	}

	points := (ppgMashedPoints * efficiency) + ppgNotMashedPoints
	og = calculateGravity(points, batchSize)
	fg = density.NewInSG(((og.InSG() - 1) * (1 - attenuation)) + 1)
	return og, fg
}

//func (r Recipe) CalculateExpectedGravity() Gravity {
//	if r.WortCollected == nil || r.BatchSize == nil {
//		return Gravity{}
//	}
//
//	points := (r.Fermentable.PPGMashingPoints() * r.Efficiency) + r.Fermentable.PPGNotMashingPoints()
//
//	og := density.NewInSG(((points / r.BatchSize.InUSGallons()) * 0.001) + 1)
//	fg := density.NewInSG(((og.InSG() - 1) * (1 - r.Attenuation)) + 1)
//	return Gravity{
//		PreBoil: density.NewInSG(((points / r.WortCollected.InUSGallons()) * 0.001) + 1),
//		OG:      og,
//		FG:      fg,
//	}
//}

func (fl FermentableList) ExpectedPreBoilGravity(efficiency float64, wortCollected volume.Volume) density.Density {
	ppgMashedPoints := 0.0
	ppgNotMashedPoints := 0.0

	for _, fermentable := range fl {
		if fermentable.Mashed {
			ppgMashedPoints += fermentable.PPG * fermentable.Quantity.InPounds()
		} else {
			ppgNotMashedPoints += fermentable.PPG * fermentable.Quantity.InPounds()
		}
	}

	points := (ppgMashedPoints * efficiency) + ppgNotMashedPoints
	preBoilGravity := calculateGravity(points, wortCollected)
	return preBoilGravity
}

func (fl FermentableList) ExpectedColor(batchSize volume.Volume) color.Color {
	mcu := 0.0
	for _, fermentable := range fl {
		mcu += fermentable.Quantity.InPounds() * fermentable.Color.InLovibond() / batchSize.InUSGallons()
	}
	srm := 1.4922 * math.Pow(mcu, 0.6859)
	return color.NewInSRM(srm)
}

func calculateGravity(points float64, v volume.Volume) density.Density {
	return density.NewInSG(((points / v.InUSGallons()) * 0.001) + 1)
}

//func (fl FermentableList) PPGMashingPoints() (mashingPoints float64) {
//	for _, input := range fl {
//		if input.Mashed {
//			mashingPoints += input.PPG * input.Quantity.InPounds()
//		}
//	}
//
//	return mashingPoints
//}
//
//func (fl FermentableList) PPGNotMashingPoints() (notMashingPoints float64) {
//	for _, input := range fl {
//		if !input.Mashed {
//			notMashingPoints += input.PPG * input.Quantity.InPounds()
//		}
//	}
//
//	return notMashingPoints
//}
