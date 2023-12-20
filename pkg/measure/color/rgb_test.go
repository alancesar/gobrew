package color

import "testing"

func TestRGB_ToRGBA(t *testing.T) {
	tests := []struct {
		name  string
		rgb   RGB
		wantR uint32
		wantG uint32
		wantB uint32
		wantA uint32
	}{
		{
			name:  "Should parse #FFFFFF to 255, 255, 255, 255",
			rgb:   "#FFFFFF",
			wantR: 255,
			wantG: 255,
			wantB: 255,
			wantA: 255,
		},
		{
			name:  "Should parse #000000 to 0, 0, 0, 255",
			rgb:   "#000000",
			wantR: 0,
			wantG: 0,
			wantB: 0,
			wantA: 255,
		},
		{
			name:  "Should parse #0099FF to 0, 255, 255, 255",
			rgb:   "#0099FF",
			wantR: 0,
			wantG: 153,
			wantB: 255,
			wantA: 255,
		},
		{
			name:  "Should parse #F2AA58 to 242, 170, 88, 255",
			rgb:   "#F2AA58",
			wantR: 242,
			wantG: 170,
			wantB: 88,
			wantA: 255,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotR, gotG, gotB, gotA := tt.rgb.ToRGBA()
			if gotR != tt.wantR {
				t.Errorf("ToRGBA() got = %v, want %v", gotR, tt.wantR)
			}
			if gotG != tt.wantG {
				t.Errorf("ToRGBA() got1 = %v, want %v", gotG, tt.wantG)
			}
			if gotB != tt.wantB {
				t.Errorf("ToRGBA() got2 = %v, want %v", gotB, tt.wantB)
			}
			if gotA != tt.wantA {
				t.Errorf("ToRGBA() got3 = %v, want %v", gotA, tt.wantA)
			}
		})
	}
}
