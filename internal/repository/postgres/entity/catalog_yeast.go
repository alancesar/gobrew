package entity

import (
	"database/sql"

	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/yeast"
)

type (
	// CatalogYeast is a row of the yeast catalog.
	CatalogYeast struct {
		Slug           string          `db:"slug"`
		Name           string          `db:"name"`
		Laboratory     string          `db:"laboratory"`
		Product        sql.NullString  `db:"product"`
		Type           string          `db:"type"`
		Form           string          `db:"form"`
		TemperatureMin sql.NullFloat64 `db:"temperature_min_c"`
		TemperatureMax sql.NullFloat64 `db:"temperature_max_c"`
		AttenuationMin sql.NullFloat64 `db:"attenuation_min"`
		AttenuationMax sql.NullFloat64 `db:"attenuation_max"`
		Flocculation   sql.NullString  `db:"flocculation"`
		Tolerance      sql.NullString  `db:"alcohol_tolerance"`
		ToleranceABV   sql.NullFloat64 `db:"alcohol_tolerance_abv"`
		AltNames       textArray       `db:"alt_names"`
		Description    sql.NullString  `db:"description"`
	}
)

// ToDomain maps the database row back to its catalog yeast.
func (y CatalogYeast) ToDomain() catalog.Yeast {
	d := catalog.Yeast{
		Slug:             y.Slug,
		Name:             y.Name,
		Laboratory:       y.Laboratory,
		Product:          y.Product.String,
		Type:             y.Type,
		Form:             yeast.Form(y.Form),
		Flocculation:     yeast.Flocculation(y.Flocculation.String),
		AlcoholTolerance: y.Tolerance.String,
		AltNames:         y.AltNames,
		Description:      y.Description.String,
	}

	if y.ToleranceABV.Valid {
		d.AlcoholToleranceABV = &y.ToleranceABV.Float64
	}

	if y.TemperatureMin.Valid && y.TemperatureMax.Valid {
		d.Temperature = &yeast.TemperatureRange{
			Min: temperature.NewInCelsius(y.TemperatureMin.Float64),
			Max: temperature.NewInCelsius(y.TemperatureMax.Float64),
		}
	}

	if y.AttenuationMin.Valid && y.AttenuationMax.Valid {
		d.Attenuation = &yeast.AttenuationRange{Min: y.AttenuationMin.Float64, Max: y.AttenuationMax.Float64}
	}

	return d
}
