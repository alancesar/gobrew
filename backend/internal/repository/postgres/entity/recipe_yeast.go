package entity

import (
	"database/sql"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/yeast"
)

type (
	// RecipeYeast is the database row of the recipe_yeast table.
	RecipeYeast struct {
		RecipeID       int64           `db:"recipe_id"`
		YeastID        sql.NullInt64   `db:"yeast_id"`
		Slug           sql.NullString  `db:"slug"`
		Name           string          `db:"name"`
		Laboratory     string          `db:"laboratory"`
		Product        string          `db:"product"`
		Quantity       sql.NullFloat64 `db:"quantity_g"`
		Starter        sql.NullFloat64 `db:"starter_volume_l"`
		Form           string          `db:"form"`
		AttenuationMin float64         `db:"attenuation_min"`
		AttenuationMax float64         `db:"attenuation_max"`
		TemperatureMin float64         `db:"temperature_min_c"`
		TemperatureMax float64         `db:"temperature_max_c"`
		Flocculation   string          `db:"flocculation"`
	}
)

// NewRecipeYeast maps the yeast of the recipe to its database row.
func NewRecipeYeast(recipeID int64, yeastID sql.NullInt64, y recipe.Yeast) RecipeYeast {
	return RecipeYeast{
		RecipeID:       recipeID,
		YeastID:        yeastID,
		Name:           y.Name,
		Laboratory:     y.Laboratory,
		Product:        y.Product,
		Quantity:       nullPositive(y.Quantity.InGrams()),
		Starter:        nullPositive(y.Starter.InLiters()),
		Form:           string(y.Form),
		AttenuationMin: y.Attenuation.Min,
		AttenuationMax: y.Attenuation.Max,
		TemperatureMin: y.Temperature.Min.InCelsius(),
		TemperatureMax: y.Temperature.Max.InCelsius(),
		Flocculation:   string(y.Flocculation),
	}
}

// ToDomain maps the database row back to its domain yeast.
func (y RecipeYeast) ToDomain() recipe.Yeast {
	d := recipe.Yeast{
		Slug:        y.Slug.String,
		Name:        y.Name,
		Laboratory:  y.Laboratory,
		Product:     y.Product,
		Form:        yeast.Form(y.Form),
		Attenuation: yeast.AttenuationRange{Min: y.AttenuationMin, Max: y.AttenuationMax},
		Temperature: yeast.TemperatureRange{
			Min: temperature.NewInCelsius(y.TemperatureMin),
			Max: temperature.NewInCelsius(y.TemperatureMax),
		},
		Flocculation: yeast.Flocculation(y.Flocculation),
	}

	if y.Quantity.Valid {
		d.Quantity = mass.NewInGram(y.Quantity.Float64)
	}

	if y.Starter.Valid {
		d.Starter = volume.NewInLiter(y.Starter.Float64)
	}

	return d
}
