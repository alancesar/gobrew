package density

import (
	"gobrew/pkg/numeric"
	"math"
)

func RefractometerCorrection(og, fg Density, wortCorrection float64) Density {
	correctedOGBrix := og.InBrix() * wortCorrection
	correctedFGBrix := fg.InBrix() * wortCorrection

	correction := 1 - 0.0044993*correctedOGBrix + 0.0117741*correctedFGBrix +
		0.000275806*math.Pow(correctedOGBrix, 2) - 0.00127169*math.Pow(correctedFGBrix, 2) -
		0.00000727999*math.Pow(correctedOGBrix, 3) + 0.0000632929*math.Pow(correctedFGBrix, 3)

	rounded := numeric.Round(correction, 3)
	return NewInSG(rounded)
}
