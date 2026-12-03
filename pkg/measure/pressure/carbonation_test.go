package pressure

import (
	"testing"

	"gobrew/pkg/measure/temperature"
)

func TestVolumesOfCarbonation(t *testing.T) {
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
			if got := VolumesOfCarbonation(tt.args.pressure, tt.args.temperature); got != tt.want {
				t.Errorf("VolumesOfCarbonation() = %v, want %v", got, tt.want)
			}
		})
	}
}
