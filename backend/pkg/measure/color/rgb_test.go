package color

import (
	"fmt"
	"testing"
)

func TestSRMToRGB_DefinesEverySRM(t *testing.T) {
	t.Parallel()

	for srm := minSRMValue; srm <= maxSRMValue; srm++ {
		t.Run(fmt.Sprintf("Should define a shade for %d SRM", srm), func(t *testing.T) {
			t.Parallel()

			if srmToRGB[srm] == "" {
				t.Errorf("srmToRGB[%d] is empty, want a hex color", srm)
			}
		})
	}
}

func TestRGB_RGB8(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		rgb   RGB
		wantR uint8
		wantG uint8
		wantB uint8
	}{
		{name: "Should parse #FFFFFF to 255, 255, 255", rgb: "#FFFFFF", wantR: 255, wantG: 255, wantB: 255},
		{name: "Should parse #000000 to 0, 0, 0", rgb: "#000000", wantR: 0, wantG: 0, wantB: 0},
		{name: "Should parse #0099FF to 0, 153, 255", rgb: "#0099FF", wantR: 0, wantG: 153, wantB: 255},
		{name: "Should parse #F2AA58 to 242, 170, 88", rgb: "#F2AA58", wantR: 242, wantG: 170, wantB: 88},
		{name: "Should return zeros for a malformed value", rgb: "FFE699", wantR: 0, wantG: 0, wantB: 0},
		{name: "Should return zeros for non-hex digits", rgb: "#GGGGGG", wantR: 0, wantG: 0, wantB: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotR, gotG, gotB := tt.rgb.RGB8()
			if gotR != tt.wantR || gotG != tt.wantG || gotB != tt.wantB {
				t.Errorf("RGB8() = %v, %v, %v, want %v, %v, %v", gotR, gotG, gotB, tt.wantR, tt.wantG, tt.wantB)
			}
		})
	}
}
