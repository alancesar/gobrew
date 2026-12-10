package catalog

import (
	"fmt"

	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

type (
	glasswareResponse struct {
		Slug    string `json:"slug"`
		Name    string `json:"name"`
		Default bool   `json:"default"`
	}

	rangeResponse[T any] struct {
		Min T `json:"min"`
		Max T `json:"max"`
	}

	colorResponse struct {
		SRM float64 `json:"srm"`
		EBC float64 `json:"ebc"`
		Hex string  `json:"hex"`
	}

	styleResponse struct {
		ID                string                        `json:"id"`
		Slug              string                        `json:"slug"`
		Name              string                        `json:"name"`
		Category          string                        `json:"category"`
		SuggestedCategory string                        `json:"suggested_category,omitempty"`
		Country           string                        `json:"country,omitempty"`
		Glassware         *glasswareResponse            `json:"glassware,omitempty"`
		OG                *rangeResponse[float64]       `json:"og,omitempty"`
		FG                *rangeResponse[float64]       `json:"fg,omitempty"`
		Bitterness        *rangeResponse[float64]       `json:"bitterness,omitempty"`
		Color             *rangeResponse[colorResponse] `json:"color,omitempty"`
		AlcoholByVolume   *rangeResponse[float64]       `json:"alcohol_by_volume,omitempty"`
		Carbonation       *rangeResponse[float64]       `json:"carbonation,omitempty"`
		Tags              []string                      `json:"tags"`
		CommercialExample []string                      `json:"commercial_examples"`

		VitalStatisticsNotes      string `json:"vital_statistics_notes,omitempty"`
		OverallImpression         string `json:"overall_impression,omitempty"`
		Aroma                     string `json:"aroma,omitempty"`
		Appearance                string `json:"appearance,omitempty"`
		Flavor                    string `json:"flavor,omitempty"`
		Mouthfeel                 string `json:"mouthfeel,omitempty"`
		Comments                  string `json:"comments,omitempty"`
		History                   string `json:"history,omitempty"`
		CharacteristicIngredients string `json:"characteristic_ingredients,omitempty"`
		StyleComparison           string `json:"style_comparison,omitempty"`
		Introduction              string `json:"introduction,omitempty"`
		EntryInstructions         string `json:"entry_instructions,omitempty"`
	}

	flavorResponse struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}

	hopResponse struct {
		Slug        string                  `json:"slug"`
		Name        string                  `json:"name"`
		Country     string                  `json:"country,omitempty"`
		AltNames    []string                `json:"alt_names"`
		AlphaLevel  string                  `json:"alpha_level,omitempty"`
		AlphaAcids  *rangeResponse[float64] `json:"alpha_acids,omitempty"`
		BetaAcids   *rangeResponse[float64] `json:"beta_acids,omitempty"`
		Description string                  `json:"description,omitempty"`
		Purposes    []string                `json:"purposes"`
		Flavors     []flavorResponse        `json:"flavors"`
		Substitutes []string                `json:"substitutes"`
		Pairings    []string                `json:"pairings"`
	}

	fermentableResponse struct {
		Slug          string  `json:"slug"`
		Name          string  `json:"name"`
		Category      string  `json:"category"`
		Type          string  `json:"type"`
		Country       string  `json:"country,omitempty"`
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
	}

	yeastResponse struct {
		Slug                string                  `json:"slug"`
		Name                string                  `json:"name"`
		Laboratory          string                  `json:"laboratory"`
		Product             string                  `json:"product,omitempty"`
		Type                string                  `json:"type"`
		Form                string                  `json:"form,omitempty"`
		TemperatureC        *rangeResponse[float64] `json:"temperature_c,omitempty"`
		Attenuation         *rangeResponse[float64] `json:"attenuation,omitempty"`
		Flocculation        string                  `json:"flocculation,omitempty"`
		AlcoholTolerance    string                  `json:"alcohol_tolerance,omitempty"`
		AlcoholToleranceABV *float64                `json:"alcohol_tolerance_abv,omitempty"`
		AltNames            []string                `json:"alt_names"`
		Description         string                  `json:"description,omitempty"`
	}
)

func newGlasswareResponse(g catalog.Glassware) glasswareResponse {
	return glasswareResponse{
		Slug:    g.Slug,
		Name:    g.Name,
		Default: g.Default,
	}
}

func newColorResponse(c color.Color) colorResponse {
	r, g, b := c.RGB8()

	return colorResponse{
		SRM: c.InSRM(),
		EBC: c.InEBC(),
		Hex: fmt.Sprintf("#%02X%02X%02X", r, g, b),
	}
}

