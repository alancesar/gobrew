package presenter

import (
	"gobrew/pkg/catalog"
)

type (
	// CatalogYeast is the JSON representation of a yeast strain in the catalog.
	CatalogYeast struct {
		Slug                string          `json:"slug"`
		Name                string          `json:"name"`
		Laboratory          string          `json:"laboratory"`
		Product             string          `json:"product,omitempty"`
		Type                string          `json:"type"`
		Form                string          `json:"form,omitempty"`
		TemperatureC        *Range[float64] `json:"temperature_c,omitempty"`
		Attenuation         *Range[float64] `json:"attenuation,omitempty"`
		Flocculation        string          `json:"flocculation,omitempty"`
		AlcoholTolerance    string          `json:"alcohol_tolerance,omitempty"`
		AlcoholToleranceABV *float64        `json:"alcohol_tolerance_abv,omitempty"`
		AltNames            []string        `json:"alt_names"`
		Description         string          `json:"description,omitempty"`
	}
)

// NewCatalogYeast returns the JSON representation of y.
func NewCatalogYeast(y catalog.Yeast) CatalogYeast {
	return CatalogYeast{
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
