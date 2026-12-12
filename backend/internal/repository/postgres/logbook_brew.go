package postgres

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
)

// SaveStep stores the step, replacing the one of its stage. It returns an
// error wrapping [usecase.ErrNotFound] when no batch has the ID.
func (r *LogbookRepository) SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_step (batch_id, stage, started_at, completed_at)
		VALUES (:batch_id, :stage, :started_at, :completed_at)
		ON CONFLICT (batch_id, stage)
		DO UPDATE SET started_at = EXCLUDED.started_at, completed_at = EXCLUDED.completed_at`,
		entity.NewBatchStep(batchID, s))
	if err != nil {
		return fmt.Errorf("upsert step: %w", unknownBatch(err))
	}

	return nil
}

// DeleteStep removes the step of the stage, or returns an error wrapping
// [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_step WHERE batch_id = $1 AND stage = $2",
		batchID, string(stage))
	if err != nil {
		return fmt.Errorf("delete step: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete step: %w", err)
	}

	return nil
}

// SaveHopAddition stores the addition, replacing the one of its hop. It
// returns an error wrapping [usecase.ErrNotFound] when no batch has the ID.
func (r *LogbookRepository) SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_hop_addition (batch_id, hop_index, added_at)
		VALUES (:batch_id, :hop_index, :added_at)
		ON CONFLICT (batch_id, hop_index)
		DO UPDATE SET added_at = EXCLUDED.added_at`,
		entity.NewBatchHopAddition(batchID, a))
	if err != nil {
		return fmt.Errorf("upsert hop addition: %w", unknownBatch(err))
	}

	return nil
}

// DeleteHopAddition removes the addition of the hop, or returns an error
// wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteHopAddition(ctx context.Context, batchID int64, hop int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_hop_addition WHERE batch_id = $1 AND hop_index = $2",
		batchID, hop)
	if err != nil {
		return fmt.Errorf("delete hop addition: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete hop addition: %w", err)
	}

	return nil
}

// SaveMiscAddition stores the addition, replacing the one of its misc. It
// returns an error wrapping [usecase.ErrNotFound] when no batch has the ID.
func (r *LogbookRepository) SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_misc_addition (batch_id, misc_index, added_at)
		VALUES (:batch_id, :misc_index, :added_at)
		ON CONFLICT (batch_id, misc_index)
		DO UPDATE SET added_at = EXCLUDED.added_at`,
		entity.NewBatchMiscAddition(batchID, a))
	if err != nil {
		return fmt.Errorf("upsert misc addition: %w", unknownBatch(err))
	}

	return nil
}

// DeleteMiscAddition removes the addition of the misc, or returns an error
// wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_misc_addition WHERE batch_id = $1 AND misc_index = $2",
		batchID, misc)
	if err != nil {
		return fmt.Errorf("delete misc addition: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete misc addition: %w", err)
	}

	return nil
}

// CreateMeasurement stores the measurement, ignoring its ID, and returns the
// new ID. It returns an error wrapping [usecase.ErrNotFound] when no batch
// has the ID.
func (r *LogbookRepository) CreateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (int64, error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch_measurement (batch_id, stage, taken_at, point, description, volume_l,
		                               temperature_c, ph, gravity, gravity_unit)
		VALUES (:batch_id, :stage, :taken_at, :point, :description, :volume_l, :temperature_c, :ph,
		        :gravity, :gravity_unit)
		RETURNING id`, entity.NewBatchMeasurement(batchID, m))
	if err != nil {
		return 0, fmt.Errorf("bind measurement: %w", err)
	}

	var id int64
	if err := r.db.QueryRowxContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert measurement: %w", unknownBatch(err))
	}

	return id, nil
}

// UpdateMeasurement replaces the measurement of the batch with the ID of m,
// or returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	result, err := r.db.NamedExecContext(ctx, `
		UPDATE batch_measurement
		SET stage = :stage, taken_at = :taken_at, point = :point, description = :description,
		    volume_l = :volume_l, temperature_c = :temperature_c, ph = :ph, gravity = :gravity,
		    gravity_unit = :gravity_unit
		WHERE id = :id AND batch_id = :batch_id`, entity.NewBatchMeasurement(batchID, m))
	if err != nil {
		return fmt.Errorf("update measurement: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update measurement: %w", err)
	}

	return nil
}

// DeleteMeasurement removes the measurement of the batch with the ID, or
// returns an error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteMeasurement(ctx context.Context, batchID, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_measurement WHERE id = $1 AND batch_id = $2", id, batchID)
	if err != nil {
		return fmt.Errorf("delete measurement: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete measurement: %w", err)
	}

	return nil
}

// steps returns the brew-day steps of the batch, in brew-day order.
func (r *LogbookRepository) steps(ctx context.Context, batchID int64) ([]batch.StepLog, error) {
	var rows []entity.BatchStep
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT batch_id, stage, started_at, completed_at
		FROM batch_step
		WHERE batch_id = $1`, batchID); err != nil {
		return nil, fmt.Errorf("select steps: %w", err)
	}

	steps := make([]batch.StepLog, len(rows))
	for i, row := range rows {
		steps[i] = row.ToDomain()
	}

	slices.SortFunc(steps, func(a, b batch.StepLog) int {
		return cmp.Compare(slices.Index(batch.BrewDay, a.Stage), slices.Index(batch.BrewDay, b.Stage))
	})

	return steps, nil
}

// hopAdditions returns the boil hop additions of the batch, by hop index.
func (r *LogbookRepository) hopAdditions(ctx context.Context, batchID int64) ([]batch.HopAddition, error) {
	var rows []entity.BatchHopAddition
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT batch_id, hop_index, added_at
		FROM batch_hop_addition
		WHERE batch_id = $1
		ORDER BY hop_index`, batchID); err != nil {
		return nil, fmt.Errorf("select hop additions: %w", err)
	}

	additions := make([]batch.HopAddition, len(rows))
	for i, row := range rows {
		additions[i] = row.ToDomain()
	}

	return additions, nil
}

// miscAdditions returns the boil misc additions of the batch, by misc index.
func (r *LogbookRepository) miscAdditions(ctx context.Context, batchID int64) ([]batch.MiscAddition, error) {
	var rows []entity.BatchMiscAddition
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT batch_id, misc_index, added_at
		FROM batch_misc_addition
		WHERE batch_id = $1
		ORDER BY misc_index`, batchID); err != nil {
		return nil, fmt.Errorf("select misc additions: %w", err)
	}

	additions := make([]batch.MiscAddition, len(rows))
	for i, row := range rows {
		additions[i] = row.ToDomain()
	}

	return additions, nil
}

// measurements returns the measurements of the batch, by time then ID.
func (r *LogbookRepository) measurements(ctx context.Context, batchID int64) ([]batch.Measurement, error) {
	var rows []entity.BatchMeasurement
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, batch_id, stage, taken_at, point, description, volume_l, temperature_c, ph,
		       gravity, gravity_unit
		FROM batch_measurement
		WHERE batch_id = $1
		ORDER BY taken_at, id`, batchID); err != nil {
		return nil, fmt.Errorf("select measurements: %w", err)
	}

	measurements := make([]batch.Measurement, len(rows))
	for i, row := range rows {
		measurements[i] = row.ToDomain()
	}

	return measurements, nil
}
