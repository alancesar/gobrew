// Package fermentable estimates gravity and color contributions of
// fermentables (malts, sugars, extracts) to a recipe.
//
// Formulas follow the US homebrewing convention: gravity contributions are
// expressed in PPG (gravity points per pound per US gallon) and color in MCU
// (malt color units, °L × lb / US gal).
//
// # Efficiency
//
// Efficiency, everywhere in this package, is the brewhouse efficiency into
// the boil kettle: the fraction of the potential points (PPG × lb) of the
// mashed ingredients that reaches the kettle. Losses after the boil (wort
// left in the kettle, trub, chiller) are not part of it. Ingredients that are
// not mashed (sugars, extracts) give all their points.
//
// The points are then spread over a volume to give a gravity: the wort
// collected before the boil ([List.ExpectedPreBoilGravity]) or the volume at
// the end of the boil ([List.ExpectedGravity]). Wort lost after the boil
// leaves the gravity unchanged; water added after the boil dilutes it.
//
// Volumes are not checked: a zero volume divides by zero and gives ±Inf or
// NaN gravities and colors.
package fermentable

import (
	"math"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
)

// Supported fermentable categories. Grains and adjuncts go through the mash;
// extracts, sugars and fruits do not.
const (
	AdjunctCategory       Category = "Adjunct"
	DryExtractCategory    Category = "Dry Extract"
	FruitCategory         Category = "Fruit"
	GrainCategory         Category = "Grain"
	LiquidExtractCategory Category = "Liquid Extract"
	SugarCategory         Category = "Sugar"
)

type (
	// Category classifies a fermentable ingredient.
	Category string

	// Fermentable is a single fermentable ingredient in a recipe.
	Fermentable struct {
		Category Category
		Quantity mass.Mass
		Color    color.Color
		// PPG is the gravity points per pound per US gallon, usually given by the
		// maltster (e.g. 37 for a typical pale malt).
		PPG float64
		// LateAddition reports whether the ingredient is added during the boil,
		// after the pre-boil reading (e.g. sugar or extract). It is left out of
		// the pre-boil gravity and counted in the end-of-boil and original
		// gravities. The zero value counts the ingredient everywhere.
		LateAddition bool
	}

	// List is the list of fermentables of a recipe.
	List []Fermentable

	// GravityRequest holds the inputs of [List.ExpectedGravity].
	GravityRequest struct {
		// Efficiency is the brewhouse efficiency into the boil kettle, as a
		// decimal fraction (0.75 = 75%). See the package documentation.
		Efficiency float64
		// Attenuation is the expected apparent attenuation of the yeast, as a
		// decimal fraction.
		Attenuation float64
		// PostBoilVolume is the volume of wort in the kettle at the end of the
		// boil. A zero value means the same as BatchSize.
		PostBoilVolume volume.Volume
		// BatchSize is the volume in the fermenter.
		BatchSize volume.Volume
	}

	// Gravity holds the gravities estimated by [List.ExpectedGravity].
	Gravity struct {
		// PostBoil is the gravity in the kettle at the end of the boil, before
		// any water is added: the boil gravity the IBU formulas take.
		PostBoil density.Density
		// Original is the gravity in the fermenter (OG).
		Original density.Density
		// Final is the expected final gravity (FG).
		Final density.Density
	}

	// Contribution is the share of one fermentable in a recipe.
	Contribution struct {
		// Points are the gravity points the ingredient yields: PPG × lb, times
		// the efficiency if it is mashed.
		Points float64
		// WeightShare is the ingredient's fraction of the grist by weight.
		WeightShare float64
		// PointsShare is the ingredient's fraction of the total points.
		PointsShare float64
	}
)

// ExpectedGravity estimates the end-of-boil, original and final gravities of
// a batch.
//
//	points   = Σ PPG × lb (× efficiency if mashed)
//	PostBoil = 1 + points ÷ PostBoilVolume_gal ÷ 1000
//	Original = 1 + points ÷ max(PostBoilVolume, BatchSize)_gal ÷ 1000
//	Final    = OG − (OG − 1) × attenuation
//
// Water added after the boil dilutes the original gravity; wort lost after
// the boil does not concentrate it. Zero volumes give ±Inf or NaN.
func (fl List) ExpectedGravity(r GravityRequest) Gravity {
	postBoilVolume := r.PostBoilVolume
	if postBoilVolume.Amount() == 0 {
		postBoilVolume = r.BatchSize
	}

	finalVolume := postBoilVolume
	if r.BatchSize.InUSGallons() > postBoilVolume.InUSGallons() {
		finalVolume = r.BatchSize
	}

	points := fl.points(r.Efficiency, false)
	og := calculateGravity(points, finalVolume)

	return Gravity{
		PostBoil: calculateGravity(points, postBoilVolume),
		Original: og,
		Final:    density.NewInSG(((og.InSG() - 1) * (1 - r.Attenuation)) + 1),
	}
}

