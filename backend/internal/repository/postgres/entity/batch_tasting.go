package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
)

type (
	// BatchTasting is the database row of the batch_tasting table.
	BatchTasting struct {
		BatchID     int64           `db:"batch_id"`
		TastedOn    sql.NullTime    `db:"tasted_on"`
		Appearance  sql.NullFloat64 `db:"appearance"`
		Aroma       sql.NullFloat64 `db:"aroma"`
		Flavor      sql.NullFloat64 `db:"flavor"`
		Body        sql.NullFloat64 `db:"body"`
		Carbonation sql.NullFloat64 `db:"carbonation"`
		Overall     sql.NullFloat64 `db:"overall"`
		Impressions string          `db:"impressions"`
		NextTime    string          `db:"next_time"`
	}
)

// NewBatchTasting maps the tasting evaluation of the batch to its database
// row; zero date and omitted scores are NULL, while explicit 0 scores remain
// non-NULL.
func NewBatchTasting(batchID int64, t batch.Tasting) BatchTasting {
	return BatchTasting{
		BatchID:     batchID,
		TastedOn:    nullDate(t.TastedOn),
		Appearance:  nullFloatPtr(t.Appearance),
		Aroma:       nullFloatPtr(t.Aroma),
		Flavor:      nullFloatPtr(t.Flavor),
		Body:        nullFloatPtr(t.Body),
		Carbonation: nullFloatPtr(t.Carbonation),
		Overall:     nullFloatPtr(t.Overall),
		Impressions: t.Impressions,
		NextTime:    t.NextTime,
	}
}

// ToDomain maps the database row back to its domain tasting evaluation.
func (t BatchTasting) ToDomain() batch.Tasting {
	return batch.Tasting{
		TastedOn:    dateOf(t.TastedOn),
		Appearance:  floatPtr(t.Appearance),
		Aroma:       floatPtr(t.Aroma),
		Flavor:      floatPtr(t.Flavor),
		Body:        floatPtr(t.Body),
		Carbonation: floatPtr(t.Carbonation),
		Overall:     floatPtr(t.Overall),
		Impressions: t.Impressions,
		NextTime:    t.NextTime,
	}
}
