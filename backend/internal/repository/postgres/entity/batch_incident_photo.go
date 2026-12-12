package entity

import (
	"time"

	"gobrew/pkg/batch"
)

type (
	// BatchIncidentPhoto is the database row of the batch_incident_photo table.
	BatchIncidentPhoto struct {
		ID          int64     `db:"id"`
		BatchID     int64     `db:"batch_id"`
		IncidentID  int64     `db:"incident_id"`
		Key         string    `db:"object_key"`
		ContentType string    `db:"content_type"`
		UploadedAt  time.Time `db:"uploaded_at"`
	}
)

// NewBatchIncidentPhoto maps the photo of the incident of the batch to its
// database row.
func NewBatchIncidentPhoto(batchID, incidentID int64, p batch.Photo) BatchIncidentPhoto {
	return BatchIncidentPhoto{
		ID:          p.ID,
		BatchID:     batchID,
		IncidentID:  incidentID,
		Key:         p.Key,
		ContentType: p.ContentType,
		UploadedAt:  p.UploadedAt,
	}
}

// ToDomain maps the database row back to its domain photo.
func (p BatchIncidentPhoto) ToDomain() batch.Photo {
	return batch.Photo{ID: p.ID, Key: p.Key, ContentType: p.ContentType, UploadedAt: p.UploadedAt}
}
