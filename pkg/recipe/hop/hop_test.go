package hop

import (
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
)

func TestHops_ExpectedBitterness(t *testing.T) {
	type args struct {
		method Method
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "Should calculate bitterness properly for Daniels method",
			args: args{
				method: DanielsMethod,
			},
			want: 30,
		},
		{
			name: "Should calculate bitterness properly for Rager method",
			args: args{
				method: RagerMethod,
			},
			want: 36,
		},
		{
			name: "Should calculate bitterness properly for Tinseth method",
			args: args{
				method: TinsethMethod,
			},
			want: 34,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Hops{
				{
					Quantity:   mass.New(1.5, mass.Ounce),
					Form:       PelletHopForm,
					AlphaAcids: 0.065,
					Application: Application{
						Type:     BoilApplication,
						Duration: 45,
					},
				},
			}

			wortGravity := density.NewInSG(1.040)
			wortVolume := volume.NewInUSGallon(3)
			batchSize := volume.NewInUSGallon(5)

			if got := h.ExpectedBitterness(wortGravity, wortVolume, batchSize, tt.args.method); got != tt.want {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHops_ExpectedBitterness_LowGravityHasNoAdjustment(t *testing.T) {
	t.Parallel()

	h := Hops{{
		Quantity:    mass.New(1, mass.Ounce),
		AlphaAcids:  0.1,
		Application: Application{Type: BoilApplication, Duration: 60},
	}}
	gallons := volume.NewInUSGallon(5)

	for _, method := range []Method{RagerMethod, DanielsMethod} {
		t.Run(string(method), func(t *testing.T) {
			t.Parallel()

			// Below 1.050 the gravity adjustment is 0, so a lighter wort must
			// not yield more bitterness than a 1.050 one.
			light := h.ExpectedBitterness(density.NewInSG(1.030), gallons, gallons, method)
			cutoff := h.ExpectedBitterness(density.NewInSG(cutoffGravity), gallons, gallons, method)

			if light != cutoff {
				t.Errorf("IBU at 1.030 = %v, want %v (same as at %v)", light, cutoff, cutoffGravity)
			}
		})
	}
}
