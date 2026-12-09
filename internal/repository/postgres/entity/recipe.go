package entity

import (
	"database/sql"

	"gobrew/pkg/recipe"
)

type (
	// Recipe is the database row of the recipe table, joined with its
	// equipment profile name and style ranges on reads.
	Recipe struct {
		ID int64 `db:"id"`
		// OriginID is NULL in version 1 when inserted, and read as the
		// first version's ID.
		OriginID    sql.NullInt64  `db:"origin_id"`
		Version     int            `db:"version"`
		Name        string         `db:"name"`
		Notes       string         `db:"notes"`
		StyleID     sql.NullInt64  `db:"style_id"`
		ProfileID   sql.NullInt64  `db:"equipment_profile_id"`
		ProfileName sql.NullString `db:"equipment_profile_name"`
		Equipment
		Style
	}
)

// NewRecipe maps rec to its database row, with styleID as its style.
func NewRecipe(rec recipe.Recipe, styleID sql.NullInt64) Recipe {
	return Recipe{
		ID:        rec.ID,
		Name:      rec.Name,
		Notes:     rec.Notes,
		StyleID:   styleID,
		ProfileID: sql.NullInt64{Int64: rec.Equipment.ID, Valid: rec.Equipment.ID != 0},
		Equipment: newEquipment(rec.Equipment),
	}
}

// ToDomain maps the database row back to its domain recipe, without its
// ingredients.
func (r Recipe) ToDomain() recipe.Recipe {
	return recipe.Recipe{
		ID:        r.ID,
		Origin:    r.OriginID.Int64,
		Version:   r.Version,
		Name:      r.Name,
		Style:     r.Style.toDomain(),
		Equipment: r.Equipment.toDomain(r.ProfileID.Int64, r.ProfileName.String),
		Notes:     r.Notes,
	}
}
