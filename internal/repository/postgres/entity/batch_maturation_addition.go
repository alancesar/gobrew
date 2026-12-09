package entity

import (
	"database/sql"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

type (
	// BatchMaturationAddition is the database row of the
	// batch_maturation_addition table.
	BatchMaturationAddition struct {
		ID        int64           `db:"id"`
		BatchID   int64           `db:"batch_id"`
		MiscIndex sql.NullInt64   `db:"misc_index"`
		Name      string          `db:"name"`
		Amount    sql.NullFloat64 `db:"amount"`
		Unit      sql.NullString  `db:"unit"`
		AddedAt   time.Time       `db:"added_at"`
		RemovedAt sql.NullTime    `db:"removed_at"`
		Notes     string          `db:"notes"`
	}
)

// NewBatchMaturationAddition maps the maturation addition of the batch to its
// database row; omitted misc, amount, unit and removal time are NULL.
func NewBatchMaturationAddition(batchID int64, a batch.MaturationAddition) BatchMaturationAddition {
	row := BatchMaturationAddition{
		ID:        a.ID,
		BatchID:   batchID,
		Name:      a.Name,
		Amount:    nullPositive(a.Amount),
		Unit:      nullString(string(a.Unit)),
		AddedAt:   a.AddedAt,
		RemovedAt: sql.NullTime{Time: a.RemovedAt, Valid: !a.RemovedAt.IsZero()},
		Notes:     a.Notes,
	}

	if a.Misc != nil {
		row.MiscIndex = sql.NullInt64{Int64: int64(*a.Misc), Valid: true}
	}

	return row
}

// ToDomain maps the database row back to its domain maturation addition.
func (a BatchMaturationAddition) ToDomain() batch.MaturationAddition {
	d := batch.MaturationAddition{
		ID:        a.ID,
		Name:      a.Name,
		Amount:    a.Amount.Float64,
		Unit:      recipe.MiscUnit(a.Unit.String),
		AddedAt:   a.AddedAt,
		RemovedAt: a.RemovedAt.Time,
		Notes:     a.Notes,
	}

	if a.MiscIndex.Valid {
		i := int(a.MiscIndex.Int64)
		d.Misc = &i
	}

	return d
}
