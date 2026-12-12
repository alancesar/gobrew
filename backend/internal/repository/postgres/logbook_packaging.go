package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
)

// SaveCarbonation stores the carbonation of the batch, replacing any existing
// one. It returns an error wrapping [usecase.ErrNotFound] when no batch has
// the ID.
func (r *LogbookRepository) SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_carbonation (batch_id, method, pressure_bar, temperature_c, elevation_m,
		                               target_volumes, sugar, volume_l, days)
		VALUES (:batch_id, :method, :pressure_bar, :temperature_c, :elevation_m,
		        :target_volumes, :sugar, :volume_l, :days)
		ON CONFLICT (batch_id)
		DO UPDATE SET method = EXCLUDED.method, pressure_bar = EXCLUDED.pressure_bar,
		              temperature_c = EXCLUDED.temperature_c, elevation_m = EXCLUDED.elevation_m,
		              target_volumes = EXCLUDED.target_volumes, sugar = EXCLUDED.sugar,
		              volume_l = EXCLUDED.volume_l, days = EXCLUDED.days`,
		entity.NewBatchCarbonation(batchID, c))
	if err != nil {
		return fmt.Errorf("upsert carbonation: %w", unknownBatch(err))
	}

	return nil
}

// DeleteCarbonation removes the carbonation of the batch, or returns an error
// wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteCarbonation(ctx context.Context, batchID int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_carbonation WHERE batch_id = $1", batchID)
	if err != nil {
		return fmt.Errorf("delete carbonation: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete carbonation: %w", err)
	}

	return nil
}

// SavePackaging stores the packaging of the batch, replacing any existing one.
// It returns an error wrapping [usecase.ErrNotFound] when no batch has the ID.
func (r *LogbookRepository) SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_packaging (batch_id, keg_volume_l, bottle_count, bottle_size_l, losses_l, label)
		VALUES (:batch_id, :keg_volume_l, :bottle_count, :bottle_size_l, :losses_l, :label)
		ON CONFLICT (batch_id)
		DO UPDATE SET keg_volume_l = EXCLUDED.keg_volume_l, bottle_count = EXCLUDED.bottle_count,
		              bottle_size_l = EXCLUDED.bottle_size_l, losses_l = EXCLUDED.losses_l,
		              label = EXCLUDED.label`,
		entity.NewBatchPackaging(batchID, p))
	if err != nil {
		return fmt.Errorf("upsert packaging: %w", unknownBatch(err))
	}

	return nil
}

// DeletePackaging removes the packaging of the batch, or returns an error
// wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeletePackaging(ctx context.Context, batchID int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_packaging WHERE batch_id = $1", batchID)
	if err != nil {
		return fmt.Errorf("delete packaging: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete packaging: %w", err)
	}

	return nil
}

// SaveConditioning stores the conditioning of the batch, replacing any
// existing one. It returns an error wrapping [usecase.ErrNotFound] when no
// batch has the ID.
func (r *LogbookRepository) SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_conditioning (batch_id, days, temperature_c, ended_on, notes)
		VALUES (:batch_id, :days, :temperature_c, :ended_on, :notes)
		ON CONFLICT (batch_id)
		DO UPDATE SET days = EXCLUDED.days, temperature_c = EXCLUDED.temperature_c,
		              ended_on = EXCLUDED.ended_on, notes = EXCLUDED.notes`,
		entity.NewBatchConditioning(batchID, c))
	if err != nil {
		return fmt.Errorf("upsert conditioning: %w", unknownBatch(err))
	}

	return nil
}

// DeleteConditioning removes the conditioning of the batch, or returns an
// error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteConditioning(ctx context.Context, batchID int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_conditioning WHERE batch_id = $1", batchID)
	if err != nil {
		return fmt.Errorf("delete conditioning: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete conditioning: %w", err)
	}

	return nil
}

// SaveTasting stores the tasting evaluation of the batch, replacing any
// existing one. It returns an error wrapping [usecase.ErrNotFound] when no
// batch has the ID.
func (r *LogbookRepository) SaveTasting(ctx context.Context, batchID int64, t batch.Tasting) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO batch_tasting (batch_id, tasted_on, appearance, aroma, flavor, body, carbonation,
		                           overall, impressions, next_time)
		VALUES (:batch_id, :tasted_on, :appearance, :aroma, :flavor, :body, :carbonation,
		        :overall, :impressions, :next_time)
		ON CONFLICT (batch_id)
		DO UPDATE SET tasted_on = EXCLUDED.tasted_on, appearance = EXCLUDED.appearance,
		              aroma = EXCLUDED.aroma, flavor = EXCLUDED.flavor, body = EXCLUDED.body,
		              carbonation = EXCLUDED.carbonation, overall = EXCLUDED.overall,
		              impressions = EXCLUDED.impressions, next_time = EXCLUDED.next_time`,
		entity.NewBatchTasting(batchID, t))
	if err != nil {
		return fmt.Errorf("upsert tasting: %w", unknownBatch(err))
	}

	return nil
}