func newStyleResponse(s catalog.Style) styleResponse {
	var glass *glasswareResponse
	if s.Glassware != nil {
		g := newGlasswareResponse(*s.Glassware)
		glass = &g
	}

	return styleResponse{
		ID:                        s.ID,
		Slug:                      s.Slug,
		Name:                      s.Name,
		Category:                  s.Category,
		SuggestedCategory:         s.SuggestedCategory,
		Country:                   s.Country,
		Glassware:                 glass,
		OG:                        densityRange(s.OG),
		FG:                        densityRange(s.FG),
		Bitterness:                floatRange(s.Bitterness),
		Color:                     colorRange(s.Color),
		AlcoholByVolume:           floatRange(s.AlcoholByVolume),
		Carbonation:               floatRange(s.Carbonation),
		Tags:                      nonNilSlice(s.Tags),
		CommercialExample:         nonNilSlice(s.CommercialExamples),
		VitalStatisticsNotes:      s.VitalStatisticsNotes,
		OverallImpression:         s.OverallImpression,
		Aroma:                     s.Aroma,
		Appearance:                s.Appearance,
		Flavor:                    s.Flavor,
		Mouthfeel:                 s.Mouthfeel,
		Comments:                  s.Comments,
		History:                   s.History,
		CharacteristicIngredients: s.CharacteristicIngredients,
		StyleComparison:           s.StyleComparison,
		Introduction:              s.Introduction,
		EntryInstructions:         s.EntryInstructions,
	}
}

func newFlavorResponse(f catalog.Flavor) flavorResponse {
	return flavorResponse{
		Name:     f.Name,
		Category: f.Category,
	}
}

func newHopResponse(h catalog.Hop) hopResponse {
	return hopResponse{
		Slug:        h.Slug,
		Name:        h.Name,
		Country:     h.Country,
		AltNames:    nonNilSlice(h.AltNames),
		AlphaLevel:  h.AlphaLevel,
		AlphaAcids:  floatRange(h.AlphaAcids),
		BetaAcids:   floatRange(h.BetaAcids),
		Description: h.Description,
		Purposes:    nonNilSlice(h.Purposes),
		Flavors:     mapSlice(h.Flavors, newFlavorResponse),
		Substitutes: nonNilSlice(h.Substitutes),
		Pairings:    nonNilSlice(h.Pairings),
	}
}

func newFermentableResponse(f catalog.Fermentable) fermentableResponse {
	return fermentableResponse{
		Slug:          f.Slug,
		Name:          f.Name,
		Category:      string(f.Category),
		Type:          f.Type,
		Country:       f.Country,
		ColorLovibond: f.Color.MaltRating(),
		PPG:           f.PPG,
	}
}

func newYeastResponse(y catalog.Yeast) yeastResponse {
	return yeastResponse{
		Slug:                y.Slug,
		Name:                y.Name,
		Laboratory:          y.Laboratory,
		Product:             y.Product,
		Type:                y.Type,
		Form:                string(y.Form),
		TemperatureC:        temperatureRange(y.Temperature),
		Attenuation:         attenuationRange(y.Attenuation),
		Flocculation:        string(y.Flocculation),
		AlcoholTolerance:    y.AlcoholTolerance,
		AlcoholToleranceABV: y.AlcoholToleranceABV,
		AltNames:            nonNilSlice(y.AltNames),
		Description:         y.Description,
	}
}

func densityRange(r *style.Range[density.Density]) *rangeResponse[float64] {
	if r == nil {
		return nil
	}

	return &rangeResponse[float64]{
		Min: r.Min.InSG(),
		Max: r.Max.InSG(),
	}
}

func floatRange(r *style.Range[float64]) *rangeResponse[float64] {
	if r == nil {
		return nil
	}

	return &rangeResponse[float64]{
		Min: r.Min,
		Max: r.Max,
	}
}

func colorRange(r *style.Range[color.Color]) *rangeResponse[colorResponse] {
	if r == nil {
		return nil
	}

	return &rangeResponse[colorResponse]{
		Min: newColorResponse(r.Min),
		Max: newColorResponse(r.Max),
	}
}

func temperatureRange(r *yeast.TemperatureRange) *rangeResponse[float64] {
	if r == nil {
		return nil
	}

	return &rangeResponse[float64]{
		Min: r.Min.InCelsius(),
		Max: r.Max.InCelsius(),
	}
}

func attenuationRange(r *yeast.AttenuationRange) *rangeResponse[float64] {
	if r == nil {
		return nil
	}

	return &rangeResponse[float64]{
		Min: r.Min,
		Max: r.Max,
	}
}

func nonNilSlice[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}

func mapSlice[In, Out any](items []In, convert func(In) Out) []Out {
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = convert(item)
	}

	return out
}
