package entity

import (
	"database/sql"
	"time"

	"gobrew/pkg/batch"
)

type (
	// BatchStep is the database row of the batch_step table.
	BatchStep struct {
		BatchID     int64        `db:"batch_id"`
		Stage       string       `db:"stage"`
		StartedAt   time.Time    `db:"started_at"`
		CompletedAt sql.NullTime `db:"completed_at"`
	}
)

// NewBatchStep maps the step of the batch to its database row; a zero
// completion time is NULL.
func NewBatchStep(batchID int64, s batch.StepLog) BatchStep {
	return BatchStep{
		BatchID:     batchID,
		Stage:       string(s.Stage),
		StartedAt:   s.StartedAt,
		CompletedAt: sql.NullTime{Time: s.CompletedAt, Valid: !s.CompletedAt.IsZero()},
	}
}

// ToDomain maps the database row back to its domain step log.
func (s BatchStep) ToDomain() batch.StepLog {
	d := batch.StepLog{Stage: batch.Stage(s.Stage), StartedAt: s.StartedAt}
	if s.CompletedAt.Valid {
		d.CompletedAt = s.CompletedAt.Time
	}

	return d
}
