package hop

import (
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
	"math"
)

type (
	calculateBitternessRequest struct {
		Hops          Hops
		WortGravity   density.Density
		WortCollected volume.Volume
		BatchSize     volume.Volume
	}
)

func GaretzBitternessCalculator(request calculateBitternessRequest) float64 {
	caFactor := request.BatchSize.InUSGallons() * calculateCombinedAdjustment(request)

	var ibu float64
	for _, input := range request.Hops.Filter(BoilApplication) {
		utilization := 7.2994 + (15.0746 * math.Tanh((float64(input.Application.Duration)-21.86)/24.71))
		ibu += (utilization * (input.AlphaAcids * 100) * input.Quantity.InOunces() * 0.749) / caFactor
	}

	return numeric.Round(ibu, 0)
}

func calculateCombinedAdjustment(request calculateBitternessRequest) float64 {
	cf := request.BatchSize.InUSGallons() / request.WortCollected.InUSGallons()
	bg := (cf * (request.WortGravity.InSG() - 1)) + 1
	gf := (bg-cutoffGravity)/0.2 + 1
	// TODO 25 = expected IBU
	hf := ((cf * 25) / 260) + 1
	// TODO 2500 = elevation in feet
	tf := ((2500 / 550) * 0.02) + 1

	return gf * hf * tf
}
