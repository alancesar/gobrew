package usecase

import (
	"context"
	"fmt"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

type (
	// LogbookRepository stores what is recorded for a batch. Each method
	// returns an error wrapping [ErrNotFound] when no batch has the ID.
	LogbookRepository interface {
		// Get returns the log of the batch: the steps in brew-day order, the
		// hop additions by hop and the measurements by time. A batch with
		// nothing recorded gives an empty log.
		Get(ctx context.Context, batchID int64) (batch.Log, error)
		// SaveStep stores the step, replacing the one of its stage.
		SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error
		// DeleteStep removes the step of the stage, or returns an error
		// wrapping [ErrNotFound].
		DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error
		// SaveHopAddition stores the addition, replacing the one of its hop.
		SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error
		// DeleteHopAddition removes the addition of the hop, or returns an
		// error wrapping [ErrNotFound].
		DeleteHopAddition(ctx context.Context, batchID int64, hop int) error
		// CreateMeasurement stores the measurement, ignoring its ID, and
		// returns the new ID.
		CreateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (int64, error)
		// UpdateMeasurement replaces the measurement of the batch with the ID
		// of m, or returns an error wrapping [ErrNotFound].
		UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error
		// DeleteMeasurement removes the measurement of the batch with the ID,
		// or returns an error wrapping [ErrNotFound].
		DeleteMeasurement(ctx context.Context, batchID, id int64) error
		// CreateEvent stores the event, ignoring its ID, and returns the new
		// ID.
		CreateEvent(ctx context.Context, batchID int64, e batch.Event) (int64, error)
		// UpdateEvent replaces the event of the batch with the ID of e, or
		// returns an error wrapping [ErrNotFound].
		UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error
		// DeleteEvent removes the event of the batch with the ID, or returns
		// an error wrapping [ErrNotFound].
		DeleteEvent(ctx context.Context, batchID, id int64) error
	}

	// Logbook records what happens to a batch and compares it with its
	// recipe.
	Logbook struct {
		logs    LogbookRepository
		batches BatchRepository
		recipes RecipeRepository
	}
)

// NewLogbook returns the logbook use case on the repositories.
func NewLogbook(logs LogbookRepository, batches BatchRepository, recipes RecipeRepository) *Logbook {
	return &Logbook{logs: logs, batches: batches, recipes: recipes}
}

// Get returns the log of the batch, or an error wrapping [ErrNotFound].
func (u *Logbook) Get(ctx context.Context, batchID int64) (batch.Log, error) {
	log, err := u.logs.Get(ctx, batchID)
	if err != nil {
		return batch.Log{}, fmt.Errorf("get log of batch %d: %w", batchID, err)
	}

	return log, nil
}

// SaveStep validates the step and stores it, replacing the one of its
// stage. It returns the error of [batch.StepLog.Validate], or an error
// wrapping [ErrNotFound].
func (u *Logbook) SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error {
	if err := s.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveStep(ctx, batchID, s); err != nil {
		return fmt.Errorf("save step %s of batch %d: %w", s.Stage, batchID, err)
	}

	return nil
}

// DeleteStep removes the step of the stage, or returns an error wrapping
// [ErrNotFound].
func (u *Logbook) DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error {
	if err := u.logs.DeleteStep(ctx, batchID, stage); err != nil {
		return fmt.Errorf("delete step %s of batch %d: %w", stage, batchID, err)
	}

	return nil
}

// SaveHopAddition validates the addition against the recipe the batch brews
// and stores it, replacing the one of its hop. It returns the error of
// [batch.HopAddition.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := a.Validate(rec); err != nil {
		return err
	}

	if err := u.logs.SaveHopAddition(ctx, batchID, a); err != nil {
		return fmt.Errorf("save hop addition %d of batch %d: %w", a.Hop, batchID, err)
	}

	return nil
}

// DeleteHopAddition removes the addition of the hop, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteHopAddition(ctx context.Context, batchID int64, hop int) error {
	if err := u.logs.DeleteHopAddition(ctx, batchID, hop); err != nil {
		return fmt.Errorf("delete hop addition %d of batch %d: %w", hop, batchID, err)
	}

	return nil
}

