package hop

import (
	"slices"
	"testing"
)

func TestHops_OfApplication(t *testing.T) {
	t.Parallel()

	boil := func(minutes int) Hop {
		return Hop{Application: Application{Type: BoilApplication, Duration: minutes}}
	}
	dry := func(days int) Hop {
		return Hop{Application: Application{Type: DryHoppingApplication, Duration: days}}
	}

	tests := []struct {
		name      string
		hops      Hops
		stopAfter int
		want      []Hop
	}{
		{
			name: "Should preserve the order of the matching additions",
			hops: Hops{boil(60), dry(3), boil(30), boil(5)},
			want: []Hop{boil(60), boil(30), boil(5)},
		},
		{
			name: "Should yield nothing when no addition matches",
			hops: Hops{dry(3), dry(5)},
			want: nil,
		},
		{
			name: "Should yield nothing for empty hops",
			hops: nil,
			want: nil,
		},
		{
			name:      "Should stop iterating when the loop breaks",
			hops:      Hops{boil(60), boil(30), boil(5)},
			stopAfter: 2,
			want:      []Hop{boil(60), boil(30)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got []Hop

			for addition := range tt.hops.OfApplication(BoilApplication) {
				got = append(got, addition)

				if tt.stopAfter > 0 && len(got) == tt.stopAfter {
					break
				}
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("OfApplication() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHops_Filter(t *testing.T) {
	t.Parallel()

	h := Hops{
		{Application: Application{Type: DryHoppingApplication}},
		{Application: Application{Type: BoilApplication, Duration: 60}},
	}

	tests := []struct {
		name            string
		applicationType ApplicationType
		wantNil         bool
		wantLen         int
	}{
		{name: "Should return the matching additions", applicationType: BoilApplication, wantLen: 1},
		{name: "Should return nil when nothing matches", applicationType: "whirlpool", wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := h.Filter(tt.applicationType)
			if (got == nil) != tt.wantNil || len(got) != tt.wantLen {
				t.Errorf("Filter() = %v, want nil=%v len=%d", got, tt.wantNil, tt.wantLen)
			}
		})
	}
}

func BenchmarkHops_OfApplication(b *testing.B) {
	h := Hops{
		{Application: Application{Type: BoilApplication, Duration: 60}},
		{Application: Application{Type: DryHoppingApplication, Duration: 3}},
		{Application: Application{Type: BoilApplication, Duration: 15}},
	}

	b.Run("Filter", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			for range h.Filter(BoilApplication) {
			}
		}
	})

	b.Run("OfApplication", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			for range h.OfApplication(BoilApplication) {
			}
		}
	})
}
