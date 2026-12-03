package density

import "gobrew/pkg/numeric"

// RefractometerCorrection estimates the actual final gravity from refractometer
// readings. Alcohol skews refractometer readings once fermentation starts, so
// a raw final Brix reading overstates the gravity.
//
// og and fg are the original and final readings (any unit; they are converted
// to Brix). Both Brix readings are multiplied by wortCorrection; pass 1 to skip
// the wort correction. The result, in SG, is rounded to 3 decimal places.
//
// It uses Sean Terrill's cubic correction formula.
func RefractometerCorrection(og, fg Density, wortCorrection float64) Density {
	ob := og.InBrix() * wortCorrection
	fb := fg.InBrix() * wortCorrection

	correction := 1 -
		0.0044993*ob + 0.0117741*fb +
		0.000275806*ob*ob - 0.00127169*fb*fb -
		0.00000727999*ob*ob*ob + 0.0000632929*fb*fb*fb

	return NewInSG(numeric.Round(correction, sgPrecisionDecimalPlaces))
}
