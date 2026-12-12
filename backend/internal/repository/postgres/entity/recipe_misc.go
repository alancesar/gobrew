package entity

import (
	"gobrew/pkg/recipe"
)

type (
	// RecipeMisc is the database row of the recipe_misc table.
	RecipeMisc struct {
		RecipeID int64   `db:"recipe_id"`
		Position int     `db:"position"`
		Name     string  `db:"name"`
		Type     string  `db:"type"`
		Use      string  `db:"use"`
		Amount   float64 `db:"amount"`
		Unit     string  `db:"unit"`
		Duration int     `db:"duration"`
		Notes    string  `db:"notes"`
	}
)

// NewRecipeMisc maps the misc ingredient at position (from 1) of the recipe to
// its database row.
func NewRecipeMisc(recipeID int64, position int, m recipe.Misc) RecipeMisc {
	return RecipeMisc{
		RecipeID: recipeID,
		Position: position,
		Name:     m.Name,
		Type:     string(m.Type),
		Use:      string(m.Use),
		Amount:   m.Amount,
		Unit:     string(m.Unit),
		Duration: m.Time,
		Notes:    m.Notes,
	}
}

// ToDomain maps the database row back to its domain misc ingredient.
func (m RecipeMisc) ToDomain() recipe.Misc {
	return recipe.Misc{
		Name:   m.Name,
		Type:   recipe.MiscType(m.Type),
		Use:    recipe.MiscUse(m.Use),
		Amount: m.Amount,
		Unit:   recipe.MiscUnit(m.Unit),
		Time:   m.Duration,
		Notes:  m.Notes,
	}
}
