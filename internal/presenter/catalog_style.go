package presenter

import (
	"gobrew/pkg/catalog"
)

type (
	// CatalogStyle is the JSON representation of a BJCP 2021 style sheet.
	CatalogStyle struct {
		Style
		SuggestedCategory  string     `json:"suggested_category,omitempty"`
		Country            string     `json:"country,omitempty"`
		Glassware          *Glassware `json:"glassware,omitempty"`
		Tags               []string   `json:"tags"`
		CommercialExamples []string   `json:"commercial_examples"`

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
)

// NewCatalogStyle returns the JSON representation of s.
func NewCatalogStyle(s catalog.Style) CatalogStyle {
	var glass *Glassware
	if s.Glassware != nil {
		g := NewGlassware(*s.Glassware)
		glass = &g
	}

	return CatalogStyle{
		Style:                     NewStyle(s.Style),
		SuggestedCategory:         s.SuggestedCategory,
		Country:                   s.Country,
		Glassware:                 glass,
		Tags:                      nonNilSlice(s.Tags),
		CommercialExamples:        nonNilSlice(s.CommercialExamples),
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
