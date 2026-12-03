package density

import "math"

// RefractometerCorrection estimates the actual final gravity from refractometer
// readings. Alcohol skews refractometer readings once fermentation starts, so
// a raw final Brix reading overstates the gravity. It uses Sean Terrill's cubic
// correction formula.
//
// The wort correction factor (WCF, typically ~1.04) compensates for the
// difference between the refractometer scale and real wort, and the reading is
// divided by it before entering the formula. Since it only applies to
// refractometer readings, a Density given in Brix is treated as a refractometer
// reading (the WCF is applied), while a Density given in SG is treated as a
// hydrometer reading (converted to Brix without the WCF).
//
// A wortCorrection that is not a positive finite number is treated as 1 (no
// correction). The result is not rounded; [Density.String] formats it with the
// display precision.
func RefractometerCorrection(og, fg Density, wortCorrection float64) Density {
	if wortCorrection <= 0 || math.IsNaN(wortCorrection) || math.IsInf(wortCorrection, 0) {
		wortCorrection = 1
	}

	ob := refractometerBrix(og, wortCorrection)
	fb := refractometerBrix(fg, wortCorrection)

	correction := 1 -
		0.0044993*ob + 0.0117741*fb +
		0.000275806*ob*ob - 0.00127169*fb*fb -
		0.00000727999*ob*ob*ob + 0.0000632929*fb*fb*fb

	return NewInSG(correction)
}

// refractometerBrix returns d in Brix, dividing by the wort correction factor
// only when d is a refractometer (Brix) reading.
func refractometerBrix(d Density, wortCorrection float64) float64 {
	if d.unit == Brix {
		return d.amount / wortCorrection
	}

	return d.InBrix()
}
