package temperature

import "testing"

func TestTemperature_To(t *testing.T) {
	t.Parallel()

	if got := NewInCelsius(20).To(Fahrenheit).String(); got != "68°F" {
		t.Errorf("To(Fahrenheit) = %q, want %q", got, "68°F")
	}
	if got := NewInFahrenheit(212).To(Celsius).String(); got != "100°C" {
		t.Errorf("To(Celsius) = %q, want %q", got, "100°C")
	}
}
