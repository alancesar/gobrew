package presenter

import (
	"gobrew/pkg/catalog"
)

type (
	// Flavor is a flavor or aroma descriptor of a catalog hop.
	Flavor struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}

	// CatalogHop is the JSON representation of a hop variety in the catalog.
	CatalogHop struct {
		Slug        string          `json:"slug"`
		Name        string          `json:"name"`
		Country     string          `json:"country,omitempty"`
		AltNames    []string        `json:"alt_names"`
		AlphaLevel  string          `json:"alpha_level,omitempty"`
		AlphaAcids  *Range[float64] `json:"alpha_acids,omitempty"`
		BetaAcids   *Range[float64] `json:"beta_acids,omitempty"`
		Description string          `json:"description,omitempty"`
		Purposes    []string        `json:"purposes"`
		Flavors     []Flavor        `json:"flavors"`
		Substitutes []string        `json:"substitutes"`
		Pairings    []string        `json:"pairings"`
	}
)

// NewFlavor returns the JSON representation of f.
func NewFlavor(f catalog.Flavor) Flavor {
	return Flavor{
		Name:     f.Name,
		Category: f.Category,
	}
}

// NewCatalogHop returns the JSON representation of h.
func NewCatalogHop(h catalog.Hop) CatalogHop {
	return CatalogHop{
		Slug:        h.Slug,
		Name:        h.Name,
		Country:     h.Country,
		AltNames:    nonNilSlice(h.AltNames),
		AlphaLevel:  h.AlphaLevel,
		AlphaAcids:  floatRange(h.AlphaAcids),
		BetaAcids:   floatRange(h.BetaAcids),
		Description: h.Description,
		Purposes:    nonNilSlice(h.Purposes),
		Flavors:     Slice(h.Flavors, NewFlavor),
		Substitutes: nonNilSlice(h.Substitutes),
		Pairings:    nonNilSlice(h.Pairings),
	}
}
