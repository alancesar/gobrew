package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

type (
	// LogbookRepository stores what is recorded for a batch in the
	// batch_step, batch_hop_addition, batch_misc_addition,
	// batch_measurement, batch_event, batch_maturation,
	// batch_maturation_addition, batch_incident, batch_incident_photo,
	// batch_carbonation, batch_packaging, batch_conditioning and
	// batch_tasting tables.
	LogbookRepository struct {
		db *sqlx.DB
	}
)

// NewLogbookRepository returns the repository on db.
func NewLogbookRepository(db *sqlx.DB) *LogbookRepository {
	return &LogbookRepository{db: db}
}

// Get returns the log of the batch: the steps in brew-day order, the hop
// additions by hop, the measurements by time, then ID, and the events by
// planned start day, then ID, and the incidents by time, then ID, each with
// its photos by ID. It returns an error wrapping [usecase.ErrNotFound] when
// no batch has the ID.
func (r *LogbookRepository) Get(ctx context.Context, batchID int64) (batch.Log, error) {
	var exists bool
	if err := r.db.GetContext(ctx, &exists, "SELECT EXISTS (SELECT 1 FROM batch WHERE id = $1)", batchID); err != nil {
		return batch.Log{}, fmt.Errorf("select batch: %w", err)
	}

	if !exists {
		return batch.Log{}, fmt.Errorf("select batch: %w", usecase.ErrNotFound)
	}

	steps, err := r.steps(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	additions, err := r.hopAdditions(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	miscAdditions, err := r.miscAdditions(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	measurements, err := r.measurements(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	events, err := r.events(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	mat, err := r.maturation(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	matAdditions, err := r.maturationAdditions(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	incidents, err := r.incidents(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	carb, err := r.carbonation(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	pkg, err := r.packaging(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	cond, err := r.conditioning(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	tasting, err := r.tasting(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	return batch.Log{
		Steps:               steps,
		HopAdditions:        additions,
		MiscAdditions:       miscAdditions,
		Measurements:        measurements,
		Events:              events,
		Maturation:          mat,
		MaturationAdditions: matAdditions,
		Incidents:           incidents,
		Carbonation:         carb,
		Packaging:           pkg,
		Conditioning:        cond,
		Tasting:             tasting,
	}, nil
}

// unknownBatch turns a foreign key violation, a row of a missing batch, into
// [usecase.ErrNotFound].
func unknownBatch(err error) error {
	if isForeignKeyViolation(err) {
		return usecase.ErrNotFound
	}

	return err
}
