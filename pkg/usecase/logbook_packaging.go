package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/batch"
)

type (
	// PackagingLogRepository stores the carbonation, packaging, conditioning
	// and tasting of a batch. Each method returns an error wrapping
	// [ErrNotFound] when no batch has the ID.
	PackagingLogRepository interface {
		// SaveCarbonation stores the carbonation of the batch, replacing any
		// existing one.
		SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error
		// DeleteCarbonation removes the carbonation of the batch, or returns
		// an error wrapping [ErrNotFound].
		DeleteCarbonation(ctx context.Context, batchID int64) error
		// SavePackaging stores the packaging of the batch, replacing any
		// existing one.
		SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error
		// DeletePackaging removes the packaging of the batch, or returns an
		// error wrapping [ErrNotFound].
		DeletePackaging(ctx context.Context, batchID int64) error
		// SaveConditioning stores the conditioning of the batch, replacing any
		// existing one.
		SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error
		// DeleteConditioning removes the conditioning of the batch, or returns
		// an error wrapping [ErrNotFound].
		DeleteConditioning(ctx context.Context, batchID int64) error
		// SaveTasting stores the tasting evaluation of the batch, replacing
		// any existing one.
		SaveTasting(ctx context.Context, batchID int64, t batch.Tasting) error
		// DeleteTasting removes the tasting evaluation of the batch, or returns
		// an error wrapping [ErrNotFound].
		DeleteTasting(ctx context.Context, batchID int64) error
	}
)

// SaveCarbonation validates the carbonation and stores it, replacing any
// existing one. It returns the error of [batch.Carbonation.Validate], or an
// error wrapping [ErrNotFound].
func (u *Logbook) SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error {
	if err := c.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveCarbonation(ctx, batchID, c); err != nil {
		return fmt.Errorf("save carbonation of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteCarbonation removes the carbonation of the batch, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteCarbonation(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteCarbonation(ctx, batchID); err != nil {
		return fmt.Errorf("delete carbonation of batch %d: %w", batchID, err)
	}

	return nil
}

// SavePackaging validates the packaging and stores it, replacing any existing
// one. It returns the error of [batch.Packaging.Validate], or an error
// wrapping [ErrNotFound].
func (u *Logbook) SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error {
	if err := p.Validate(); err != nil {
		return err
	}

	if err := u.logs.SavePackaging(ctx, batchID, p); err != nil {
		return fmt.Errorf("save packaging of batch %d: %w", batchID, err)
	}

	return nil
}

// DeletePackaging removes the packaging of the batch, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeletePackaging(ctx context.Context, batchID int64) error {
	if err := u.logs.DeletePackaging(ctx, batchID); err != nil {
		return fmt.Errorf("delete packaging of batch %d: %w", batchID, err)
	}

	return nil
}

// SaveConditioning validates the conditioning and stores it, replacing any
// existing one. It returns the error of [batch.Conditioning.Validate], or an
// error wrapping [ErrNotFound].
func (u *Logbook) SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error {
	if err := c.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveConditioning(ctx, batchID, c); err != nil {
		return fmt.Errorf("save conditioning of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteConditioning removes the conditioning of the batch, or returns an
// error wrapping [ErrNotFound].
func (u *Logbook) DeleteConditioning(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteConditioning(ctx, batchID); err != nil {
		return fmt.Errorf("delete conditioning of batch %d: %w", batchID, err)
	}

	return nil
}

// SaveTasting validates the tasting evaluation and stores it, replacing any
// existing one. It returns the error of [batch.Tasting.Validate], or an error
// wrapping [ErrNotFound].
func (u *Logbook) SaveTasting(ctx context.Context, batchID int64, t batch.Tasting) error {
	if err := t.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveTasting(ctx, batchID, t); err != nil {
		return fmt.Errorf("save tasting of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteTasting removes the tasting evaluation of the batch, or returns an
// error wrapping [ErrNotFound].
func (u *Logbook) DeleteTasting(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteTasting(ctx, batchID); err != nil {
		return fmt.Errorf("delete tasting of batch %d: %w", batchID, err)
	}

	return nil
}
