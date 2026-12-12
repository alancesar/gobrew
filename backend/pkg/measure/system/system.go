// Package system groups display units into unit systems, so an app can show
// every measurement in metric or US customary units with one preference.
//
// Formulas take measurement types and are independent of the system; it only
// chooses the unit a value is converted to for display, with each type's To.
package system

import (
	"errors"
	"fmt"

	"gobrew/pkg/measure/length"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

// Supported unit systems.
const (
	Metric System = iota // liters, kilograms and grams, °C, bar, meters
	US                   // US gallons, pounds and ounces, °F, PSI, feet
)

var (
	// ErrUnknownSystem is returned, wrapped, for a name that is not one of the
	// supported systems.
	ErrUnknownSystem = errors.New("unknown unit system")

	names = map[System]string{
		Metric: "metric",
		US:     "us",
	}

	presets = map[System]Units{
		Metric: {
			Volume:      volume.Liter,
			SmallVolume: volume.Milliliter,
			Mass:        mass.Kilogram,
			SmallMass:   mass.Gram,
			Temperature: temperature.Celsius,
			Pressure:    pressure.Bar,
			Elevation:   length.Meter,
		},
		US: {
			Volume:      volume.USGallon,
			SmallVolume: volume.USOunce,
			Mass:        mass.Pound,
			SmallMass:   mass.Ounce,
			Temperature: temperature.Fahrenheit,
			Pressure:    pressure.PSI,
			Elevation:   length.Foot,
		},
	}
)

type (
	// System is a unit system.
	System uint8

	// Units is the display unit of each quantity.
	Units struct {
		Volume      volume.Unit      // batch and wort volumes
		SmallVolume volume.Unit      // small liquid additions
		Mass        mass.Unit        // grains and fermentables
		SmallMass   mass.Unit        // hops, salts and priming sugar
		Temperature temperature.Unit // mash, fermentation and serving
		Pressure    pressure.Unit    // keg and fermenter head pressure
		Elevation   length.Unit      // brewery elevation
	}
)

// String returns the name of s, as accepted by [Parse], or "" for an unknown
// system.
func (s System) String() string {
	return names[s]
}

// Units returns the display units of s. An unknown system returns the
// metric units.
func (s System) Units() Units {
	if u, ok := presets[s]; ok {
		return u
	}

	return presets[Metric]
}

// Parse returns the [System] named s ("metric" or "us", case-sensitive). Any
// other value returns an error wrapping [ErrUnknownSystem].
func Parse(s string) (System, error) {
	for sys, name := range names {
		if name == s {
			return sys, nil
		}
	}

	return 0, fmt.Errorf("%w: %q", ErrUnknownSystem, s)
}
