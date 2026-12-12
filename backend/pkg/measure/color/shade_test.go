package color

import (
	"fmt"
	"math"
	"testing"
)

func TestColor_RGB8_Interpolation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		srm                 float64
		wantR, wantG, wantB uint8
	}{
		{
			// halfway between #FFE699 (255, 230, 153) and #FFD878 (255, 216, 120)
			name: "Should blend 1.5 SRM halfway between 1 and 2 SRM",
			srm:  1.5, wantR: 255, wantG: 223, wantB: 137,
		},
		{
			// a quarter of the way from #FBB123 (251, 177, 35) to #F8A600 (248, 166, 0)
			name: "Should blend 5.25 SRM a quarter of the way from 5 to 6 SRM",
			srm:  5.25, wantR: 250, wantG: 174, wantB: 26,
		},
		{
			// halfway between #3A070B (58, 7, 11) and #36080A (54, 8, 10)
			name: "Should blend 39.5 SRM halfway between 39 and 40 SRM",
			srm:  39.5, wantR: 56, wantG: 8, wantB: 11,
		},
		{
			name: "Should clamp a NaN SRM to the palest shade",
			srm:  math.NaN(), wantR: 255, wantG: 230, wantB: 153,
		},
		{
			name: "Should clamp -Inf SRM to the palest shade",
			srm:  math.Inf(-1), wantR: 255, wantG: 230, wantB: 153,
		},
		{
			name: "Should clamp +Inf SRM to the darkest shade",
			srm:  math.Inf(1), wantR: 54, wantG: 8, wantB: 10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, g, b := NewInSRM(tt.srm).RGB8()
			if r != tt.wantR || g != tt.wantG || b != tt.wantB {
				t.Errorf("RGB8() = %v, %v, %v, want %v, %v, %v", r, g, b, tt.wantR, tt.wantG, tt.wantB)
			}
		})
	}
}

func TestColor_RGBA_Interpolation(t *testing.T) {
	t.Parallel()

	// 1.5 SRM is (255, 223, 136.5) on the 8-bit scale. RGBA keeps the half
	// step at 16 bits (136.5 × 0x101 = 35080.5 → 35081) instead of rounding
	// to 8 bits first (137 × 0x101 = 35209).
	r, g, b, a := NewInSRM(1.5).RGBA()
	if r != 65535 || g != 57311 || b != 35081 || a != 0xffff {
		t.Errorf("RGBA() = %v, %v, %v, %v, want 65535, 57311, 35081, 65535", r, g, b, a)
	}
}

func TestColor_RGB8_IntegerSRMMatchesTable(t *testing.T) {
	t.Parallel()

	for srm := minSRMValue; srm <= maxSRMValue; srm++ {
		t.Run(fmt.Sprintf("Should return the table entry for %d SRM", srm), func(t *testing.T) {
			t.Parallel()

			wantR, wantG, wantB := srmToRGB[srm].RGB8()
			if r, g, b := NewInSRM(float64(srm)).RGB8(); r != wantR || g != wantG || b != wantB {
				t.Errorf("RGB8() = %v, %v, %v, want %v, %v, %v", r, g, b, wantR, wantG, wantB)
			}
		})
	}
}

func TestColor_Hex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		c    Color
		want string
	}{
		{name: "integer SRM matches table", c: NewInSRM(8), want: "#EA8F00"},
		{name: "interpolated SRM", c: NewInSRM(1.5), want: "#FFDF89"},
		{name: "EBC converts to same shade", c: NewInEBC(5 * ebcPerSRM), want: "#FBB123"},
		{name: "clamps below min SRM", c: NewInSRM(0), want: "#FFE699"},
		{name: "clamps above max SRM", c: NewInSRM(50), want: "#36080A"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.c.Hex(); got != tt.want {
				t.Errorf("Hex() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColor_RGB8_ChangesSmoothly(t *testing.T) {
	t.Parallel()

	// Table neighbors differ by up to 35 per channel. Stepping 0.01 SRM, no
	// channel may move by more than 1, which a stepped lookup would violate.
	const step = 0.01

	pr, pg, pb := NewInSRM(minSRMValue).RGB8()
	for i := 1; float64(minSRMValue)+float64(i)*step <= maxSRMValue; i++ {
		srm := float64(minSRMValue) + float64(i)*step

		r, g, b := NewInSRM(srm).RGB8()
		if d := max(absDiff(r, pr), absDiff(g, pg), absDiff(b, pb)); d > 1 {
			t.Fatalf("RGB8() jumped by %d at %.2f SRM: (%d, %d, %d) -> (%d, %d, %d)", d, srm, pr, pg, pb, r, g, b)
		}

		pr, pg, pb = r, g, b
	}
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}

	return b - a
}
