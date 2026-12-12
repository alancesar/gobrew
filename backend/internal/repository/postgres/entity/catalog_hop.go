package entity

import (
	"database/sql"

	"gobrew/pkg/catalog"
)

type (
	// CatalogHop is a row of the hop catalog.
	CatalogHop struct {
		Slug             string          `db:"slug"`
		Name             string          `db:"name"`
		Country          sql.NullString  `db:"country"`
		AltNames         textArray       `db:"alt_names"`
		AlphaLevel       sql.NullString  `db:"alpha_level"`
		AlphaAcidsMin    sql.NullFloat64 `db:"alpha_acids_min"`
		AlphaAcidsMax    sql.NullFloat64 `db:"alpha_acids_max"`
		BetaAcidsMin     sql.NullFloat64 `db:"beta_acids_min"`
		BetaAcidsMax     sql.NullFloat64 `db:"beta_acids_max"`
		Description      sql.NullString  `db:"description"`
		Purposes         textArray       `db:"purposes"`
		Flavors          textArray       `db:"flavors"`
		FlavorCategories textArray       `db:"flavor_categories"`
		Substitutes      textArray       `db:"substitutes"`
		Pairings         textArray       `db:"pairings"`
	}
)

// ToDomain maps the database row back to its catalog hop.
func (h CatalogHop) ToDomain() catalog.Hop {
	flavors := make([]catalog.Flavor, len(h.Flavors))
	for i, name := range h.Flavors {
		flavors[i] = catalog.Flavor{Name: name, Category: h.FlavorCategories[i]}
	}

	return catalog.Hop{
		Slug:        h.Slug,
		Name:        h.Name,
		Country:     h.Country.String,
		AltNames:    h.AltNames,
		AlphaLevel:  h.AlphaLevel.String,
		AlphaAcids:  rangeOf(h.AlphaAcidsMin, h.AlphaAcidsMax),
		BetaAcids:   rangeOf(h.BetaAcidsMin, h.BetaAcidsMax),
		Description: h.Description.String,
		Purposes:    h.Purposes,
		Flavors:     flavors,
		Substitutes: h.Substitutes,
		Pairings:    h.Pairings,
	}
}
