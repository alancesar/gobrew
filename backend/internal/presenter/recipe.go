package presenter

import (
	"math"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
)

type (
	// Recipe is the JSON representation of a recipe: its ingredients, the
	// copy of its equipment profile, its style and the estimated statistics.
	Recipe struct {
		ID           int64               `json:"id"`
		OriginID     int64               `json:"origin_id"`
		Version      int                 `json:"version"`
		Name         string              `json:"name"`
		Style        *Style              `json:"style,omitempty"`
		Equipment    EquipmentProfile    `json:"equipment"`
		Fermentables []RecipeFermentable `json:"fermentables"`
		Hops         []RecipeHop         `json:"hops"`
		Misc         []RecipeMisc        `json:"misc"`
		Yeast        RecipeYeast         `json:"yeast"`
		Notes        string              `json:"notes"`
		Stats        *RecipeStats        `json:"stats,omitempty"`
	}

	// RecipeFermentable is a fermentable of a recipe, with its mass in grams
	// and its color as a malt rating in degrees Lovibond.
	RecipeFermentable struct {
		Slug          string  `json:"slug,omitempty"`
		Name          string  `json:"name"`
		Maltster      string  `json:"maltster,omitempty"`
		Country       string  `json:"country,omitempty"`
		Category      string  `json:"category"`
		QuantityG     float64 `json:"quantity_g"`
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
		LateAddition  bool    `json:"late_addition"`
	}

	// RecipeHop is a hop addition of a recipe. Duration is in minutes for a
	// boil and in days for a dry hop.
	RecipeHop struct {
		Slug        string  `json:"slug,omitempty"`
		Name        string  `json:"name"`
		Country     string  `json:"country,omitempty"`
		QuantityG   float64 `json:"quantity_g"`
		AlphaAcids  float64 `json:"alpha_acids"`
		Form        string  `json:"form"`
		Application string  `json:"application"`
		Duration    int     `json:"duration"`
	}

	// RecipeMisc is a misc ingredient of a recipe. Time is in minutes for the
	// mash and the boil, in days for the fermenters.
	RecipeMisc struct {
		Name   string  `json:"name"`
		Type   string  `json:"type"`
		Use    string  `json:"use"`
		Amount float64 `json:"amount"`
		Unit   string  `json:"unit"`
		Time   int     `json:"time"`
		Notes  string  `json:"notes,omitempty"`
	}

	// RecipeYeast is the yeast of a recipe, with its attenuation as decimal
	// fractions and its fermentation temperature range in °C.
	RecipeYeast struct {
		Slug            string  `json:"slug,omitempty"`
		Name            string  `json:"name"`
		Laboratory      string  `json:"laboratory,omitempty"`
		Product         string  `json:"product,omitempty"`
		QuantityG       float64 `json:"quantity_g,omitempty"`
		StarterVolumeL  float64 `json:"starter_volume_l,omitempty"`
		Form            string  `json:"form"`
		AttenuationMin  float64 `json:"attenuation_min"`
		AttenuationMax  float64 `json:"attenuation_max"`
		TemperatureMinC float64 `json:"temperature_min_c"`
		TemperatureMaxC float64 `json:"temperature_max_c"`
		Flocculation    string  `json:"flocculation"`
	}

	// RecipeStats are the estimated vital statistics of a recipe, not
	// rounded. Gravities are in SG, ABV, ABW and attenuation decimal
	// fractions.
	RecipeStats struct {
		PostBoilGravity float64 `json:"post_boil_gravity"`
		PreBoilGravity  float64 `json:"pre_boil_gravity"`
		OG              float64 `json:"og"`
		FG              float64 `json:"fg"`
		ABV             float64 `json:"abv"`
		ABW             float64 `json:"abw"`
		Attenuation     float64 `json:"attenuation"`
		// IBU is the bitterness with the recipe's formula; IBUPerHop is
		// aligned with the recipe's hops (0 for a dry hop).
		IBU       float64   `json:"ibu"`
		IBUPerHop []float64 `json:"ibu_per_hop"`
		Color     Color     `json:"color"`
		BUGU      float64   `json:"bu_gu"`
		// Contributions is aligned with the recipe's fermentables.
		Contributions []FermentableContribution `json:"contributions"`
		Style         StyleVerdict              `json:"style"`
	}

	// FermentableContribution is the share of one fermentable of a recipe.
	FermentableContribution struct {
		Points       float64 `json:"points"`
		GravityUnits float64 `json:"gravity_units"`
		WeightShare  float64 `json:"weight_share"`
		PointsShare  float64 `json:"points_share"`
	}

	// StyleVerdict tells where each statistic lies against the recipe's style
	// ranges: "below", "within", "above" or "unknown" (no range).
	StyleVerdict struct {
		OG              string `json:"og"`
		FG              string `json:"fg"`
		Bitterness      string `json:"bitterness"`
		Color           string `json:"color"`
		AlcoholByVolume string `json:"alcohol_by_volume"`
		InStyle         bool   `json:"in_style"`
	}
)

