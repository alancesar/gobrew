package postgres

import (
	"context"
	"fmt"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
)

// CreateEvent stores the event, ignoring its ID, and returns the new ID. It
// returns an error wrapping [usecase.ErrNotFound] when no batch has the ID.
func (r *LogbookRepository) CreateEvent(ctx context.Context, batchID int64, e batch.Event) (int64, error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch_event (batch_id, kind, start_day, end_day, started_at, ended_at, description,
		                         temperature_c, hop_index, yeast_g, generation, hydrated)
		VALUES (:batch_id, :kind, :start_day, :end_day, :started_at, :ended_at, :description,
		        :temperature_c, :hop_index, :yeast_g, :generation, :hydrated)
		RETURNING id`, entity.NewBatchEvent(batchID, e))
	if err != nil {
		return 0, fmt.Errorf("bind event: %w", err)
	}

	var id int64
	if err := r.db.QueryRowxContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert event: %w", unknownBatch(err))
	}

	return id, nil
}

// UpdateEvent replaces the event of the batch with the ID of e, or returns
// an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	result, err := r.db.NamedExecContext(ctx, `
		UPDATE batch_event
		SET kind = :kind, start_day = :start_day, end_day = :end_day, started_at = :started_at,
		    ended_at = :ended_at, description = :description, temperature_c = :temperature_c,
		    hop_index = :hop_index, yeast_g = :yeast_g, generation = :generation, hydrated = :hydrated
		WHERE id = :id AND batch_id = :batch_id`, entity.NewBatchEvent(batchID, e))
	if err != nil {
		return fmt.Errorf("update event: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update event: %w", err)
	}

	return nil
}

// DeleteEvent removes the event of the batch with the ID, or returns an
// error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteEvent(ctx context.Context, batchID, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_event WHERE id = $1 AND batch_id = $2", id, batchID)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete event: %w", err)
	}

	return nil
}

// events returns the events of the batch, by planned start day then ID.
func (r *LogbookRepository) events(ctx context.Context, batchID int64) ([]batch.Event, error) {
	var rows []entity.BatchEvent
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, batch_id, kind, start_day, end_day, started_at, ended_at, description, temperature_c,
		       hop_index, yeast_g, generation, hydrated
		FROM batch_event
		WHERE batch_id = $1
		ORDER BY start_day, id`, batchID); err != nil {
		return nil, fmt.Errorf("select events: %w", err)
	}

	events := make([]batch.Event, len(rows))
	for i, row := range rows {
		events[i] = row.ToDomain()
	}

	return events, nil
}
