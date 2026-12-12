package carbonation

import (
	"errors"
	"math"
	"testing"

	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

func TestSugarConstants(t *testing.T) {
	t.Parallel()

	// 1.977 × 342.297 / (4 × 44.009) and 1.977 × 198.17 / (2 × 44.009).
	if got := Sucrose.GramsPerLiterPerVolume(); !near(got, 3.8440, 1e-3) {
		t.Errorf("sucrose = %v, want ~3.844", got)
	}
	if got := Dextrose.GramsPerLiterPerVolume(); !near(got, 4.4511, 1e-3) {
		t.Errorf("dextrose = %v, want ~4.451", got)
	}
	if Sucrose.String() != "sucrose" || Dextrose.String() != "dextrose" {
		t.Errorf("unexpected names %q, %q", Sucrose, Dextrose)
	}
}

func TestParseSugar(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]Sugar{
		"sucrose":  Sucrose,
		"dextrose": Dextrose,
	} {
		got, err := ParseSugar(name)
		if err != nil {
			t.Fatalf("ParseSugar(%q) error = %v", name, err)
		}

		if got != want {
			t.Errorf("ParseSugar(%q) = %+v, want %+v", name, got, want)
		}
	}

	for _, bad := range []string{"", "honey", "Sucrose"} {
		if _, err := ParseSugar(bad); !errors.Is(err, ErrUnknownSugar) {
			t.Errorf("ParseSugar(%q) error = %v, want %v", bad, err, ErrUnknownSugar)
		}
	}
}

func TestResidualCO2(t *testing.T) {
	t.Parallel()

	// 68 °F: 3.0378 − 0.050062×68 + 0.00026555×68² = 0.86149...
	if got := ResidualCO2(temperature.NewInFahrenheit(68)); !near(got, 0.8615, 1e-3) {
		t.Errorf("ResidualCO2(68 F) = %v, want ~0.8615", got)
	}
	// The same temperature in Celsius gives the same result.
	if got := ResidualCO2(temperature.NewInCelsius(20)); !near(got, 0.8615, 1e-3) {
		t.Errorf("ResidualCO2(20 C) = %v, want ~0.8615", got)
	}
}

func TestPrimingSugar(t *testing.T) {
	t.Parallel()

	temp := temperature.NewInFahrenheit(68)
	batch := volume.NewInUSGallon(5)

	t.Run("dextrose", func(t *testing.T) {
		t.Parallel()

		// (2.4 − 0.86149) × 18.9271 L × 4.4511 g/L/vol ≈ 129.6 g.
		got := PrimingSugar(2.4, temp, batch, Dextrose)
		if !near(got.InGrams(), 129.6, 0.5) {
			t.Errorf("got %v g, want ~129.6 g", got.InGrams())
		}
		// Sanity check against common calculators, which give roughly
		// 4.2 to 5 oz of corn sugar for this batch.
		if oz := got.InOunces(); oz < 4.2 || oz > 5 {
			t.Errorf("got %v oz, outside the common 4.2 to 5 oz range", oz)
		}
	})

	t.Run("sucrose", func(t *testing.T) {
		t.Parallel()

		// 1.5385 × 18.9271 × 3.8440 ≈ 111.9 g (about 3.9 oz).
		got := PrimingSugar(2.4, temp, batch, Sucrose)
		if !near(got.InGrams(), 111.9, 0.5) {
			t.Errorf("got %v g, want ~111.9 g", got.InGrams())
		}
	})

	t.Run("liters", func(t *testing.T) {
		t.Parallel()

		// 20 L × (2.5 − 0.86149) × 3.844 ≈ 125.97 g.
		got := PrimingSugar(2.5, temp, volume.NewInLiter(20), Sucrose)
		if !near(got.InGrams(), 125.97, 0.1) {
			t.Errorf("got %v g, want ~125.97 g", got.InGrams())
		}
	})

	t.Run("clamps at zero when residual meets the target", func(t *testing.T) {
		t.Parallel()

		got := PrimingSugar(0.5, temp, batch, Dextrose)
		if got.InGrams() != 0 {
			t.Errorf("got %v g, want 0", got.InGrams())
		}
	})
}

func near(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}
