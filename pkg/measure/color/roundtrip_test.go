package color

import (
	stdcolor "image/color"
	"math"
	"testing"
)

func TestColor_RGBA_ImageColorContract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		color Color
		want  stdcolor.NRGBA
	}{
		{
			name:  "Should convert 1 SRM (#FFE699) to opaque NRGBA",
			color: NewInSRM(1),
			want:  stdcolor.NRGBA{R: 255, G: 230, B: 153, A: 255},
		},
		{
			name:  "Should convert 24 SRM (#821E00) to opaque NRGBA",
			color: NewInSRM(24),
			want:  stdcolor.NRGBA{R: 130, G: 30, B: 0, A: 255},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var c stdcolor.Color = tt.color
			if got := stdcolor.NRGBAModel.Convert(c); got != tt.want {
				t.Errorf("NRGBAModel.Convert() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_RGB8(t *testing.T) {
	t.Parallel()

	r, g, b := NewInSRM(24).RGB8()
	if r != 130 || g != 30 || b != 0 {
		t.Errorf("RGB8() = %v, %v, %v, want 130, 30, 0", r, g, b)
	}
}

func TestColor_UnitConversion_RoundTrip(t *testing.T) {
	t.Parallel()

	const epsilon = 1e-9

	for _, srm := range []float64{1, 10, 24, 40} {
		if got := NewInEBC(NewInSRM(srm).InEBC()).InSRM(); math.Abs(got-srm) > epsilon {
			t.Errorf("SRM %v -> EBC -> SRM = %v", srm, got)
		}
	}

	for _, ebc := range []float64{2, 20, 50, 100} {
		if got := NewInLovibond(NewInEBC(ebc).InLovibond()).InEBC(); math.Abs(got-ebc) > epsilon {
			t.Errorf("EBC %v -> °L -> EBC = %v", ebc, got)
		}
	}
}
