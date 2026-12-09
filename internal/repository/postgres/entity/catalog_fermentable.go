package entity

import (
	"database/sql"

	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/recipe/fermentable"
)

type (
	// CatalogFermentable is a row of the fermentable catalog.
	CatalogFermentable struct {
		Slug     string         `db:"slug"`
		Name     string         `db:"name"`
		Category string         `db:"category"`
		Type     string         `db:"type"`
		Country  sql.NullString `db:"country"`
		Color    float64        `db:"color"`
		PPG      float64        `db:"ppg"`
	}
)

// ToDomain maps the database row back to its catalog fermentable.
func (f CatalogFermentable) ToDomain() catalog.Fermentable {
	return catalog.Fermentable{
		Slug:     f.Slug,
		Name:     f.Name,
		Category: fermentable.Category(f.Category),
		Type:     f.Type,
		Country:  f.Country.String,
		Color:    color.NewInLovibond(f.Color),
		PPG:      f.PPG,
	}
}
