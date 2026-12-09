// Package carbonation calculates how much priming sugar to add to a beer
// before bottling to reach a target level of carbonation.
package carbonation

import (
	"errors"
	"fmt"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

const (
	// Molar masses in g/mol, from standard atomic weights (C 12.011, H 1.008,
	// O 15.999).
	molarMassCO2             = 12.011 + 2*15.999                       // 44.009
	molarMassSucrose         = 12*12.011 + 22*1.008 + 11*15.999        // C12H22O11 = 342.297
	molarMassDextroseHydrate = 6*12.011 + 12*1.008 + 6*15.999 + 18.015 // C6H12O6·H2O = 198.17

	// gramsPerVolumeOfCO2 is the mass of one liter of CO₂ gas at STP (0 °C,
	// 1 atm): 44.009 g/mol ÷ 22.414 L/mol = 1.9634 g/L at ideal-gas volume,
	// and 1.977 g/L using the measured density of CO₂ (1.9768 g/L). Brewing
	// usage defines one "volume of CO₂" as one liter of gas per liter of beer
	// at STP, so a beer at 1 volume holds 1.977 g of CO₂ per liter.
	gramsPerVolumeOfCO2 = 1.977

	// Fermentation stoichiometry: each mole of fermentable sugar yields the
	// following moles of CO₂ (and the same number of moles of ethanol).
	//
	//	sucrose:  C12H22O11 + H2O → 4 C2H5OH + 4 CO2  (hydrolysis to glucose and
	//	          fructose, then 2 CO2 from each)
	//	dextrose: C6H12O6 → 2 C2H5OH + 2 CO2
	//
	// Corn sugar is sold as dextrose monohydrate, whose molar mass includes one
	// water. Dividing the grams of CO₂ wanted per liter by the CO₂ yield per gram
	// of sugar gives the grams of sugar per liter per volume of CO₂:
	//
	//	g sugar / L / vol = 1.977 × molar mass of sugar ÷ (moles of CO2 × 44.009)
	//
	// Sucrose: 1.977 × 342.297 ÷ (4 × 44.009) ≈ 3.844 g/L/vol.
	// Dextrose monohydrate: 1.977 × 198.17 ÷ (2 × 44.009) ≈ 4.451 g/L/vol.
	sucroseGramsPerLiterPerVolume  = gramsPerVolumeOfCO2 * molarMassSucrose / (4 * molarMassCO2)
	dextroseGramsPerLiterPerVolume = gramsPerVolumeOfCO2 * molarMassDextroseHydrate / (2 * molarMassCO2)
)

// Predefined priming sugars.
var (
	// ErrUnknownSugar is returned, wrapped, by [ParseSugar] for a name that
	// does not match a predefined priming sugar.
	ErrUnknownSugar = errors.New("unknown priming sugar")

	// Sucrose is table sugar.
	Sucrose = Sugar{name: "sucrose", gramsPerLiterPerVolume: sucroseGramsPerLiterPerVolume}
	// Dextrose is corn sugar (dextrose monohydrate).
	Dextrose = Sugar{name: "dextrose", gramsPerLiterPerVolume: dextroseGramsPerLiterPerVolume}

	sugars = map[string]Sugar{
		Sucrose.name:  Sucrose,
		Dextrose.name: Dextrose,
	}
)

type (
	// Sugar is a fermentable used to prime bottles. It holds the grams of sugar
	// that yield one volume of CO₂ in one liter of beer, assuming complete
	// fermentation.
	Sugar struct {
		name                   string
		gramsPerLiterPerVolume float64
	}
)

// String returns the name of the sugar.
func (s Sugar) String() string {
	return s.name
}

// GramsPerLiterPerVolume returns the grams of sugar needed per liter of beer
// to add one volume of CO₂.
func (s Sugar) GramsPerLiterPerVolume() float64 {
	return s.gramsPerLiterPerVolume
}

// ParseSugar returns the predefined [Sugar] with the given name ("sucrose" or
// "dextrose"), or an error wrapping [ErrUnknownSugar].
func ParseSugar(name string) (Sugar, error) {
	s, ok := sugars[name]
	if !ok {
		return Sugar{}, fmt.Errorf("%w: %q", ErrUnknownSugar, name)
	}

	return s, nil
}

// ResidualCO2 returns the volumes of CO₂ already dissolved in the beer after
// fermentation, from the highest temperature the beer reached once
// fermentation had produced CO₂ (warmer beer retains less). It uses Hall's
// fit, with T in °F:
//
//	3.0378 − 0.050062·T + 0.00026555·T²
func ResidualCO2(highestFermentationTemperature temperature.Temperature) float64 {
	f := highestFermentationTemperature.InFahrenheit()

	return 3.0378 - 0.050062*f + 0.00026555*f*f
}

// PrimingSugar returns the mass of sugar to dissolve in beer before bottling
// to reach target volumes of CO₂:
//
//	(target − ResidualCO2) × liters of beer × grams per liter per volume
//
// When the residual CO₂ already meets or exceeds the target, no sugar is
// needed and the result is zero. The result is not rounded.
func PrimingSugar(
	target float64,
	highestFermentationTemperature temperature.Temperature,
	beer volume.Volume,
	sugar Sugar,
) mass.Mass {
	missing := target - ResidualCO2(highestFermentationTemperature)
	if missing <= 0 {
		return mass.NewInGram(0)
	}

	return mass.NewInGram(missing * beer.InLiters() * sugar.gramsPerLiterPerVolume)
}
