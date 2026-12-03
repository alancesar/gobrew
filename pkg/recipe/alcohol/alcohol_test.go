package alcohol

import (
	"math"
	"reflect"
	"testing"

	"gobrew/pkg/measure/density"
)

func Test_CalculateStrength(t *testing.T) {
	type args struct {
		og density.Density
		fg density.Density
	}
	tests := []struct {
		name string
		args args
		want Strength
	}{
		{
			name: "Should calculate alcohol properly",
			args: args{
				og: density.NewInSG(1.042),
				fg: density.NewInSG(1.008),
			},
			want: Strength{
				AlcoholByVolume: 0.04480076975680501,
				// ABW = ABV * 0.789 / FG = 0.0448007698 * 0.789 / 1.008
				//     = 0.0353478073 / 1.008 = 0.0350672687
				AlcoholByWeight: 0.0350672687,
				Attenuation:     0.8095238095238095,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateStrength(tt.args.og, tt.args.fg)
			if !reflect.DeepEqual(got.AlcoholByVolume, tt.want.AlcoholByVolume) ||
				!reflect.DeepEqual(got.Attenuation, tt.want.Attenuation) ||
				math.Abs(got.AlcoholByWeight-tt.want.AlcoholByWeight) > 1e-9 {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}
