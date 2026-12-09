package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
)

type (
	// Batch is the database row of the batch table.
	Batch struct {
		ID          int64        `db:"id"`
		RecipeID    int64        `db:"recipe_id"`
		Number      int          `db:"number"`
		PlannedOn   sql.NullTime `db:"planned_on"`
		BrewedOn    sql.NullTime `db:"brewed_on"`
		PackagedOn  sql.NullTime `db:"packaged_on"`
		CompletedOn sql.NullTime `db:"completed_on"`
		Notes       string       `db:"notes"`

		IngredientsBought bool          `db:"ingredients_bought"`
		StarterReady      bool          `db:"starter_ready"`
		EstimatedCost     sql.NullInt64 `db:"estimated_cost_cents"`

		WortCorrection sql.NullFloat64 `db:"wort_correction"`
	}
)

// NewBatch maps b to its database row; zero dates, cost and wort correction
// factor are NULL.
func NewBatch(b batch.Batch) Batch {
	return Batch{
		ID:          b.ID,
		RecipeID:    b.RecipeID,
		Number:      b.Number,
		PlannedOn:   nullDate(b.PlannedOn),
		BrewedOn:    nullDate(b.BrewedOn),
		PackagedOn:  nullDate(b.PackagedOn),
		CompletedOn: nullDate(b.CompletedOn),
		Notes:       b.Notes,

		IngredientsBought: b.IngredientsBought,
		StarterReady:      b.StarterReady,
		EstimatedCost:     nullPositiveInt(b.EstimatedCost),

		WortCorrection: nullPositive(b.WortCorrection),
	}
}

// ToDomain maps the database row back to its domain batch.
func (b Batch) ToDomain() batch.Batch {
	return batch.Batch{
		ID:          b.ID,
		RecipeID:    b.RecipeID,
		Number:      b.Number,
		PlannedOn:   dateOf(b.PlannedOn),
		BrewedOn:    dateOf(b.BrewedOn),
		PackagedOn:  dateOf(b.PackagedOn),
		CompletedOn: dateOf(b.CompletedOn),
		Notes:       b.Notes,

		IngredientsBought: b.IngredientsBought,
		StarterReady:      b.StarterReady,
		EstimatedCost:     b.EstimatedCost.Int64,

		WortCorrection: b.WortCorrection.Float64,
	}
}
