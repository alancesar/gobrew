// Package fermentable estimates gravity and color contributions of
// fermentables (malts, sugars, extracts) to a recipe.
//
// Formulas follow the US homebrewing convention: gravity contributions are
// expressed in PPG (gravity points per pound per US gallon) and color in MCU
// (malt color units, °L × lb / US gal).
package fermentable

import (
	"math"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
)

// Fermentable is a single fermentable ingredient in a recipe.
type Fermentable struct {
	Quantity mass.Mass
	Color    color.Color
	// PPG is the gravity points per pound per US gallon, usually given by the
	// maltster (e.g. 37 for a typical pale malt).
	PPG float64
	// Mashed reports whether the ingredient goes through the mash. Only
	// mashed ingredients are affected by the brewhouse efficiency; sugars
	// and extracts added to the boil are not.
	Mashed bool
}

// List is the list of fermentables of a recipe.
type List []Fermentable

// ExpectedGravity estimates the original (og) and final (fg) gravities of a
// batch.
//
// efficiency is the brewhouse efficiency and attenuation the expected
// apparent attenuation of the yeast, both as decimal fractions (0.75 = 75%).
// batchSize is the final volume of the batch.
func (fl List) ExpectedGravity(
	efficiency, attenuation float64,
	batchSize volume.Volume,
) (og, fg density.Density) {
	og = calculateGravity(fl.points(efficiency), batchSize)
	fg = density.NewInSG(((og.InSG() - 1) * (1 - attenuation)) + 1)

	return og, fg
}

// ExpectedPreBoilGravity estimates the gravity of the wort collected before
// the boil. efficiency is the brewhouse efficiency as a decimal fraction.
func (fl List) ExpectedPreBoilGravity(efficiency float64, wortCollected volume.Volume) density.Density {
	return calculateGravity(fl.points(efficiency), wortCollected)
}

// ExpectedColor estimates the beer color for the given batch size using the
// Morey equation: SRM = 1.4922 × MCU^0.6859.
//
// MCU = Σ (malt rating in °L × lb) ÷ US gal in the fermenter, as defined by
// Daniels ("Designing Great Beers", chapter 7). The malt rating comes from
// [color.Color.MaltRating]: SRM and °L ratings are the same for malts.
func (fl List) ExpectedColor(batchSize volume.Volume) color.Color {
	var mcu float64
	for _, f := range fl {
		mcu += f.Quantity.InPounds() * f.Color.MaltRating() / batchSize.InUSGallons()
	}

	return color.NewInSRM(1.4922 * math.Pow(mcu, 0.6859))
}

// points returns the total gravity points (PPG × lb) the fermentables yield,
// applying efficiency only to mashed ingredients.
func (fl List) points(efficiency float64) float64 {
	var mashed, notMashed float64

	for _, f := range fl {
		p := f.PPG * f.Quantity.InPounds()
		if f.Mashed {
			mashed += p
		} else {
			notMashed += p
		}
	}

	return (mashed * efficiency) + notMashed
}

func calculateGravity(points float64, v volume.Volume) density.Density {
	return density.NewInSG(((points / v.InUSGallons()) * 0.001) + 1)
}
