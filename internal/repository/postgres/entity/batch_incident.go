package entity

import (
	"time"

	"gobrew/pkg/batch"
)

type (
	// BatchIncident is the database row of the batch_incident table.
	BatchIncident struct {
		ID          int64     `db:"id"`
		BatchID     int64     `db:"batch_id"`
		Stage       string    `db:"stage"`
		OccurredAt  time.Time `db:"occurred_at"`
		Title       string    `db:"title"`
		Description string    `db:"description"`
		Severity    string    `db:"severity"`
	}
)

// NewBatchIncident maps the incident of the batch to its database row, without
// its photos.
func NewBatchIncident(batchID int64, i batch.Incident) BatchIncident {
	return BatchIncident{
		ID:          i.ID,
		BatchID:     batchID,
		Stage:       string(i.Stage),
		OccurredAt:  i.OccurredAt,
		Title:       i.Title,
		Description: i.Description,
		Severity:    string(i.Severity),
	}
}

// ToDomain maps the database row back to its domain incident.
func (i BatchIncident) ToDomain() batch.Incident {
	return batch.Incident{
		ID:          i.ID,
		Stage:       batch.Stage(i.Stage),
		OccurredAt:  i.OccurredAt,
		Title:       i.Title,
		Description: i.Description,
		Severity:    batch.Severity(i.Severity),
	}
}