// DeleteTasting removes the tasting evaluation of the batch, or returns an
// error wrapping [usecase.ErrNotFound].
func (r *LogbookRepository) DeleteTasting(ctx context.Context, batchID int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch_tasting WHERE batch_id = $1", batchID)
	if err != nil {
		return fmt.Errorf("delete tasting: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete tasting: %w", err)
	}

	return nil
}

// carbonation returns the carbonation of the batch, or nil when none is
// recorded.
func (r *LogbookRepository) carbonation(ctx context.Context, batchID int64) (*batch.Carbonation, error) {
	var row entity.BatchCarbonation
	if err := r.db.GetContext(ctx, &row, `
		SELECT batch_id, method, pressure_bar, temperature_c, elevation_m,
		       target_volumes, sugar, volume_l, days
		FROM batch_carbonation
		WHERE batch_id = $1`, batchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // no carbonation recorded
		}

		return nil, fmt.Errorf("select carbonation: %w", err)
	}

	c := row.ToDomain()

	return &c, nil
}

// packaging returns the packaging of the batch, or nil when none is recorded.
func (r *LogbookRepository) packaging(ctx context.Context, batchID int64) (*batch.Packaging, error) {
	var row entity.BatchPackaging
	if err := r.db.GetContext(ctx, &row, `
		SELECT batch_id, keg_volume_l, bottle_count, bottle_size_l, losses_l, label
		FROM batch_packaging
		WHERE batch_id = $1`, batchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // no packaging recorded
		}

		return nil, fmt.Errorf("select packaging: %w", err)
	}

	p := row.ToDomain()

	return &p, nil
}

// conditioning returns the conditioning of the batch, or nil when none is
// recorded.
func (r *LogbookRepository) conditioning(ctx context.Context, batchID int64) (*batch.Conditioning, error) {
	var row entity.BatchConditioning
	if err := r.db.GetContext(ctx, &row, `
		SELECT batch_id, days, temperature_c, ended_on, notes
		FROM batch_conditioning
		WHERE batch_id = $1`, batchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // no conditioning recorded
		}

		return nil, fmt.Errorf("select conditioning: %w", err)
	}

	c := row.ToDomain()

	return &c, nil
}

// tasting returns the tasting evaluation of the batch, or nil when none is
// recorded.
func (r *LogbookRepository) tasting(ctx context.Context, batchID int64) (*batch.Tasting, error) {
	var row entity.BatchTasting
	if err := r.db.GetContext(ctx, &row, `
		SELECT batch_id, tasted_on, appearance, aroma, flavor, body, carbonation,
		       overall, impressions, next_time
		FROM batch_tasting
		WHERE batch_id = $1`, batchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // no tasting recorded
		}

		return nil, fmt.Errorf("select tasting: %w", err)
	}

	t := row.ToDomain()

	return &t, nil
}
