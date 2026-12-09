package entity

import (
	"database/sql"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/fermentable"
)

type (
	// RecipeFermentable is the database row of the recipe_fermentable table.
	RecipeFermentable struct {
		RecipeID      int64          `db:"recipe_id"`
		Position      int            `db:"position"`
		FermentableID sql.NullInt64  `db:"fermentable_id"`
		Slug          sql.NullString `db:"slug"`
		Name          string         `db:"name"`
		Category      string         `db:"category"`
		Maltster      sql.NullString `db:"maltster"`
		Country       sql.NullString `db:"country"`
		Quantity      float64        `db:"quantity_g"`
		Color         float64        `db:"color"`
		PPG           float64        `db:"ppg"`
		LateAddition  bool           `db:"late_addition"`
	}
)

// NewRecipeFermentable maps the fermentable at position (from 1) of the recipe
// to its database row.
func NewRecipeFermentable(
	recipeID int64, position int, fermentableID sql.NullInt64, f recipe.Fermentable,
) RecipeFermentable {
	return RecipeFermentable{
		RecipeID:      recipeID,
		Position:      position,
		FermentableID: fermentableID,
		Name:          f.Name,
		Category:      string(f.Category),
		Maltster:      nullString(f.Maltster),
		Country:       nullString(f.Country),
		Quantity:      f.Quantity.InGrams(),
		Color:         f.Color.InLovibond(),
		PPG:           f.PPG,
		LateAddition:  f.LateAddition,
	}
}

// ToDomain maps the database row back to its domain fermentable.
func (f RecipeFermentable) ToDomain() recipe.Fermentable {
	return recipe.Fermentable{
		Slug:         f.Slug.String,
		Name:         f.Name,
		Maltster:     f.Maltster.String,
		Country:      f.Country.String,
		Category:     fermentable.Category(f.Category),
		Quantity:     mass.NewInGram(f.Quantity),
		Color:        color.NewInLovibond(f.Color),
		PPG:          f.PPG,
		LateAddition: f.LateAddition,
	}
}
