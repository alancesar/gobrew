package entity

import (
	"gobrew/pkg/catalog"
)

type (
	// Glassware is the database row of the glassware table.
	Glassware struct {
		Slug    string `db:"slug"`
		Name    string `db:"name"`
		Default bool   `db:"is_default"`
	}
)

// ToDomain maps the database row back to its catalog glassware.
func (g Glassware) ToDomain() catalog.Glassware {
	return catalog.Glassware{Slug: g.Slug, Name: g.Name, Default: g.Default}
}
