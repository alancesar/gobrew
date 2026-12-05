package system

import (
	"errors"
	"testing"

	"gobrew/pkg/measure/length"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

func TestSystem_Units(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		system System
		want   Units
	}{
		{
			name:   "Metric",
			system: Metric,
			want: Units{
				Volume: volume.Liter, SmallVolume: volume.Milliliter,
				Mass: mass.Kilogram, SmallMass: mass.Gram,
				Temperature: temperature.Celsius, Pressure: pressure.Bar,
				Elevation: length.Meter,
			},
		},
		{
			name:   "US",
			system: US,
			want: Units{
				Volume: volume.USGallon, SmallVolume: volume.USOunce,
				Mass: mass.Pound, SmallMass: mass.Ounce,
				Temperature: temperature.Fahrenheit, Pressure: pressure.PSI,
				Elevation: length.Foot,
			},
		},
		{
			name:   "Unknown falls back to metric",
			system: System(99),
			want:   Metric.Units(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.system.Units(); got != tt.want {
				t.Errorf("Units() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	for _, sys := range []System{Metric, US} {
		got, err := Parse(sys.String())
		if err != nil || got != sys {
			t.Errorf("Parse(%q) = %v, %v; want %v, nil", sys.String(), got, err, sys)
		}
	}

	for _, s := range []string{"", "imperial", "US", "Metric"} {
		if _, err := Parse(s); !errors.Is(err, ErrUnknownSystem) {
			t.Errorf("Parse(%q) error = %v, want ErrUnknownSystem", s, err)
		}
	}
}

func TestUnits_Display(t *testing.T) {
	t.Parallel()

	u := US.Units()
	if got := volume.NewInLiter(18.927).To(u.Volume).Amount(); got < 4.99 || got > 5.01 {
		t.Errorf("18.927l in US = %v, want ~5gal", got)
	}
	if got := temperature.NewInCelsius(20).To(u.Temperature).String(); got != "68°F" {
		t.Errorf("20°C in US = %q, want 68°F", got)
	}
}
