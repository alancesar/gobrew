package entity

import (
	"database/sql"

	"gobrew/pkg/catalog"
)

type (
	// CatalogStyle is a row of the style catalog, with its ranges in the
	// embedded Style columns.
	CatalogStyle struct {
		Style
		SuggestedCategory sql.NullString `db:"suggested_category"`
		Country           sql.NullString `db:"country"`
		GlasswareSlug     sql.NullString `db:"glassware_slug"`
		GlasswareName     sql.NullString `db:"glassware_name"`
		GlasswareDefault  sql.NullBool   `db:"glassware_default"`
		Tags              textArray      `db:"tags"`
		Examples          textArray      `db:"commercial_examples"`

		VitalStatisticsNotes      sql.NullString `db:"vital_statistics_notes"`
		OverallImpression         string         `db:"overall_impression"`
		Aroma                     string         `db:"aroma"`
		Appearance                string         `db:"appearance"`
		Flavor                    string         `db:"flavor"`
		Mouthfeel                 string         `db:"mouthfeel"`
		Comments                  sql.NullString `db:"comments"`
		History                   sql.NullString `db:"history"`
		CharacteristicIngredients sql.NullString `db:"characteristic_ingredients"`
		StyleComparison           sql.NullString `db:"style_comparison"`
		Introduction              sql.NullString `db:"introduction"`
		EntryInstructions         sql.NullString `db:"entry_instructions"`
	}
)

// ToDomain maps the database row back to its catalog style.
func (s CatalogStyle) ToDomain() catalog.Style {
	d := catalog.Style{
		Style:              s.toDomain(),
		SuggestedCategory:  s.SuggestedCategory.String,
		Country:            s.Country.String,
		Tags:               s.Tags,
		CommercialExamples: s.Examples,

		VitalStatisticsNotes:      s.VitalStatisticsNotes.String,
		OverallImpression:         s.OverallImpression,
		Aroma:                     s.Aroma,
		Appearance:                s.Appearance,
		Flavor:                    s.Flavor,
		Mouthfeel:                 s.Mouthfeel,
		Comments:                  s.Comments.String,
		History:                   s.History.String,
		CharacteristicIngredients: s.CharacteristicIngredients.String,
		StyleComparison:           s.StyleComparison.String,
		Introduction:              s.Introduction.String,
		EntryInstructions:         s.EntryInstructions.String,
	}

	if s.GlasswareSlug.Valid {
		d.Glassware = &catalog.Glassware{
			Slug:    s.GlasswareSlug.String,
			Name:    s.GlasswareName.String,
			Default: s.GlasswareDefault.Bool,
		}
	}

	return d
}