// ExpectedPreBoilGravity estimates the gravity of the wort collected before
// the boil. efficiency is the brewhouse efficiency into the kettle as a
// decimal fraction (see the package documentation). Late additions are left
// out. A zero wortCollected gives ±Inf or NaN.
func (fl List) ExpectedPreBoilGravity(efficiency float64, wortCollected volume.Volume) density.Density {
	return calculateGravity(fl.points(efficiency, true), wortCollected)
}

// Efficiency returns the brewhouse efficiency into the kettle that a
// gravity measured in the kettle implies, as a decimal fraction: the inverse
// of [List.ExpectedGravity]. measured is the gravity of the wort in the
// kettle, before any water is added, and v the volume in the kettle when it
// was measured. Late additions are counted, so use it after they are in.
//
// Efficiency = (GU × gal − points not mashed) ÷ points of mashed ingredients
// at 100%. It is NaN when the list has no mashed points.
func (fl List) Efficiency(measured density.Density, v volume.Volume) float64 {
	return fl.efficiency(measured, v, false)
}

// PreBoilEfficiency is [List.Efficiency] for a pre-boil reading: the inverse
// of [List.ExpectedPreBoilGravity]. Late additions are left out. It is NaN
// when the list has no mashed points.
func (fl List) PreBoilEfficiency(measured density.Density, wortCollected volume.Volume) float64 {
	return fl.efficiency(measured, wortCollected, true)
}

// ExpectedColor estimates the beer color for the given batch size with
// Morey's equation:
//
//	MCU = Σ (malt rating in °L × lb) ÷ batch size in US gal
//	SRM = 1.4922 × MCU^0.6859
//
// The malt rating comes from [color.Color.MaltRating]. A zero batchSize gives
// +Inf or NaN.
func (fl List) ExpectedColor(batchSize volume.Volume) color.Color {
	var mcu float64
	for _, f := range fl {
		mcu += f.Quantity.InPounds() * f.Color.MaltRating() / batchSize.InUSGallons()
	}

	return color.NewInSRM(1.4922 * math.Pow(mcu, 0.6859))
}

// Mashed reports whether the ingredient goes through the mash. Only grains
// and adjuncts are affected by the brewhouse efficiency; sugars, fruits and
// extracts are not.
func (f Fermentable) Mashed() bool {
	return f.Category == GrainCategory || f.Category == AdjunctCategory
}

// GravityUnits returns the gravity units (GU, (SG − 1) × 1000) the
// ingredient adds to a wort of volume v. A zero v gives ±Inf or NaN.
func (c Contribution) GravityUnits(v volume.Volume) float64 {
	return c.Points / v.InUSGallons()
}

// Contributions returns the contribution of each fermentable, in the order
// of the list, for the given efficiency (see the package documentation).
// Late additions are included. Shares are 0 when the list has no weight or
// no points.
func (fl List) Contributions(efficiency float64) []Contribution {
	contributions := make([]Contribution, len(fl))

	var totalWeight, totalPoints float64

	for i, f := range fl {
		contributions[i].Points = f.points(efficiency)
		totalWeight += f.Quantity.InPounds()
		totalPoints += contributions[i].Points
	}

	for i, f := range fl {
		if totalWeight != 0 {
			contributions[i].WeightShare = f.Quantity.InPounds() / totalWeight
		}

		if totalPoints != 0 {
			contributions[i].PointsShare = contributions[i].Points / totalPoints
		}
	}

	return contributions
}

// points returns the gravity points (PPG × lb) the fermentable yields,
// applying efficiency only if it is mashed.
func (f Fermentable) points(efficiency float64) float64 {
	p := f.PPG * f.Quantity.InPounds()
	if f.Mashed() {
		p *= efficiency
	}

	return p
}

// split returns the points of the mashed ingredients at 100% efficiency and
// the points of the others, leaving late additions out if preBoil is true.
func (fl List) split(preBoil bool) (mashed, notMashed float64) {
	for _, f := range fl {
		if preBoil && f.LateAddition {
			continue
		}

		if f.Mashed() {
			mashed += f.points(1)
		} else {
			notMashed += f.points(1)
		}
	}

	return mashed, notMashed
}

// points returns the total gravity points the fermentables yield, applying
// efficiency only to mashed ingredients.
func (fl List) points(efficiency float64, preBoil bool) float64 {
	mashed, notMashed := fl.split(preBoil)

	return (mashed * efficiency) + notMashed
}

func (fl List) efficiency(measured density.Density, v volume.Volume, preBoil bool) float64 {
	mashed, notMashed := fl.split(preBoil)
	if mashed == 0 {
		return math.NaN()
	}

	points := (measured.InSG() - 1) * 1000 * v.InUSGallons()

	return (points - notMashed) / mashed
}

func calculateGravity(points float64, v volume.Volume) density.Density {
	return density.NewInSG(((points / v.InUSGallons()) * 0.001) + 1)
}
