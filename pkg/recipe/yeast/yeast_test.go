package yeast_test

import (
	"testing"

	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/numeric"
	"gobrew/pkg/recipe/yeast"
)

func safale05() yeast.Yeast {
	return yeast.Yeast{
		Laboratory:   "Fermentis",
		Product:      "US-05",
		Name:         "SafAle American Ale",
		Form:         yeast.DryForm,
		Attenuation:  yeast.AttenuationRange{Min: 0.78, Max: 0.82},
		Temperature:  yeast.TemperatureRange{Min: temperature.NewInCelsius(18), Max: temperature.NewInCelsius(22)},
		Flocculation: yeast.MediumFlocculation,
	}
}

func TestYeast_ExpectedAttenuation(t *testing.T) {
	t.Parallel()

	if got := safale05().ExpectedAttenuation(); !numeric.Compare(got, 0.80, 9) {
		t.Errorf("ExpectedAttenuation() = %v, want 0.80", got)
	}
}

func TestYeast_InTemperatureRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		temp temperature.Temperature
		want bool
	}{
		{"inside", temperature.NewInCelsius(20), true},
		{"lower limit", temperature.NewInCelsius(18), true},
		{"upper limit", temperature.NewInCelsius(22), true},
		{"too cold", temperature.NewInCelsius(15), false},
		{"too hot", temperature.NewInCelsius(25), false},
		{"fahrenheit inside", temperature.NewInFahrenheit(68), true},
		{"fahrenheit too hot", temperature.NewInFahrenheit(80), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := safale05().InTemperatureRange(tt.temp); got != tt.want {
				t.Errorf("InTemperatureRange(%v) = %v, want %v", tt.temp, got, tt.want)
			}
		})
	}
}
