package hop

import (
	"fmt"
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

// TestHops_ExpectedBitterness reproduces the worked example of Ray Daniels,
// "Designing Great Beers", chapter 9: an English bitter with a target OG of
// 1.040, boiled as 3 US gal and diluted to 5 US gal in the fermenter, so the
// kettle gravity is 1.040 × 5/3 → 1.0667 (C_gravity 1.0833), and 1.5 oz of
// 6.5% alpha acid hops boiled for 45 minutes. The book gets 36.4 IBU.
func TestHops_ExpectedBitterness(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method Method
		form   Form
		want   float64
	}{
		// 0.27 × 1.5 × 0.065 × 7489 / (5 × 1.0833) = 36.4, as in the book.
		{method: DanielsMethod, form: PelletHopForm, want: 36.4},
		// 0.22 × 1.5 × 0.065 × 7489 / (5 × 1.0833) = 29.7.
		{method: DanielsMethod, form: WholeHopForm, want: 29.7},
		// U(45) = 0.26903: 0.26903 × 1.5 × 0.065 × 7462 / (5 × 1.0833) = 36.1.
		{method: RagerMethod, form: PelletHopForm, want: 36.1},
		// BF 0.90635 × BTF 0.83470 / 4.15 × 146.04 mg/L = 26.6.
		{method: TinsethMethod, form: PelletHopForm, want: 26.6},
	}

	for _, tt := range tests {
		t.Run(string(tt.method)+"/"+string(tt.form), func(t *testing.T) {
			t.Parallel()

			h := Hops{{
				Quantity:    mass.New(1.5, mass.Ounce),
				Form:        tt.form,
				AlphaAcids:  0.065,
				Application: Application{Type: BoilApplication, Duration: 45},
			}}

			kettleGravity := density.NewInSG((0.040 * 5 / 3) + 1)

			got := total(t, h, BitternessRequest{
				WortGravity: kettleGravity,
				WortVolume:  volume.NewInUSGallon(3),
				BatchSize:   volume.NewInUSGallon(5),
				Method:      tt.method,
			})
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHops_ExpectedBitterness_UsesLargerFinalVolume checks Daniels' rule for
// V: the larger of the end-of-boil volume and the fermenter volume. Losing
// wort after the boil (5.5 gal in the kettle, 5 gal in the fermenter) must not
// raise the bitterness.
func TestHops_ExpectedBitterness_UsesLargerFinalVolume(t *testing.T) {
	t.Parallel()

	h := Hops{{
		Quantity:    mass.New(1, mass.Ounce),
		AlphaAcids:  0.1,
		Form:        WholeHopForm,
		Application: Application{Type: BoilApplication, Duration: 60},
	}}
	sg := density.NewInSG(1.050)

	for _, method := range []Method{DanielsMethod, RagerMethod, TinsethMethod, GaretzMethod} {
		t.Run(string(method), func(t *testing.T) {
			t.Parallel()

			withLosses := total(t, h, BitternessRequest{WortGravity: sg, WortVolume: volume.NewInUSGallon(5.5), BatchSize: volume.NewInUSGallon(5), Method: method})
			kettleOnly := total(t, h, BitternessRequest{WortGravity: sg, WortVolume: volume.NewInUSGallon(5.5), BatchSize: volume.NewInUSGallon(5.5), Method: method})

			if withLosses != kettleOnly {
				t.Errorf("IBU with post-boil losses = %v, want %v (kettle volume)", withLosses, kettleOnly)
			}
		})
	}

	// Daniels, whole hops, 60 min: 0.24 × 1 × 0.1 × 7489 / 5.5 = 32.7.
	if got := total(t, h, BitternessRequest{WortGravity: sg, WortVolume: volume.NewInUSGallon(5.5), BatchSize: volume.NewInUSGallon(5), Method: DanielsMethod}); !numeric.Compare(got, 32.7, 1) {
		t.Errorf("Daniels IBU = %v, want 32.7", got)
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

			got := total(t, h, BitternessRequest{
				WortGravity: density.NewInSG(1.0833),
				WortVolume:  volume.NewInUSGallon(3),
				BatchSize:   volume.NewInUSGallon(5),
				Method:      tt.method,
			})
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHops_ExpectedBitterness_DanielsUsesHopForm(t *testing.T) {
	t.Parallel()

	gallons := volume.NewInUSGallon(5)
	bitterness := func(t *testing.T, form Form) float64 {
		t.Helper()

		h := Hops{{
			Quantity:    mass.New(1, mass.Ounce),
			AlphaAcids:  0.1,
			Form:        form,
			Application: Application{Type: BoilApplication, Duration: 60},
		}}

		return total(t, h, BitternessRequest{WortGravity: density.NewInSG(1.050), WortVolume: gallons, BatchSize: gallons, Method: DanielsMethod})
	}

	// 60 minutes: 24% utilization for whole hops and 30% for pellets.
	// IBU = U × 1 oz × 0.1 × 7489 / 5 gal.
	if got, want := bitterness(t, WholeHopForm), 35.9; !numeric.Compare(got, want, 1) {
		t.Errorf("whole hops IBU = %v, want %v", got, want)
	}

	if got, want := bitterness(t, PelletHopForm), 44.9; !numeric.Compare(got, want, 1) {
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

	for _, method := range []Method{RagerMethod, DanielsMethod, GaretzMethod} {
		t.Run(string(method), func(t *testing.T) {
			t.Parallel()

			// Below 1.050 the gravity adjustment is 0, so a lighter wort must
			// not yield more bitterness than a 1.050 one.
			light := total(t, h, BitternessRequest{WortGravity: density.NewInSG(1.030), WortVolume: gallons, BatchSize: gallons, Method: method})
			cutoff := total(t, h, BitternessRequest{WortGravity: density.NewInSG(cutoffGravity), WortVolume: gallons, BatchSize: gallons, Method: method})

			if light != cutoff {
				t.Errorf("IBU at 1.030 = %v, want %v (same as at %v)", light, cutoff, cutoffGravity)
			}
		})
	}
}

// TestHops_ExpectedBitterness_FullBoil covers the reference example of
// the README: 1 oz of 5% alpha acid hops boiled 60 minutes in a full boil
// ending at 5 US gal. Following Daniels, the boil gravity of a full boil is
// the original gravity itself (OG 1.080 → C_gravity 1.15); the pre-boil
// volume plays no part.
func TestHops_ExpectedBitterness_FullBoil(t *testing.T) {
	t.Parallel()

	tests := []struct {
		og     float64
		method Method
		form   Form
		want   float64
	}{
		{og: 1.050, method: TinsethMethod, form: WholeHopForm, want: 17.3},
		{og: 1.050, method: RagerMethod, form: WholeHopForm, want: 23.0},
		{og: 1.050, method: DanielsMethod, form: WholeHopForm, want: 18.0},
		{og: 1.050, method: DanielsMethod, form: PelletHopForm, want: 22.5},
		{og: 1.080, method: TinsethMethod, form: WholeHopForm, want: 13.2},
		// 0.30820 × 1 × 0.05 × 7462 / (5 × 1.15) = 20.0.
		{og: 1.080, method: RagerMethod, form: WholeHopForm, want: 20.0},
		// 0.24 × 1 × 0.05 × 7489 / (5 × 1.15) = 15.6.
		{og: 1.080, method: DanielsMethod, form: WholeHopForm, want: 15.6},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v/%s/%s", tt.og, tt.method, tt.form), func(t *testing.T) {
			t.Parallel()

			h := Hops{{
				Quantity:    mass.New(1, mass.Ounce),
				AlphaAcids:  0.05,
				Form:        tt.form,
				Application: Application{Type: BoilApplication, Duration: 60},
			}}
			gallons := volume.NewInUSGallon(5)

			got := total(t, h, BitternessRequest{WortGravity: density.NewInSG(tt.og), WortVolume: gallons, BatchSize: gallons, Method: tt.method})
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("ExpectedBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}

// total returns the total bitterness of h for r, failing the test on error.
func total(t *testing.T, h Hops, r BitternessRequest) float64 {
	t.Helper()

	got, err := h.ExpectedBitterness(r)
	if err != nil {
		t.Fatalf("ExpectedBitterness() error = %v", err)
	}

	return got.Total()
}
