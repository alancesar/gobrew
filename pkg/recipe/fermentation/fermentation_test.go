package fermentation_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/fermentation"
)

const (
	day = 24 * time.Hour
)

func TestFit_ExactCurve(t *testing.T) {
	t.Parallel()

	// G(t) = 1.012 + 0.040 × e^(−0.6·t)
	exact := func(days float64) float64 { return 1.012 + 0.040*math.Exp(-0.6*days) }

	var readings []fermentation.Reading
	for _, d := range []float64{0, 0.75, 2, 3.2, 4} {
		readings = append(readings, at(time.Duration(d*float64(day)), exact(d)))
	}

	curve, err := fermentation.Fit(readings, density.NewInSG(1.012))
	if err != nil {
		t.Fatalf("Fit() error = %v", err)
	}

	for _, d := range []float64{0, 1, 5, 10} {
		got := curve.GravityAt(time.Duration(d * float64(day))).InSG()
		if math.Abs(got-exact(d)) > 1e-9 {
			t.Errorf("GravityAt(%v d) = %.6f, want %.6f", d, got, exact(d))
		}
	}

	// 0.040 × e^(−0.6·t) = 0.001 → t = ln 40 / 0.6 = 6.148 d
	got, ok := curve.TimeTo(density.NewInSG(1.013))
	want := math.Log(40) / 0.6
	if !ok || math.Abs(got.Hours()/24-want) > 1e-6 {
		t.Errorf("TimeTo(1.013) = %v, %v, want %.4f d", got, ok, want)
	}
}

// TestFit_Logbook uses the readings of the fermentation screen: OG 1.051,
// US-05 at 77 % apparent attenuation, refractometer readings already
// corrected.
func TestFit_Logbook(t *testing.T) {
	t.Parallel()

	pitch := time.Date(2026, 11, 28, 13, 40, 0, 0, time.UTC)
	reading := func(month time.Month, d, h, m int, sg float64) fermentation.Reading {
		return at(time.Date(2026, month, d, h, m, 0, 0, time.UTC).Sub(pitch), sg)
	}

	readings := []fermentation.Reading{
		reading(time.November, 28, 13, 40, 1.051),
		reading(time.November, 29, 8, 0, 1.034),
		reading(time.November, 30, 9, 15, 1.023),
		reading(time.December, 1, 7, 50, 1.017),
		reading(time.December, 2, 8, 30, 1.015),
		reading(time.December, 3, 8, 10, 1.014),
	}

	fg := density.NewInSG(1 + 0.051*(1-0.77)) // 1.0117

	curve, err := fermentation.Fit(readings, fg)
	if err != nil {
		t.Fatalf("Fit() error = %v", err)
	}

	if got := curve.FinalGravity().InSG(); got != fg.InSG() {
		t.Errorf("FinalGravity() = %v, want %v", got, fg.InSG())
	}

	// The curve passes close to the readings.
	for _, r := range readings {
		got := curve.GravityAt(r.Elapsed).InSG()
		if math.Abs(got-r.Gravity.InSG()) > 0.003 {
			t.Errorf("GravityAt(%v) = %.4f, reading %.4f", r.Elapsed, got, r.Gravity.InSG())
		}
	}

	// Projection: still falling at D7 (dry hop), between today's reading and
	// the FG.
	d7 := curve.GravityAt(7 * day).InSG()
	if d7 >= 1.014 || d7 <= fg.InSG() {
		t.Errorf("GravityAt(D7) = %.4f, want between %.4f and 1.014", d7, fg.InSG())
	}

	// One point above the FG after today's reading and before D7.
	last := readings[len(readings)-1].Elapsed
	done, ok := curve.TimeTo(density.NewInSG(fg.InSG() + 0.001))
	if !ok || done <= last || done >= 7*day {
		t.Errorf("TimeTo(FG + 0.001) = %v, %v, want between %v and 7 days", done, ok, last)
	}
}

func TestCurve_TimeTo(t *testing.T) {
	t.Parallel()

	curve, err := fermentation.Fit(
		[]fermentation.Reading{at(0, 1.050), at(2*day, 1.020)},
		density.NewInSG(1.010),
	)
	if err != nil {
		t.Fatalf("Fit() error = %v", err)
	}

	tests := []struct {
		name   string
		g      float64
		want   time.Duration
		wantOK bool
	}{
		{name: "above the start", g: 1.060, want: 0, wantOK: true},
		{name: "a reading", g: 1.020, want: 2 * day, wantOK: true},
		{name: "the final gravity", g: 1.010, want: 0, wantOK: false},
		{name: "below the final gravity", g: 1.005, want: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := curve.TimeTo(density.NewInSG(tt.g))
			if ok != tt.wantOK || (got-tt.want).Abs() > time.Second {
				t.Errorf("TimeTo(%v) = %v, %v, want %v, %v", tt.g, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestFit_Errors(t *testing.T) {
	t.Parallel()

	fg := density.NewInSG(1.010)

	tests := []struct {
		name     string
		readings []fermentation.Reading
		want     error
	}{
		{name: "none", readings: nil, want: fermentation.ErrNotEnoughReadings},
		{name: "one", readings: []fermentation.Reading{at(0, 1.050)}, want: fermentation.ErrNotEnoughReadings},
		{
			name:     "same time",
			readings: []fermentation.Reading{at(day, 1.050), at(day, 1.040)},
			want:     fermentation.ErrNotEnoughReadings,
		},
		{
			name:     "only one above the final gravity",
			readings: []fermentation.Reading{at(0, 1.050), at(day, 1.010), at(2*day, 1.008)},
			want:     fermentation.ErrNotEnoughReadings,
		},
		{
			name:     "flat",
			readings: []fermentation.Reading{at(0, 1.050), at(day, 1.050)},
			want:     fermentation.ErrNotFermenting,
		},
		{
			name:     "rising",
			readings: []fermentation.Reading{at(0, 1.040), at(day, 1.050)},
			want:     fermentation.ErrNotFermenting,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := fermentation.Fit(tt.readings, fg); !errors.Is(err, tt.want) {
				t.Errorf("Fit() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func at(d time.Duration, sg float64) fermentation.Reading {
	return fermentation.Reading{Elapsed: d, Gravity: density.NewInSG(sg)}
}
