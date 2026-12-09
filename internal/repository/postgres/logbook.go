package postgres

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/jmoiron/sqlx"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

type (
	// LogbookRepository stores what is recorded for a batch in the
	// batch_step, batch_hop_addition, batch_misc_addition,
	// batch_measurement, batch_event, batch_incident, batch_incident_photo,
	// batch_carbonation, batch_packaging and batch_conditioning tables.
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

	return batch.Log{
		Steps:         steps,
		HopAdditions:  additions,
		MiscAdditions: miscAdditions,
		Measurements:  measurements,
		Events:        events,
		Incidents:     incidents,
		Carbonation:   carb,
		Packaging:     pkg,
		Conditioning:  cond,
	}, nil
}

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

// unknownBatch turns a foreign key violation, a row of a missing batch, into
// [usecase.ErrNotFound].
func unknownBatch(err error) error {
	if isForeignKeyViolation(err) {
		return usecase.ErrNotFound
	}

	return err
}
