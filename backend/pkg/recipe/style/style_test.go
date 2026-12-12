package style_test

import (
	"testing"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/style"
)

func TestStyle_Check(t *testing.T) {
	t.Parallel()

	inside := style.Stats{
		OG: density.NewInSG(1.052), FG: density.NewInSG(1.012),
		Bitterness: 40, Color: color.NewInSRM(7), AlcoholByVolume: 0.053,
	}

	tests := []struct {
		name  string
		stats func(style.Stats) style.Stats
		want  style.Result
		in    bool
	}{
		{"inside", func(s style.Stats) style.Stats { return s }, style.Result{
			OG: style.Within, FG: style.Within, Bitterness: style.Within,
			Color: style.Within, AlcoholByVolume: style.Within,
		}, true},
		{"below", func(s style.Stats) style.Stats {
			s.OG, s.FG = density.NewInSG(1.040), density.NewInSG(1.005)
			s.Bitterness, s.Color, s.AlcoholByVolume = 20, color.NewInSRM(3), 0.04
			return s
		}, style.Result{
			OG: style.Below, FG: style.Below, Bitterness: style.Below,
			Color: style.Below, AlcoholByVolume: style.Below,
		}, false},
		{"above", func(s style.Stats) style.Stats {
			s.OG, s.FG = density.NewInSG(1.070), density.NewInSG(1.020)
			s.Bitterness, s.Color, s.AlcoholByVolume = 60, color.NewInSRM(15), 0.07
			return s
		}, style.Result{
			OG: style.Above, FG: style.Above, Bitterness: style.Above,
			Color: style.Above, AlcoholByVolume: style.Above,
		}, false},
		{"limits are inclusive", func(s style.Stats) style.Stats {
			s.OG, s.FG = density.NewInSG(1.060), density.NewInSG(1.010)
			s.Bitterness, s.Color, s.AlcoholByVolume = 30, color.NewInSRM(10), 0.062
			return s
		}, style.Result{
			OG: style.Within, FG: style.Within, Bitterness: style.Within,
			Color: style.Within, AlcoholByVolume: style.Within,
		}, true},
		{"float noise on the limit", func(s style.Stats) style.Stats {
			s.OG = density.NewInSG(1.0600000000001)
			return s
		}, style.Result{
			OG: style.Within, FG: style.Within, Bitterness: style.Within,
			Color: style.Within, AlcoholByVolume: style.Within,
		}, true},
		{"one statistic out", func(s style.Stats) style.Stats {
			s.Bitterness = 55
			return s
		}, style.Result{
			OG: style.Within, FG: style.Within, Bitterness: style.Above,
			Color: style.Within, AlcoholByVolume: style.Within,
		}, false},
		{"color in EBC", func(s style.Stats) style.Stats {
			s.Color = color.NewInEBC(13.79) // 7 SRM
			return s
		}, style.Result{
			OG: style.Within, FG: style.Within, Bitterness: style.Within,
			Color: style.Within, AlcoholByVolume: style.Within,
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := americanPaleAle().Check(tt.stats(inside))
			if got != tt.want {
				t.Errorf("Check() = %+v, want %+v", got, tt.want)
			}

			if got.InStyle() != tt.in {
				t.Errorf("InStyle() = %v, want %v", got.InStyle(), tt.in)
			}
		})
	}
}

func TestStyle_Check_undefinedRanges(t *testing.T) {
	t.Parallel()

	brett := style.Style{ID: "28A", Name: "Brett Beer", Category: "American Wild Ale"}
	got := brett.Check(style.Stats{
		OG: density.NewInSG(1.050), FG: density.NewInSG(1.010),
		Bitterness: 20, Color: color.NewInSRM(5), AlcoholByVolume: 0.05,
	})

	if got != (style.Result{}) {
		t.Errorf("Check() = %+v, want all Unknown", got)
	}

	if !got.InStyle() {
		t.Error("InStyle() = false, want true when no range is defined")
	}
}

// TestStyle_Check_doubleIPA uses 22A, whose IBU ceiling went from 120 in the
// 2015 guidelines to 100 in 2021.
func TestStyle_Check_doubleIPA(t *testing.T) {
	t.Parallel()

	dipa := style.Style{
		ID:              "22A",
		Name:            "Double IPA",
		Category:        "Strong American Ale",
		OG:              sg(1.065, 1.085),
		FG:              sg(1.008, 1.018),
		Bitterness:      &style.Range[float64]{Min: 60, Max: 100},
		Color:           &style.Range[color.Color]{Min: color.NewInSRM(6), Max: color.NewInSRM(14)},
		AlcoholByVolume: &style.Range[float64]{Min: 0.075, Max: 0.10},
	}
	got := dipa.Check(style.Stats{
		OG: density.NewInSG(1.075), FG: density.NewInSG(1.012),
		Bitterness: 110, Color: color.NewInSRM(8), AlcoholByVolume: 0.085,
	})

	if got.Bitterness != style.Above || got.InStyle() {
		t.Errorf("Check() = %+v, want bitterness above, not in style", got)
	}
}

func TestStyle_Check_partialRanges(t *testing.T) {
	t.Parallel()

	s := style.Style{OG: sg(1.040, 1.050)}
	got := s.Check(style.Stats{OG: density.NewInSG(1.060)})

	if got.OG != style.Above || got.FG != style.Unknown || got.InStyle() {
		t.Errorf("Check() = %+v, want OG above, rest unknown, not in style", got)
	}
}

func TestStyle_CheckCarbonation(t *testing.T) {
	t.Parallel()

	apa := americanPaleAle()

	tests := []struct {
		name    string
		style   style.Style
		volumes float64
		want    style.Verdict
	}{
		{"inside", apa, 2.40, style.Within},
		{"lower limit inclusive", apa, 2.2, style.Within},
		{"upper limit inclusive", apa, 2.7, style.Within},
		{"float noise on upper limit", apa, 2.7000000001, style.Within},
		{"below", apa, 2.1, style.Below},
		{"above", apa, 2.8, style.Above},
		{"undefined range", style.Style{ID: "28A"}, 2.5, style.Unknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.style.CheckCarbonation(tt.volumes); got != tt.want {
				t.Errorf("CheckCarbonation(%v) = %v, want %v", tt.volumes, got, tt.want)
			}
		})
	}
}

func TestVerdict_String(t *testing.T) {
	t.Parallel()

	for v, want := range map[style.Verdict]string{
		style.Unknown: "unknown", style.Below: "below",
		style.Within: "within", style.Above: "above",
	} {
		if v.String() != want {
			t.Errorf("Verdict(%d).String() = %q, want %q", v, v.String(), want)
		}
	}
}

func sg(a, b float64) *style.Range[density.Density] {
	return &style.Range[density.Density]{Min: density.NewInSG(a), Max: density.NewInSG(b)}
}

// americanPaleAle is 18B from the BJCP 2021 Style Guidelines.
func americanPaleAle() style.Style {
	return style.Style{
		ID:              "18B",
		Name:            "American Pale Ale",
		Category:        "Pale American Ale",
		OG:              sg(1.045, 1.060),
		FG:              sg(1.010, 1.015),
		Bitterness:      &style.Range[float64]{Min: 30, Max: 50},
		Color:           &style.Range[color.Color]{Min: color.NewInSRM(5), Max: color.NewInSRM(10)},
		AlcoholByVolume: &style.Range[float64]{Min: 0.045, Max: 0.062},
		Carbonation:     &style.Range[float64]{Min: 2.2, Max: 2.7},
	}
}
