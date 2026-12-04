package pressure

import (
	"testing"

	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/numeric"
)

func TestVolumesOfCarbonationAtElevation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		elevation float64
		want      float64
	}{
		{name: "Should match sea level at 0 m", elevation: 0, want: 2.6178265248435264},
		{name: "Should carbonate less at 1600 m", elevation: 1600, want: 2.382},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := VolumesOfCarbonationAtElevation(NewInPSI(14.0), temperature.NewInCelsius(5), tt.elevation)
			if !numeric.Compare(got, tt.want, 3) {
				t.Errorf("VolumesOfCarbonationAtElevation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVolumesOfCarbonation(t *testing.T) {
	t.Parallel()

	type args struct {
		pressure    Pressure
		temperature temperature.Temperature
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "Should calculate volumes of carbonation",
			args: args{
				pressure:    NewInPSI(14.0),
				temperature: temperature.NewInCelsius(5),
			},
			want: 2.6178265248435264,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := VolumesOfCarbonation(tt.args.pressure, tt.args.temperature); got != tt.want {
				t.Errorf("VolumesOfCarbonation() = %v, want %v", got, tt.want)
			}
		})
	}
}
