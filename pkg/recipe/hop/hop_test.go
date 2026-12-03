package hop

import (
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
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
			want: 39.4,
		},
		{
			name: "Should calculate bitterness properly for Rager method",
			args: args{
				method: RagerMethod,
			},
			want: 39.1,
		},
		{
			name: "Should calculate bitterness properly for Tinseth method",
			args: args{
				method: TinsethMethod,
			},
			want: 33.8,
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

			// 3 US gal at the end of the boil, topped up to 5 US gal.
			wortGravity := density.NewInSG(1.040)
			batchSize := volume.NewInUSGallon(5)

			got := h.ExpectedBitterness(wortGravity, batchSize, tt.args.method)
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHops_ExpectedBitterness_TopUp boils 3 US gal, ending at 1.0833, and tops
// up to 5 US gal. The end-of-boil gravity must be used as the boil gravity
// as is, not scaled by the 5/3 dilution ratio.
func TestHops_ExpectedBitterness_TopUp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method Method
		form   Form
		want   float64
	}{
		{method: RagerMethod, form: WholeHopForm, want: 39.4},
		{method: DanielsMethod, form: WholeHopForm, want: 30.8},
		{method: DanielsMethod, form: PelletHopForm, want: 38.5},
		{method: TinsethMethod, form: WholeHopForm, want: 25.6},
	}

	for _, tt := range tests {
		t.Run(string(tt.method)+"/"+string(tt.form), func(t *testing.T) {
			t.Parallel()

			h := Hops{{
				Quantity:    mass.New(1, mass.Ounce),
				AlphaAcids:  0.1,
				Form:        tt.form,
				Application: Application{Type: BoilApplication, Duration: 60},
			}}

			got := h.ExpectedBitterness(density.NewInSG(1.0833), volume.NewInUSGallon(5), tt.method)
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHops_ExpectedBitterness_DanielsUsesHopForm(t *testing.T) {
	t.Parallel()

	gallons := volume.NewInUSGallon(5)
	bitterness := func(form Form) float64 {
		h := Hops{{
			Quantity:    mass.New(1, mass.Ounce),
			AlphaAcids:  0.1,
			Form:        form,
			Application: Application{Type: BoilApplication, Duration: 60},
		}}

		return h.ExpectedBitterness(density.NewInSG(1.050), gallons, DanielsMethod)
	}

	// 60 minutes: 24% utilization for whole hops and 30% for pellets.
	// IBU = U × 1 oz × 0.1 × 7489 / 5 gal.
	if got, want := bitterness(WholeHopForm), 35.9; !numeric.Compare(got, want, 1) {
		t.Errorf("whole hops IBU = %v, want %v", got, want)
	}

	if got, want := bitterness(PelletHopForm), 44.9; !numeric.Compare(got, want, 1) {
		t.Errorf("pellet hops IBU = %v, want %v", got, want)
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
			light := h.ExpectedBitterness(density.NewInSG(1.030), gallons, method)
			cutoff := h.ExpectedBitterness(density.NewInSG(cutoffGravity), gallons, method)

			if light != cutoff {
				t.Errorf("IBU at 1.030 = %v, want %v (same as at %v)", light, cutoff, cutoffGravity)
			}
		})
	}
}
