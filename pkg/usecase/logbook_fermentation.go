package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/batch"
)

type (
	// FermentationLogRepository stores the fermentation events, optional
	// maturation step and maturation additions of a batch. Each method returns
	// an error wrapping [ErrNotFound] when no batch has the ID.
	FermentationLogRepository interface {
		// CreateEvent stores the event, ignoring its ID, and returns the new
		// ID.
		CreateEvent(ctx context.Context, batchID int64, e batch.Event) (int64, error)
		// UpdateEvent replaces the event of the batch with the ID of e, or
		// returns an error wrapping [ErrNotFound].
		UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error
		// DeleteEvent removes the event of the batch with the ID, or returns
		// an error wrapping [ErrNotFound].
		DeleteEvent(ctx context.Context, batchID, id int64) error
		// SaveMaturation stores the maturation of the batch, replacing any
		// existing one.
		SaveMaturation(ctx context.Context, batchID int64, m batch.Maturation) error
		// DeleteMaturation removes the maturation of the batch, or returns an
		// error wrapping [ErrNotFound].
		DeleteMaturation(ctx context.Context, batchID int64) error
		// CreateMaturationAddition stores the maturation addition, ignoring
		// its ID, and returns the new ID.
		CreateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) (int64, error)
		// UpdateMaturationAddition replaces the maturation addition of the
		// batch with the ID of a, or returns an error wrapping [ErrNotFound].
		UpdateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error
		// DeleteMaturationAddition removes the maturation addition of the
		// batch with the ID, or returns an error wrapping [ErrNotFound].
		DeleteMaturationAddition(ctx context.Context, batchID, id int64) error
	}
)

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

// SaveMaturation validates the maturation and stores it, replacing any
// existing one. It returns the error of [batch.Maturation.Validate], or an
// error wrapping [ErrNotFound].
func (u *Logbook) SaveMaturation(ctx context.Context, batchID int64, m batch.Maturation) error {
	if err := m.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveMaturation(ctx, batchID, m); err != nil {
		return fmt.Errorf("save maturation of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteMaturation removes the maturation of the batch, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteMaturation(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteMaturation(ctx, batchID); err != nil {
		return fmt.Errorf("delete maturation of batch %d: %w", batchID, err)
	}

	return nil
}

// AddMaturationAddition validates the addition against the recipe the batch
// brews and stores it. It returns the addition with its new ID, the error of
// [batch.MaturationAddition.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) AddMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) (batch.MaturationAddition, error) {
	if err := u.validateMaturationAddition(ctx, batchID, a); err != nil {
		return batch.MaturationAddition{}, err
	}

	id, err := u.logs.CreateMaturationAddition(ctx, batchID, a)
	if err != nil {
		return batch.MaturationAddition{}, fmt.Errorf("create maturation addition of batch %d: %w", batchID, err)
	}

	a.ID = id

	return a, nil
}

// UpdateMaturationAddition validates the addition and replaces the stored one
// with its ID. It returns the error of [batch.MaturationAddition.Validate], or
// an error wrapping [ErrNotFound] when the batch has no addition with the ID
// (or the ID is zero).
func (u *Logbook) UpdateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error {
	if a.ID == 0 {
		return fmt.Errorf("update maturation addition of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := u.validateMaturationAddition(ctx, batchID, a); err != nil {
		return err
	}

	if err := u.logs.UpdateMaturationAddition(ctx, batchID, a); err != nil {
		return fmt.Errorf("update maturation addition %d of batch %d: %w", a.ID, batchID, err)
	}

	return nil
}

// DeleteMaturationAddition removes the maturation addition of the batch with
// the ID, or returns an error wrapping [ErrNotFound].
func (u *Logbook) DeleteMaturationAddition(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteMaturationAddition(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete maturation addition %d of batch %d: %w", id, batchID, err)
	}

	return nil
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

// validateMaturationAddition validates a against the recipe the batch brews.
func (u *Logbook) validateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	return a.Validate(rec)
}
