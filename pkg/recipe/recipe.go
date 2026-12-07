// Package recipe models a beer recipe, its ingredients and equipment, and
// estimates its vital statistics with the formulas of the subpackages.
package recipe

import (
	"errors"
	"fmt"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/alcohol"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

const (
	// SpiceMisc is a spice.
	SpiceMisc MiscType = "spice"
	// FiningMisc is a fining or clarifier, such as Whirlfloc.
	FiningMisc MiscType = "fining"
	// WaterAgentMisc is a water salt or acid.
	WaterAgentMisc MiscType = "water_agent"
	// HerbMisc is a herb.
	HerbMisc MiscType = "herb"
	// FlavorMisc is a flavoring, such as fruit, coffee or vanilla.
	FlavorMisc MiscType = "flavor"
	// OtherMisc is any other ingredient, such as a yeast nutrient.
	OtherMisc MiscType = "other"

	// MashMisc goes in the mash; its time is in minutes.
	MashMisc MiscUse = "mash"
	// BoilMisc goes in the boil; its time is the boil time left, in minutes.
	BoilMisc MiscUse = "boil"
	// PrimaryMisc goes in the primary fermenter; its time is in days.
	PrimaryMisc MiscUse = "primary"
	// SecondaryMisc goes in maturation; its time is in days.
	SecondaryMisc MiscUse = "secondary"
	// BottlingMisc goes in at packaging; it has no time.
	BottlingMisc MiscUse = "bottling"

	// GramMisc measures the amount in grams.
	GramMisc MiscUnit = "g"
	// MilliliterMisc measures the amount in milliliters.
	MilliliterMisc MiscUnit = "ml"
	// ItemMisc counts the amount in items, such as tablets.
	ItemMisc MiscUnit = "item"
)

var (
	// ErrInvalidRecipe is returned, wrapped, by [Recipe.Validate] for each
	// invalid field.
	ErrInvalidRecipe = errors.New("invalid recipe")
)

type (
	// Fermentable is a named fermentable of a recipe.
	Fermentable struct {
		// Slug is the catalog entry the fermentable came from; empty for a
		// custom one. Name and values are the recipe's own copy.
		Slug string
		Name string
		// Maltster is the manufacturer; color and PPG come from its spec.
		Maltster string
		// Country is the country of origin, ISO 3166-1 alpha-3 ("DEU"); empty
		// when unknown.
		Country string
		fermentable.Fermentable
	}

	// Hop is a named hop addition of a recipe.
	Hop struct {
		// Slug is the catalog entry the hop came from; empty for a custom one.
		// Name and values are the recipe's own copy.
		Slug string
		// Name is the variety.
		Name string
		// Country is the country where the hop is grown, ISO 3166-1 alpha-3
		// ("USA"); empty when unknown.
		Country string
		hop.Hop
	}

	// Yeast is the named yeast of a recipe, with the product it is sold as.
	Yeast struct {
		// Slug is the catalog entry the yeast came from; empty for a custom
		// one. Name and values are the recipe's own copy.
		Slug       string
		Name       string
		Laboratory string
		Product    string
		yeast.Yeast
	}

	// Misc is an ingredient of a recipe that is not a fermentable, hop or
	// yeast: a fining, a water agent, a nutrient, a spice. It plays no part
	// in the statistics.
	Misc struct {
		Name string
		Type MiscType
		Use  MiscUse
		// Amount is in Unit.
		Amount float64
		Unit   MiscUnit
		// Time is in minutes for the mash and the boil (the boil time left
		// when it goes in), in days for the fermenters, zero at bottling.
		Time  int
		Notes string
	}

	// MiscType is the kind of a misc ingredient.
	MiscType string

	// MiscUse is when a misc ingredient goes in.
	MiscUse string

	// MiscUnit is the unit of the amount of a misc ingredient.
	MiscUnit string

	// Recipe is a beer recipe.
	Recipe struct {
		// ID identifies a stored recipe; zero means not stored yet.
		ID int64
		// Origin is the ID of the recipe's first version: its own ID in
		// version 1, zero when not stored.
		Origin int64
		// Version counts the versions of the recipe from 1; zero when not
		// stored. A version used by a batch is not changed: an update makes
		// the next one.
		Version int
		Name    string
		// Style is the target style. The zero value means no style: every
		// verdict of [Stats.Style] is [style.Unknown].
		Style style.Style
		// Equipment holds the batch values of the recipe. It is a copy, so
		// changing it does not change the profile it came from; its ID is that
		// profile's, or zero.
		Equipment    equipment.Profile
		Fermentables []Fermentable
		Hops         []Hop
		Misc         []Misc
		Yeast        Yeast
		Notes        string
	}

	// Filter selects recipes. Zero fields match every recipe. Search is a
	// case-insensitive part of the recipe's name, of its style's name, the
	// style's BJCP code ("18b"), or a part of the name of a fermentable,
	// hop, misc or yeast, or of the yeast's product code. Style is the slug of
	// the style.
	Filter struct {
		Search string
		Style  string
	}

	// Stats are the estimated vital statistics of a recipe. Values are not
	// rounded.
	Stats struct {
		// Gravity holds the end-of-boil, original and final gravities.
		Gravity fermentable.Gravity
		// PreBoilGravity is the gravity of the wort collected before the boil.
		PreBoilGravity density.Density
		Strength       alcohol.Strength
		// Bitterness is aligned with [Recipe.Hops].
		Bitterness hop.Bitterness
		Color      color.Color
		// BUGU is the bitterness-to-gravity ratio.
		BUGU float64
		// Contributions is aligned with [Recipe.Fermentables].
		Contributions []fermentable.Contribution
		// Style holds the verdict of each statistic against the style's ranges.
		Style style.Result
	}

	reporter func(format string, args ...any)
)

// Stats validates the recipe and estimates its vital statistics:
//
//   - gravities from the fermentables, the equipment's efficiency and
//     volumes, and the yeast's expected attenuation;
//   - bitterness with the equipment's method and elevation, from the
//     end-of-boil gravity and volume;
//   - color for the batch size, alcohol from OG and FG, BU:GU, and the
//     check against the style.
//
// It returns the error of [Recipe.Validate] for an invalid recipe.
func (r Recipe) Stats() (Stats, error) {
	if err := r.Validate(); err != nil {
		return Stats{}, err
	}

	eq := r.Equipment
	fermentables := r.fermentables()

	gravity := fermentables.ExpectedGravity(fermentable.GravityRequest{
		Efficiency:     eq.Efficiency,
		Attenuation:    r.Yeast.ExpectedAttenuation(),
		PostBoilVolume: eq.PostBoilVolume,
		BatchSize:      eq.BatchSize,
	})

	bitterness, err := r.hops().ExpectedBitterness(hop.BitternessRequest{
		WortGravity:       gravity.PostBoil,
		WortVolume:        eq.WortVolume(),
		BatchSize:         eq.BatchSize,
		Method:            eq.BitternessMethod,
		ElevationInMeters: eq.ElevationInMeters,
	})
	if err != nil {
		return Stats{}, fmt.Errorf("bitterness: %w", err)
	}

	strength := alcohol.CalculateStrength(gravity.Original, gravity.Final)
	beerColor := fermentables.ExpectedColor(eq.BatchSize)

	return Stats{
		Gravity:        gravity,
		PreBoilGravity: fermentables.ExpectedPreBoilGravity(eq.Efficiency, eq.PreBoilVolume),
		Strength:       strength,
		Bitterness:     bitterness,
		Color:          beerColor,
		BUGU:           hop.BUGU(bitterness.Total(), gravity.Original),
		Contributions:  fermentables.Contributions(eq.Efficiency),
		Style: r.Style.Check(style.Stats{
			OG:              gravity.Original,
			FG:              gravity.Final,
			Bitterness:      bitterness.Total(),
			Color:           beerColor,
			AlcoholByVolume: strength.AlcoholByVolume,
		}),
	}, nil
}

// Validate returns every problem in the recipe, joined, each wrapping
// [ErrInvalidRecipe], including those of [equipment.Profile.Validate]. It
// returns nil for a valid recipe.
func (r Recipe) Validate() error {
	var errs []error

	invalid := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidRecipe}, args...)...))
	}

	if r.Name == "" {
		invalid("name is empty")
	}

	if err := r.Equipment.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("%w: %w", ErrInvalidRecipe, err))
	}

	if len(r.Fermentables) == 0 {
		invalid("no fermentables")
	}

	for i, f := range r.Fermentables {
		validateFermentable(i, f, invalid)
	}

	for i, h := range r.Hops {
		validateHop(i, h, r.Equipment.BoilTime, invalid)
	}

	for i, m := range r.Misc {
		validateMisc(i, m, r.Equipment.BoilTime, invalid)
	}

	validateYeast(r.Yeast, invalid)

	return errors.Join(errs...)
}

