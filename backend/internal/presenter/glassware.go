package presenter

import (
	"gobrew/pkg/catalog"
)

type (
	// Glassware is the JSON representation of a glass in the catalog.
	Glassware struct {
		Slug    string `json:"slug"`
		Name    string `json:"name"`
		Default bool   `json:"default"`
	}
)

// NewGlassware returns the JSON representation of g.
func NewGlassware(g catalog.Glassware) Glassware {
	return Glassware{
		Slug:    g.Slug,
		Name:    g.Name,
		Default: g.Default,
	}
}
