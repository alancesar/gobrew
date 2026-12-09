package entity

import (
	"time"

	"gobrew/pkg/batch"
)

type (
	// BatchMiscAddition is the database row of the batch_misc_addition table.
	BatchMiscAddition struct {
		BatchID   int64     `db:"batch_id"`
		MiscIndex int       `db:"misc_index"`
		AddedAt   time.Time `db:"added_at"`
	}
)

// NewBatchMiscAddition maps the misc addition of the batch to its database row.
func NewBatchMiscAddition(batchID int64, a batch.MiscAddition) BatchMiscAddition {
	return BatchMiscAddition{BatchID: batchID, MiscIndex: a.Misc, AddedAt: a.AddedAt}
}

// ToDomain maps the database row back to its domain misc addition.
func (a BatchMiscAddition) ToDomain() batch.MiscAddition {
	return batch.MiscAddition{Misc: a.MiscIndex, AddedAt: a.AddedAt}
}