// AddMeasurement validates the measurement and stores it. It returns the
// measurement with its new ID, the error of [batch.Measurement.Validate] or
// [batch.Log.ValidatePoint], or an error wrapping [ErrNotFound].
func (u *Logbook) AddMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (batch.Measurement, error) {
	if err := u.validateMeasurement(ctx, batchID, m); err != nil {
		return batch.Measurement{}, err
	}

	id, err := u.logs.CreateMeasurement(ctx, batchID, m)
	if err != nil {
		return batch.Measurement{}, fmt.Errorf("create measurement of batch %d: %w", batchID, err)
	}

	m.ID = id

	return m, nil
}

// UpdateMeasurement validates the measurement and replaces the stored one
// with its ID. It returns the error of [batch.Measurement.Validate] or
// [batch.Log.ValidatePoint], or an error wrapping [ErrNotFound] when the
// batch has no measurement with the ID (or the ID is zero).
func (u *Logbook) UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	if m.ID == 0 {
		return fmt.Errorf("update measurement of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := u.validateMeasurement(ctx, batchID, m); err != nil {
		return err
	}

	if err := u.logs.UpdateMeasurement(ctx, batchID, m); err != nil {
		return fmt.Errorf("update measurement %d of batch %d: %w", m.ID, batchID, err)
	}

	return nil
}

// DeleteMeasurement removes the measurement of the batch with the ID, or
// returns an error wrapping [ErrNotFound].
func (u *Logbook) DeleteMeasurement(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteMeasurement(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete measurement %d of batch %d: %w", id, batchID, err)
	}

	return nil
}

// AddEvent validates the event against the recipe the batch brews and
// stores it. It returns the event with its new ID, the error of
// [batch.Event.Validate] or [batch.Log.ValidateEvent], or an error wrapping
// [ErrNotFound].
func (u *Logbook) AddEvent(ctx context.Context, batchID int64, e batch.Event) (batch.Event, error) {
	if err := u.validateEvent(ctx, batchID, e); err != nil {
		return batch.Event{}, err
	}

	id, err := u.logs.CreateEvent(ctx, batchID, e)
	if err != nil {
		return batch.Event{}, fmt.Errorf("create event of batch %d: %w", batchID, err)
	}

	e.ID = id

	return e, nil
}

// UpdateEvent validates the event and replaces the stored one with its ID.
// It returns the error of [batch.Event.Validate] or
// [batch.Log.ValidateEvent], or an error wrapping [ErrNotFound] when the
// batch has no event with the ID (or the ID is zero).
func (u *Logbook) UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	if e.ID == 0 {
		return fmt.Errorf("update event of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := u.validateEvent(ctx, batchID, e); err != nil {
		return err
	}

	if err := u.logs.UpdateEvent(ctx, batchID, e); err != nil {
		return fmt.Errorf("update event %d of batch %d: %w", e.ID, batchID, err)
	}

	return nil
}

// DeleteEvent removes the event of the batch with the ID, or returns an
// error wrapping [ErrNotFound].
func (u *Logbook) DeleteEvent(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteEvent(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete event %d of batch %d: %w", id, batchID, err)
	}

	return nil
}

// Report compares the log of the batch with the recipe version it brews, on
// the day now (see [batch.NewReport]). It returns an error wrapping
// [ErrNotFound] when no batch has the ID.
func (u *Logbook) Report(ctx context.Context, batchID int64, now time.Time) (batch.Report, error) {
	b, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	report, err := batch.NewReport(b, rec, log, now)
	if err != nil {
		return batch.Report{}, fmt.Errorf("report of batch %d: %w", batchID, err)
	}

	return report, nil
}

// batchRecipe returns the batch and the recipe version it brews.
func (u *Logbook) batchRecipe(ctx context.Context, batchID int64) (batch.Batch, recipe.Recipe, error) {
	b, err := u.batches.Get(ctx, batchID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get batch %d: %w", batchID, err)
	}

	rec, err := u.recipes.Get(ctx, b.RecipeID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get recipe %d of batch %d: %w", b.RecipeID, batchID, err)
	}

	return b, rec, nil
}

// validateMeasurement validates m and checks that no other measurement of
// the batch has its point.
func (u *Logbook) validateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	if err := m.Validate(); err != nil {
		return err
	}

	if m.Point == "" {
		return nil
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return err
	}

	return log.ValidatePoint(m)
}

// validateEvent validates e against the recipe the batch brews and checks
// that it repeats no pitch or dry hop of the batch.
func (u *Logbook) validateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := e.Validate(rec); err != nil {
		return err
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return err
	}

	return log.ValidateEvent(e)
}
