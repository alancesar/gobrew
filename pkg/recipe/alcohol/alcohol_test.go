package alcohol

import (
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
				AlcoholByWeight: 0.03584061580544401,
				Attenuation:     0.8095238095238095,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateStrength(tt.args.og, tt.args.fg); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}
