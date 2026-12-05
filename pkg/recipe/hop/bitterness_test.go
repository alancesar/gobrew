package hop

import (
	"errors"
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func TestHops_ExpectedBitterness_HallSampleBeer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		method           Method
		hopConcentration bool
		wantAdditions    []float64
		wantTotal        float64
	}{
		{
			// Hall gives 35.97 / 8.71 / 2.86 (47.54): he rounds U per step.
			name:          "tinseth",
			method:        TinsethMethod,
			wantAdditions: []float64{35.97, 8.71, 2.87, 0},
			wantTotal:     47.55,
		},
		{
			// 0.24 × 5 × 0.051 × 7489 / (11.5 × 1.035) = 38.51, and so on.
			name:          "daniels",
			method:        DanielsMethod,
			wantAdditions: []float64{38.51, 9.63, 3.21, 0},
			wantTotal:     51.34,
		},
		{
			// HCF solved from the total (book, table 9.5): a full boil gives
			// HCF = IBU / 260 + 1 → 1.1689. Hall applies the factor per
			// addition, with each addition's own IBU, and gets 46.51.
			name:             "daniels with hop concentration",
			method:           DanielsMethod,
			hopConcentration: true,
			wantAdditions:    []float64{32.94, 8.24, 2.75, 0},
			wantTotal:        43.92,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h, r := hallSampleBeer()
			r.Method = tt.method
			r.HopConcentration = tt.hopConcentration

			got, err := h.ExpectedBitterness(r)
			if err != nil {
				t.Fatalf("ExpectedBitterness() error = %v", err)
			}

			assertBitterness(t, got, tt.wantAdditions, tt.wantTotal)
		})
	}
}

// TestHops_ExpectedBitterness_PalmerExample reproduces the worked example of
// John Palmer, "How to Brew", section 5.5 "Hop Bittering Calculations": 3 US
// gal boiled at 1.080 and topped up to 5 US gal, with 1.5 oz Perle at 6.4%
// for 60 minutes and 1 oz Liberty at 4.6% for 15 minutes. Palmer rounds to
// 25 + 6 = 31 IBU. Palmer's 1.080 is the gravity at the start of the boil and
// his example ignores evaporation, so the test passes it as the end-of-boil
// WortGravity unchanged.
func TestHops_ExpectedBitterness_PalmerExample(t *testing.T) {
	t.Parallel()

	h := Hops{
		{
			Quantity:    mass.New(1.5, mass.Ounce),
			AlphaAcids:  0.064,
			Form:        WholeHopForm,
			Application: Application{Type: BoilApplication, Duration: 60},
		},
		{
			Quantity:    mass.New(1, mass.Ounce),
			AlphaAcids:  0.046,
			Form:        WholeHopForm,
			Application: Application{Type: BoilApplication, Duration: 15},
		},
	}

	got, err := h.ExpectedBitterness(BitternessRequest{
		WortGravity: density.NewInSG(1.080),
		WortVolume:  volume.NewInUSGallon(3),
		BatchSize:   volume.NewInUSGallon(5),
		Method:      TinsethMethod,
	})
	if err != nil {
		t.Fatalf("ExpectedBitterness() error = %v", err)
	}

	if !numeric.Compare(got.Total(), 31.35, 2) {
		t.Errorf("Total = %v, want 31.35", got.Total())
	}

	if !numeric.Compare(got.Additions[0], 25, 0) || !numeric.Compare(got.Additions[1], 6, 0) {
		t.Errorf("Additions = %v, want about 25 and 6", got.Additions)
	}
}

// TestHops_ExpectedBitterness_AdditionsAlignedWithHops checks, for every method,
// that Additions is aligned with the hops (0 for dry hops), including the
// methods whose hopping rate factor comes from the total.
func TestHops_ExpectedBitterness_AdditionsAlignedWithHops(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method           Method
		hopConcentration bool
	}{
		{method: TinsethMethod},
		{method: RagerMethod},
		{method: DanielsMethod},
		{method: DanielsMethod, hopConcentration: true},
		{method: GaretzMethod},
	}

	for _, tt := range tests {
		name := string(tt.method)
		if tt.hopConcentration {
			name += "/hop concentration"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h, r := hallSampleBeer()
			r.Method = tt.method
			r.HopConcentration = tt.hopConcentration
			r.WortVolume = volume.NewInUSGallon(6) // concentrated boil

			got, err := h.ExpectedBitterness(r)
			if err != nil {
				t.Fatalf("ExpectedBitterness() error = %v", err)
			}

			if len(got.Additions) != len(h) {
				t.Fatalf("len(Additions) = %d, want %d", len(got.Additions), len(h))
			}

			if got.Additions[3] != 0 {
				t.Errorf("dry hop addition = %v, want 0", got.Additions[3])
			}
		})
	}
}

