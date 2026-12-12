package postgres

import (
	"context"
	"fmt"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
)

// CreateIncident stores the incident, ignoring its ID and photos, and
// returns the new ID. It returns an error wrapping [usecase.ErrNotFound] when
// no batch has the ID.
func (r *LogbookRepository) CreateIncident(ctx context.Context, batchID int64, i batch.Incident) (int64, error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch_incident (batch_id, stage, occurred_at, title, description, severity)
		VALUES (:batch_id, :stage, :occurred_at, :title, :description, :severity)
		RETURNING id`, entity.NewBatchIncident(batchID, i))
	if err != nil {
		return 0, fmt.Errorf("bind incident: %w", err)
	}

	var id int64
	if err := r.db.QueryRowxContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert incident: %w", unknownBatch(err))
	}

	return id, nil
}

// UpdateIncident replaces the incident of the batch with the ID of i,
// keeping its photos, or returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) UpdateIncident(ctx context.Context, batchID int64, i batch.Incident) error {
	result, err := r.db.NamedExecContext(ctx, `
		UPDATE batch_incident
		SET stage = :stage, occurred_at = :occurred_at, title = :title, description = :description,
		    severity = :severity
		WHERE id = :id AND batch_id = :batch_id`, entity.NewBatchIncident(batchID, i))
	if err != nil {
		return fmt.Errorf("update incident: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update incident: %w", err)
	}

	return nil
}

// DeleteIncident removes the incident of the batch with the ID, with its
// photos, or returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteIncident(ctx context.Context, batchID, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_incident WHERE id = $1 AND batch_id = $2", id, batchID)
	if err != nil {
		return fmt.Errorf("delete incident: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete incident: %w", err)
	}

	return nil
}

// CreatePhoto stores the photo of the incident of the batch, ignoring its
// ID, and returns the new ID. It returns an error wrapping
// [usecase.ErrNotFound] when the batch has no incident with the ID.
func (r *LogbookRepository) CreatePhoto(ctx context.Context, batchID, incidentID int64, p batch.Photo) (int64, error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch_incident_photo (incident_id, object_key, content_type, uploaded_at)
		SELECT id, :object_key, :content_type, :uploaded_at
		FROM batch_incident
		WHERE id = :incident_id AND batch_id = :batch_id
		RETURNING id`, entity.NewBatchIncidentPhoto(batchID, incidentID, p))
	if err != nil {
		return 0, fmt.Errorf("bind photo: %w", err)
	}

	var id int64
	if err := r.db.QueryRowxContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert photo: %w", notFound(err))
	}

	return id, nil
}

// DeletePhoto removes the photo of the incident of the batch with the ID, or
// returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeletePhoto(ctx context.Context, batchID, incidentID, id int64) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM batch_incident_photo p
		USING batch_incident i
		WHERE p.id = $1 AND p.incident_id = $2 AND i.id = p.incident_id AND i.batch_id = $3`,
		id, incidentID, batchID)
	if err != nil {
		return fmt.Errorf("delete photo: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete photo: %w", err)
	}

	return nil
}

// incidents returns the incidents of the batch by time, then ID, each with
// its photos by ID.
func (r *LogbookRepository) incidents(ctx context.Context, batchID int64) ([]batch.Incident, error) {
	var rows []entity.BatchIncident
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, batch_id, stage, occurred_at, title, description, severity
		FROM batch_incident
		WHERE batch_id = $1
		ORDER BY occurred_at, id`, batchID); err != nil {
		return nil, fmt.Errorf("select incidents: %w", err)
	}

	var photos []entity.BatchIncidentPhoto
	if err := r.db.SelectContext(ctx, &photos, `
		SELECT p.id, i.batch_id, p.incident_id, p.object_key, p.content_type, p.uploaded_at
		FROM batch_incident_photo p
		JOIN batch_incident i ON i.id = p.incident_id
		WHERE i.batch_id = $1
		ORDER BY p.id`, batchID); err != nil {
		return nil, fmt.Errorf("select incident photos: %w", err)
	}

	byIncident := map[int64][]batch.Photo{}
	for _, row := range photos {
		byIncident[row.IncidentID] = append(byIncident[row.IncidentID], row.ToDomain())
	}

	incidents := make([]batch.Incident, len(rows))

	for i, row := range rows {
		incidents[i] = row.ToDomain()
		incidents[i].Photos = byIncident[row.ID]
	}

	return incidents, nil
}