// Efficiency returns the brewhouse efficiency that the gravity measured in
// the kettle at the end of the boil implies, with v the volume in the kettle
// then: the inverse of the OG estimate of [Recipe.Stats]. It is NaN when the
// recipe has no mashed fermentables.
func (r Recipe) Efficiency(measured density.Density, v volume.Volume) float64 {
	return r.fermentables().Efficiency(measured, v)
}

// PreBoilEfficiency is [Recipe.Efficiency] for the wort collected before the
// boil, without the late additions.
func (r Recipe) PreBoilEfficiency(measured density.Density, wortCollected volume.Volume) float64 {
	return r.fermentables().PreBoilEfficiency(measured, wortCollected)
}

// fermentables returns the fermentables without their names.
func (r Recipe) fermentables() fermentable.List {
	list := make(fermentable.List, len(r.Fermentables))
	for i, f := range r.Fermentables {
		list[i] = f.Fermentable
	}

	return list
}

// hops returns the hop additions without their names.
func (r Recipe) hops() hop.Hops {
	list := make(hop.Hops, len(r.Hops))
	for i, h := range r.Hops {
		list[i] = h.Hop
	}

	return list
}

func validateFermentable(i int, f Fermentable, invalid reporter) {
	switch f.Category {
	case fermentable.AdjunctCategory, fermentable.DryExtractCategory, fermentable.FruitCategory,
		fermentable.GrainCategory, fermentable.LiquidExtractCategory, fermentable.SugarCategory:
	default:
		invalid("fermentable %d (%s): unknown category %q", i, f.Name, f.Category)
	}

	if f.Quantity.Amount() <= 0 {
		invalid("fermentable %d (%s): quantity must be positive, got %v", i, f.Name, f.Quantity)
	}

	if f.PPG < 0 {
		invalid("fermentable %d (%s): PPG must not be negative, got %v", i, f.Name, f.PPG)
	}

	if !validCountry(f.Country) {
		invalid("fermentable %d (%s): country must be an ISO 3166-1 alpha-3 code, got %q", i, f.Name, f.Country)
	}
}

