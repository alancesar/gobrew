package presenter

import (
	"gobrew/pkg/catalog"
)

type (
	// CatalogFermentable is the JSON representation of a fermentable in the
	// catalog.
	CatalogFermentable struct {
		Slug          string  `json:"slug"`
		Name          string  `json:"name"`
		Category      string  `json:"category"`
		Type          string  `json:"type"`
		Country       string  `json:"country,omitempty"`
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
	}
)

// NewCatalogFermentable returns the JSON representation of f.
func NewCatalogFermentable(f catalog.Fermentable) CatalogFermentable {
	return CatalogFermentable{
		Slug:          f.Slug,
		Name:          f.Name,
		Category:      string(f.Category),
		Type:          f.Type,
		Country:       f.Country,
		ColorLovibond: f.Color.MaltRating(),
		PPG:           f.PPG,
	}
}
