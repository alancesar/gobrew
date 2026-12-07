// Package catalog holds the read-only catalog entries a recipe is built from:
// beer styles, hops, fermentables, yeasts and glassware.
package catalog

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

type (
	// Glassware is a kind of glass a style is served in.
	Glassware struct {
		Slug string
		Name string
		// Default marks the glass served when the style recommends none, or
		// there is no style.
		Default bool
	}

	// Style is a BJCP 2021 style sheet: its vital statistics and its
	// description. Empty strings mean the guidelines give no text.
	Style struct {
		style.Style
		// SuggestedCategory is the category a local style (X1–X5) is entered
		// in; empty for the other styles.
		SuggestedCategory string
		// Country is the country of origin, ISO 3166-1 alpha-3.
		Country string
		// Glassware is the recommended glass, or the default glass when the
		// style recommends none; never nil when read from the catalog.
		Glassware          *Glassware
		Tags               []string
		CommercialExamples []string

		VitalStatisticsNotes      string
		OverallImpression         string
		Aroma                     string
		Appearance                string
		Flavor                    string
		Mouthfeel                 string
		Comments                  string
		History                   string
		CharacteristicIngredients string
		StyleComparison           string
		Introduction              string
		EntryInstructions         string
	}

	// Hop is a hop variety.
	Hop struct {
		Slug    string
		Name    string
		Country string
		// AltNames are other names of the hop, such as its experimental code.
		AltNames []string
		// AlphaLevel is Low, Moderate, High or Super High; empty when unknown.
		AlphaLevel string
		// AlphaAcids and BetaAcids are decimal fractions (0.125 means 12.5%);
		// nil when unknown.
		AlphaAcids  *style.Range[float64]
		BetaAcids   *style.Range[float64]
		Description string
		Purposes    []string
		// Flavors are ordered by name.
		Flavors []Flavor
		// Substitutes are the slugs of the hops that can replace this one.
		// B listed for A does not make A a substitute for B.
		Substitutes []string
		// Pairings are the slugs of the hops most used with this one, the
		// most used first.
		Pairings []string
	}

	// Flavor is a flavor or aroma of a hop and the category it belongs to
	// (Citrus, Earthy & Woody).
	Flavor struct {
		Name     string
		Category string
	}

	// Fermentable is a malt, sugar, extract or other fermentable ingredient.
	Fermentable struct {
		Slug     string
		Name     string
		Category fermentable.Category
		Type     string
		Country  string
		// Color is the malt color rating, in °L.
		Color color.Color
		// PPG is the gravity points per pound per US gallon.
		PPG float64
	}

	// Yeast is a yeast strain, or a blend of strains and bacteria, as a
	// laboratory sells it. Empty strings mean unknown.
	Yeast struct {
		Slug       string
		Name       string
		Laboratory string
		// Product is the code the laboratory sells it as (WLP001).
		Product string
		// Type is Ale, Lager, Wheat, Brett & Bacteria or Wine & Cider.
		Type string
		Form yeast.Form
		// Temperature and Attenuation are nil when unknown.
		Temperature  *yeast.TemperatureRange
		Attenuation  *yeast.AttenuationRange
		Flocculation yeast.Flocculation
		// AlcoholTolerance is a level: low, medium, high or very high.
		AlcoholTolerance string
		// AlcoholToleranceABV is the tolerance as a decimal fraction of
		// alcohol by volume (0.1 means 10%); nil when unknown.
		AlcoholToleranceABV *float64
		// AltNames are other names of the yeast (Four Square for Voyager).
		AltNames    []string
		Description string
	}

	// StyleFilter selects styles. Zero fields match every style. Search is a
	// case-insensitive part of the name, or the BJCP code ("18b").
	StyleFilter struct {
		Search   string
		Category string
		Tag      string
	}

	// HopFilter selects hops. Zero fields match every hop. Search is a
	// case-insensitive part of the name or of an alternative name.
	HopFilter struct {
		Search         string
		Purpose        string
		Flavor         string
		FlavorCategory string
		AlphaLevel     string
	}

	// FermentableFilter selects fermentables. Zero fields match every
	// fermentable. Search is a case-insensitive part of the name.
	FermentableFilter struct {
		Search   string
		Category fermentable.Category
		Type     string
	}

	// YeastFilter selects yeasts. Zero fields match every yeast. Search is a
	// case-insensitive part of the name, of an alternative name or of the
	// product code.
	YeastFilter struct {
		Search     string
		Laboratory string
		Type       string
		Form       yeast.Form
	}
)

// Mashed reports whether the ingredient goes through the mash.
func (f Fermentable) Mashed() bool {
	return fermentable.Fermentable{Category: f.Category}.Mashed()
}
