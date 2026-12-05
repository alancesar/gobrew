// Package yeast models a yeast addition: the strain's fermentation data and
// the amount pitched.
package yeast

import (
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

// Form is how the yeast is packaged.
type Form string

// Forms.
const (
	DryForm    Form = "dry"
	LiquidForm Form = "liquid"
)

// Flocculation is how readily the yeast settles out of the beer.
type Flocculation string

// Flocculation levels.
const (
	LowFlocculation      Flocculation = "low"
	MediumFlocculation   Flocculation = "medium"
	HighFlocculation     Flocculation = "high"
	VeryHighFlocculation Flocculation = "very high"
)

// AttenuationRange is the apparent attenuation a strain usually reaches, as
// decimal fractions (0.75 means 75%).
type AttenuationRange struct {
	Min, Max float64
}

// TemperatureRange is the fermentation temperature a strain tolerates.
type TemperatureRange struct {
	Min, Max temperature.Temperature
}

// Yeast is a yeast addition: the amount pitched and the strain's data.
type Yeast struct {
	// Quantity is the total amount pitched (two 11.5 g packs are 23 g).
	Quantity mass.Mass
	// Starter is the volume of the starter; zero means no starter.
	Starter      volume.Volume
	Form         Form
	Attenuation  AttenuationRange
	Temperature  TemperatureRange
	Flocculation Flocculation
}

// ExpectedAttenuation returns the midpoint of the attenuation range, as a
// decimal fraction. Feed it to the Attenuation input of the fermentable
// gravity estimate to predict the final gravity.
func (y Yeast) ExpectedAttenuation() float64 {
	return (y.Attenuation.Min + y.Attenuation.Max) / 2
}

// InTemperatureRange reports whether t lies within the strain's fermentation
// range, limits included.
func (y Yeast) InTemperatureRange(t temperature.Temperature) bool {
	c := t.InCelsius()

	return c >= y.Temperature.Min.InCelsius() && c <= y.Temperature.Max.InCelsius()
}
