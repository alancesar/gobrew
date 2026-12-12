package entity

import (
	"database/sql"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
)

type (
	// RecipeHop is the database row of the recipe_hop table.
	RecipeHop struct {
		RecipeID    int64          `db:"recipe_id"`
		Position    int            `db:"position"`
		HopID       sql.NullInt64  `db:"hop_id"`
		Slug        sql.NullString `db:"slug"`
		Name        string         `db:"name"`
		Country     sql.NullString `db:"country"`
		Quantity    float64        `db:"quantity_g"`
		AlphaAcids  float64        `db:"alpha_acids"`
		Form        string         `db:"form"`
		Application string         `db:"application"`
		Duration    int            `db:"duration"`
	}
)

// NewRecipeHop maps the hop at position (from 1) of the recipe to its database
// row.
func NewRecipeHop(recipeID int64, position int, hopID sql.NullInt64, h recipe.Hop) RecipeHop {
	return RecipeHop{
		RecipeID:    recipeID,
		Position:    position,
		HopID:       hopID,
		Name:        h.Name,
		Country:     nullString(h.Country),
		Quantity:    h.Quantity.InGrams(),
		AlphaAcids:  h.AlphaAcids,
		Form:        string(h.Form),
		Application: string(h.Application.Type),
		Duration:    h.Application.Duration,
	}
}

// ToDomain maps the database row back to its domain hop.
func (h RecipeHop) ToDomain() recipe.Hop {
	return recipe.Hop{
		Slug:       h.Slug.String,
		Name:       h.Name,
		Country:    h.Country.String,
		Quantity:   mass.NewInGram(h.Quantity),
		AlphaAcids: h.AlphaAcids,
		Form:       hop.Form(h.Form),
		Application: hop.Application{
			Type:     hop.ApplicationType(h.Application),
			Duration: h.Duration,
		},
	}
}
