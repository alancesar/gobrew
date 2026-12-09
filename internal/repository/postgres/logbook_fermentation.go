package postgres

import (
	"context"
	"database/sql"
	"errors"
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

// SaveMaturation stores the maturation of the batch, replacing any existing
// one. It returns an error wrapping [usecase.ErrNotFound] when no batch has
// the ID.
func (r *LogbookRepository) SaveMaturation(ctx context.Context, batchID int64, m batch.Maturation) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_maturation (batch_id, vessel, barrel, started_on, days, temperature_c, ended_on, notes)
		VALUES (:batch_id, :vessel, :barrel, :started_on, :days, :temperature_c, :ended_on, :notes)
		ON CONFLICT (batch_id)
		DO UPDATE SET vessel = EXCLUDED.vessel, barrel = EXCLUDED.barrel,
		              started_on = EXCLUDED.started_on, days = EXCLUDED.days,
		              temperature_c = EXCLUDED.temperature_c, ended_on = EXCLUDED.ended_on,
		              notes = EXCLUDED.notes`,
		entity.NewBatchMaturation(batchID, m))
	if err != nil {
		return fmt.Errorf("upsert maturation: %w", unknownBatch(err))
	}

	return nil
}

// DeleteMaturation removes the maturation of the batch, or returns an error
// wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteMaturation(ctx context.Context, batchID int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_maturation WHERE batch_id = $1", batchID)
	if err != nil {
		return fmt.Errorf("delete maturation: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete maturation: %w", err)
	}

	return nil
}

// CreateMaturationAddition stores the maturation addition, ignoring its ID,
// and returns the new ID. It returns an error wrapping [usecase.ErrNotFound]
// when no batch has the ID.
func (r *LogbookRepository) CreateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) (int64, error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch_maturation_addition (batch_id, misc_index, name, amount, unit, added_at, removed_at, notes)
		VALUES (:batch_id, :misc_index, :name, :amount, :unit, :added_at, :removed_at, :notes)
		RETURNING id`, entity.NewBatchMaturationAddition(batchID, a))
	if err != nil {
		return 0, fmt.Errorf("bind maturation addition: %w", err)
	}

	var id int64
	if err := r.db.QueryRowxContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert maturation addition: %w", unknownBatch(err))
	}

	return id, nil
}

// UpdateMaturationAddition replaces the maturation addition of the batch with
// the ID of a, or returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) UpdateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error {
	result, err := r.db.NamedExecContext(ctx, `
		UPDATE batch_maturation_addition
		SET misc_index = :misc_index, name = :name, amount = :amount, unit = :unit,
		    added_at = :added_at, removed_at = :removed_at, notes = :notes
		WHERE id = :id AND batch_id = :batch_id`, entity.NewBatchMaturationAddition(batchID, a))
	if err != nil {
		return fmt.Errorf("update maturation addition: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update maturation addition: %w", err)
	}

	return nil
}

// DeleteMaturationAddition removes the maturation addition of the batch with
// the ID, or returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteMaturationAddition(ctx context.Context, batchID, id int64) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM batch_maturation_addition WHERE id = $1 AND batch_id = $2", id, batchID)
	if err != nil {
		return fmt.Errorf("delete maturation addition: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete maturation addition: %w", err)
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

// maturation returns the maturation of the batch, or nil when none is
// recorded.
func (r *LogbookRepository) maturation(ctx context.Context, batchID int64) (*batch.Maturation, error) {
	var row entity.BatchMaturation
	if err := r.db.GetContext(ctx, &row, `
		SELECT batch_id, vessel, barrel, started_on, days, temperature_c, ended_on, notes
		FROM batch_maturation
		WHERE batch_id = $1`, batchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // no maturation recorded
		}

		return nil, fmt.Errorf("select maturation: %w", err)
	}

	m := row.ToDomain()

	return &m, nil
}

// maturationAdditions returns the maturation additions of the batch, by
// addition time then ID.
func (r *LogbookRepository) maturationAdditions(ctx context.Context, batchID int64) ([]batch.MaturationAddition, error) {
	var rows []entity.BatchMaturationAddition
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, batch_id, misc_index, name, amount, unit, added_at, removed_at, notes
		FROM batch_maturation_addition
		WHERE batch_id = $1
		ORDER BY added_at, id`, batchID); err != nil {
		return nil, fmt.Errorf("select maturation additions: %w", err)
	}

	additions := make([]batch.MaturationAddition, len(rows))
	for i, row := range rows {
		additions[i] = row.ToDomain()
	}

	return additions, nil
}
