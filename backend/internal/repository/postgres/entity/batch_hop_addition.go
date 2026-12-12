package entity

import (
	"time"

	"gobrew/pkg/batch"
)

type (
	// BatchHopAddition is the database row of the batch_hop_addition table.
	BatchHopAddition struct {
		BatchID  int64     `db:"batch_id"`
		HopIndex int       `db:"hop_index"`
		AddedAt  time.Time `db:"added_at"`
	}
)

// NewBatchHopAddition maps the hop addition of the batch to its database row.
func NewBatchHopAddition(batchID int64, a batch.HopAddition) BatchHopAddition {
	return BatchHopAddition{BatchID: batchID, HopIndex: a.Hop, AddedAt: a.AddedAt}
}

// ToDomain maps the database row back to its domain hop addition.
func (a BatchHopAddition) ToDomain() batch.HopAddition {
	return batch.HopAddition{Hop: a.HopIndex, AddedAt: a.AddedAt}
}
