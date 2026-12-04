package color_test

import (
	"fmt"
	stdcolor "image/color"

	"gobrew/pkg/measure/color"
)

// A Color implements [image/color.Color], so the standard library can convert
// it to any color model. Fractional SRM values blend the two nearest shades.
func ExampleColor_RGBA() {
	beer := color.NewInSRM(1.5)

	fmt.Println(stdcolor.NRGBAModel.Convert(beer))
	// Output: {255 223 137 255}
}