// TestHops_ExpectedBitterness_HopConcentrationOnlyForDaniels checks that the
// hop concentration option changes Daniels only, and lowers it.
func TestHops_ExpectedBitterness_HopConcentrationOnlyForDaniels(t *testing.T) {
	t.Parallel()

	for _, method := range []Method{TinsethMethod, RagerMethod, DanielsMethod, GaretzMethod} {
		t.Run(string(method), func(t *testing.T) {
			t.Parallel()

			h, r := hallSampleBeer()
			r.Method = method
			without := total(t, h, r)

			r.HopConcentration = true
			with := total(t, h, r)

			if method == DanielsMethod {
				if with >= without {
					t.Errorf("IBU with hop concentration = %v, want below %v", with, without)
				}

				return
			}

			if with != without {
				t.Errorf("IBU with hop concentration = %v, want %v (unchanged)", with, without)
			}
		})
	}
}

func TestHops_ExpectedBitterness_UnknownMethod(t *testing.T) {
	t.Parallel()

	h, r := hallSampleBeer()
	r.Method = "mosher"

	got, err := h.ExpectedBitterness(r)
	if !errors.Is(err, ErrUnknownMethod) {
		t.Errorf("ExpectedBitterness() error = %v, want %v", err, ErrUnknownMethod)
	}

	if got.Additions != nil || got.Total() != 0 {
		t.Errorf("ExpectedBitterness() = %+v, want zero value", got)
	}
}

func TestParseMethod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    Method
		wantErr error
	}{
		{input: "tinseth", want: TinsethMethod},
		{input: "rager", want: RagerMethod},
		{input: "daniels", want: DanielsMethod},
		{input: "garetz", want: GaretzMethod},
		{input: "Tinseth", wantErr: ErrUnknownMethod},
		{input: "", wantErr: ErrUnknownMethod},
		{input: "mosher", wantErr: ErrUnknownMethod},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := ParseMethod(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseMethod(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParseMethod(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// assertBitterness compares got with the wanted additions and total, to two
// decimal places.
func assertBitterness(t *testing.T, got Bitterness, wantAdditions []float64, wantTotal float64) {
	t.Helper()

	if len(got.Additions) != len(wantAdditions) {
		t.Fatalf("Additions = %v, want %v", got.Additions, wantAdditions)
	}

	for i, want := range wantAdditions {
		if !numeric.Compare(got.Additions[i], want, 2) {
			t.Errorf("Additions[%d] = %v, want %v", i, got.Additions[i], want)
		}
	}

	if !numeric.Compare(got.Total(), wantTotal, 2) {
		t.Errorf("Total = %v, want %v", got.Total(), wantTotal)
	}
}

// hallSampleBeer is the measured reference case of Michael L. Hall, "What's
// Your IBU" (Zymurgy, special issue 1997): an 11.5 US gal full boil at a
// boil gravity of 1.057 with East Kent Goldings plugs at 5.1% alpha acids,
// 5 oz at 60 minutes, 2 oz at 20 and 2 oz at 5, plus dry hops. Siebel
// measured 45.5 IBU. Plugs are compressed whole hops, so they use the whole
// hop form.
func hallSampleBeer() (Hops, BitternessRequest) {
	plug := func(ounces float64, application Application) Hop {
		return Hop{
			Quantity:    mass.New(ounces, mass.Ounce),
			AlphaAcids:  0.051,
			Form:        WholeHopForm,
			Application: application,
		}
	}
	gallons := volume.NewInUSGallon(11.5)

	return Hops{
		plug(5, Application{Type: BoilApplication, Duration: 60}),
		plug(2, Application{Type: BoilApplication, Duration: 20}),
		plug(2, Application{Type: BoilApplication, Duration: 5}),
		plug(1, Application{Type: DryHoppingApplication, Duration: 7}),
	}, BitternessRequest{
		WortGravity: density.NewInSG(1.057),
		WortVolume:  gallons,
		BatchSize:   gallons,
	}
}