func validateHop(i int, h Hop, boilTime int, invalid reporter) {
	if h.Quantity.Amount() <= 0 {
		invalid("hop %d (%s): quantity must be positive, got %v", i, h.Name, h.Quantity)
	}

	if !validCountry(h.Country) {
		invalid("hop %d (%s): country must be an ISO 3166-1 alpha-3 code, got %q", i, h.Name, h.Country)
	}

	if h.AlphaAcids < 0 || h.AlphaAcids > 1 {
		invalid("hop %d (%s): alpha acids must be in [0, 1], got %v", i, h.Name, h.AlphaAcids)
	}

	switch h.Form {
	case hop.PelletHopForm, hop.WholeHopForm:
	default:
		invalid("hop %d (%s): unknown form %q", i, h.Name, h.Form)
	}

	if h.Application.Duration < 0 {
		invalid("hop %d (%s): duration must not be negative, got %d", i, h.Name, h.Application.Duration)
	}

	switch h.Application.Type {
	case hop.BoilApplication:
		if boilTime > 0 && h.Application.Duration > boilTime {
			invalid("hop %d (%s): boiled %d min, longer than the %d min boil",
				i, h.Name, h.Application.Duration, boilTime)
		}
	case hop.DryHoppingApplication:
	default:
		invalid("hop %d (%s): unknown application %q", i, h.Name, h.Application.Type)
	}
}

func validateMisc(i int, m Misc, boilTime int, invalid reporter) {
	if m.Name == "" {
		invalid("misc %d: name is empty", i)
	}

	switch m.Type {
	case SpiceMisc, FiningMisc, WaterAgentMisc, HerbMisc, FlavorMisc, OtherMisc:
	default:
		invalid("misc %d (%s): unknown type %q", i, m.Name, m.Type)
	}

	switch m.Unit {
	case GramMisc, MilliliterMisc, ItemMisc:
	default:
		invalid("misc %d (%s): unknown unit %q", i, m.Name, m.Unit)
	}

	if m.Amount <= 0 {
		invalid("misc %d (%s): amount must be positive, got %v", i, m.Name, m.Amount)
	}

	if m.Time < 0 {
		invalid("misc %d (%s): time must not be negative, got %d", i, m.Name, m.Time)
	}

	switch m.Use {
	case BoilMisc:
		if boilTime > 0 && m.Time > boilTime {
			invalid("misc %d (%s): boiled %d min, longer than the %d min boil", i, m.Name, m.Time, boilTime)
		}
	case BottlingMisc:
		if m.Time != 0 {
			invalid("misc %d (%s): a bottling addition has no time, got %d", i, m.Name, m.Time)
		}
	case MashMisc, PrimaryMisc, SecondaryMisc:
	default:
		invalid("misc %d (%s): unknown use %q", i, m.Name, m.Use)
	}
}

func validateYeast(y Yeast, invalid reporter) {
	a := y.Attenuation
	if a.Min < 0 || a.Max >= 1 || a.Min > a.Max {
		invalid("yeast %s: attenuation range must be within [0, 1) with min ≤ max, got %v–%v", y.Name, a.Min, a.Max)
	}

	if y.Temperature.Min.InCelsius() > y.Temperature.Max.InCelsius() {
		invalid("yeast %s: temperature range reversed, got %v–%v", y.Name, y.Temperature.Min, y.Temperature.Max)
	}

	if y.Quantity.Amount() < 0 {
		invalid("yeast %s: quantity must not be negative, got %v", y.Name, y.Quantity)
	}

	switch y.Form {
	case yeast.DryForm, yeast.LiquidForm:
	default:
		invalid("yeast %s: unknown form %q", y.Name, y.Form)
	}

	switch y.Flocculation {
	case yeast.LowFlocculation, yeast.MediumLowFlocculation, yeast.MediumFlocculation,
		yeast.MediumHighFlocculation, yeast.HighFlocculation, yeast.VeryHighFlocculation:
	default:
		invalid("yeast %s: unknown flocculation %q", y.Name, y.Flocculation)
	}
}

// validCountry reports whether country is empty or three upper-case ASCII
// letters, the form of an ISO 3166-1 alpha-3 code.
func validCountry(country string) bool {
	if country == "" {
		return true
	}

	if len(country) != 3 {
		return false
	}

	for _, c := range []byte(country) {
		if c < 'A' || c > 'Z' {
			return false
		}
	}

	return true
}
