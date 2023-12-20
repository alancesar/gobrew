package density

import (
	"reflect"
	"testing"
)

func TestRefractometerCorrection(t *testing.T) {
	type args struct {
		og         Density
		fg         Density
		correction float64
	}
	tests := []struct {
		name string
		args args
		want Density
	}{
		{
			name: "Should calculate refractometer correction",
			args: args{
				og:         NewInSG(1.053),
				fg:         NewInBrix(8),
				correction: 1,
			},
			want: NewInSG(1.017),
		},
		{
			name: "Should calculate refractometer correction using Brix",
			args: args{
				og:         NewInBrix(12),
				fg:         NewInBrix(8),
				correction: 1.04,
			},
			want: NewInSG(1.019),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RefractometerCorrection(tt.args.og, tt.args.fg, tt.args.correction); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RefractometerCorrection() = %v, want %v", got, tt.want)
			}
		})
	}
}