// NewRecipe returns the JSON representation of r, with its statistics when
// they can be estimated.
func NewRecipe(r recipe.Recipe) Recipe {
	out := Recipe{
		ID:           r.ID,
		OriginID:     r.Origin,
		Version:      r.Version,
		Name:         r.Name,
		Equipment:    NewEquipmentProfile(r.Equipment),
		Fermentables: Slice(r.Fermentables, NewRecipeFermentable),
		Hops:         Slice(r.Hops, NewRecipeHop),
		Misc:         Slice(r.Misc, NewRecipeMisc),
		Yeast:        NewRecipeYeast(r.Yeast),
		Notes:        r.Notes,
	}

	if r.Style.Slug != "" {
		s := NewStyle(r.Style)
		out.Style = &s
	}

	if stats, err := r.Stats(); err == nil {
		s := NewRecipeStats(r.Equipment, stats)
		out.Stats = &s
	}

	return out
}

// NewRecipeFermentable returns the JSON representation of f.
func NewRecipeFermentable(f recipe.Fermentable) RecipeFermentable {
	return RecipeFermentable{
		Slug:          f.Slug,
		Name:          f.Name,
		Maltster:      f.Maltster,
		Country:       f.Country,
		Category:      string(f.Category),
		QuantityG:     f.Quantity.InGrams(),
		ColorLovibond: f.Color.MaltRating(),
		PPG:           f.PPG,
		LateAddition:  f.LateAddition,
	}
}

// NewRecipeHop returns the JSON representation of h.
func NewRecipeHop(h recipe.Hop) RecipeHop {
	return RecipeHop{
		Slug:        h.Slug,
		Name:        h.Name,
		Country:     h.Country,
		QuantityG:   h.Quantity.InGrams(),
		AlphaAcids:  h.AlphaAcids,
		Form:        string(h.Form),
		Application: string(h.Application.Type),
		Duration:    h.Application.Duration,
	}
}

// NewRecipeMisc returns the JSON representation of m.
func NewRecipeMisc(m recipe.Misc) RecipeMisc {
	return RecipeMisc{
		Name:   m.Name,
		Type:   string(m.Type),
		Use:    string(m.Use),
		Amount: m.Amount,
		Unit:   string(m.Unit),
		Time:   m.Time,
		Notes:  m.Notes,
	}
}

// NewRecipeYeast returns the JSON representation of y.
func NewRecipeYeast(y recipe.Yeast) RecipeYeast {
	return RecipeYeast{
		Slug:            y.Slug,
		Name:            y.Name,
		Laboratory:      y.Laboratory,
		Product:         y.Product,
		QuantityG:       y.Quantity.InGrams(),
		StarterVolumeL:  y.Starter.InLiters(),
		Form:            string(y.Form),
		AttenuationMin:  y.Attenuation.Min,
		AttenuationMax:  y.Attenuation.Max,
		TemperatureMinC: y.Temperature.Min.InCelsius(),
		TemperatureMaxC: y.Temperature.Max.InCelsius(),
		Flocculation:    string(y.Flocculation),
	}
}

// NewRecipeStats returns the JSON representation of the statistics of a
// recipe brewed with eq. A value that is not a number, which the formulas
// give for a wort without gravity points, renders as 0.
func NewRecipeStats(eq equipment.Profile, s recipe.Stats) RecipeStats {
	final := finalVolume(eq)

	return RecipeStats{
		PostBoilGravity: finite(s.Gravity.PostBoil.InSG()),
		PreBoilGravity:  finite(s.PreBoilGravity.InSG()),
		OG:              finite(s.Gravity.Original.InSG()),
		FG:              finite(s.Gravity.Final.InSG()),
		ABV:             finite(s.Strength.AlcoholByVolume),
		ABW:             finite(s.Strength.AlcoholByWeight),
		Attenuation:     finite(s.Strength.Attenuation),
		IBU:             finite(s.Bitterness.Total()),
		IBUPerHop:       finiteSlice(s.Bitterness.Additions),
		Color:           NewColor(s.Color),
		BUGU:            finite(s.BUGU),
		Contributions: Slice(s.Contributions, func(c fermentable.Contribution) FermentableContribution {
			return newFermentableContribution(c, final)
		}),
		Style: StyleVerdict{
			OG:              s.Style.OG.String(),
			FG:              s.Style.FG.String(),
			Bitterness:      s.Style.Bitterness.String(),
			Color:           s.Style.Color.String(),
			AlcoholByVolume: s.Style.AlcoholByVolume.String(),
			InStyle:         s.Style.InStyle(),
		},
	}
}

func newFermentableContribution(c fermentable.Contribution, final volume.Volume) FermentableContribution {
	return FermentableContribution{
		Points:       c.Points,
		GravityUnits: finite(c.GravityUnits(final)),
		WeightShare:  c.WeightShare,
		PointsShare:  c.PointsShare,
	}
}

// finalVolume returns the volume the original gravity is spread over: the
// end-of-boil volume, or the batch size when water is added after the boil.
func finalVolume(eq equipment.Profile) volume.Volume {
	wort := eq.WortVolume()
	if eq.BatchSize.InUSGallons() > wort.InUSGallons() {
		return eq.BatchSize
	}

	return wort
}

// finite returns v, or 0 when it is NaN or infinite, which JSON cannot hold.
func finite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}

	return v
}

func finiteSlice(values []float64) []float64 {
	return Slice(values, finite)
}
