package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/batch"
)

type (
	// BrewLogRepository stores the brew-day steps, boil additions and
	// measurements of a batch. Each method returns an error wrapping
	// [ErrNotFound] when no batch has the ID.
	BrewLogRepository interface {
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
		// SaveMiscAddition stores the addition, replacing the one of its
		// misc.
		SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error
		// DeleteMiscAddition removes the addition of the misc, or returns an
		// error wrapping [ErrNotFound].
		DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error
		// CreateMeasurement stores the measurement, ignoring its ID, and
		// returns the new ID.
		CreateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (int64, error)
		// UpdateMeasurement replaces the measurement of the batch with the ID
		// of m, or returns an error wrapping [ErrNotFound].
		UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error
		// DeleteMeasurement removes the measurement of the batch with the ID,
		// or returns an error wrapping [ErrNotFound].
		DeleteMeasurement(ctx context.Context, batchID, id int64) error
	}
)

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

// SaveMiscAddition validates the addition against the recipe the batch brews
// and stores it, replacing the one of its misc. It returns the error of
// [batch.MiscAddition.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := a.Validate(rec); err != nil {
		return err
	}

	if err := u.logs.SaveMiscAddition(ctx, batchID, a); err != nil {
		return fmt.Errorf("save misc addition %d of batch %d: %w", a.Misc, batchID, err)
	}

	return nil
}

// DeleteMiscAddition removes the addition of the misc, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error {
	if err := u.logs.DeleteMiscAddition(ctx, batchID, misc); err != nil {
		return fmt.Errorf("delete misc addition %d of batch %d: %w", misc, batchID, err)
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
