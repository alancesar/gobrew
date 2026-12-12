package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/batch"
)

type (
	// BatchRepository stores batches.
	BatchRepository interface {
		// Create stores the batch, ignoring its ID and number, and returns the
		// new ID and the next number of its recipe.
		Create(ctx context.Context, b batch.Batch) (id int64, number int, err error)
		// Get returns the batch with the ID, or an error wrapping
		// [ErrNotFound].
		Get(ctx context.Context, id int64) (batch.Batch, error)
		// List returns every batch, ordered by ID.
		List(ctx context.Context) ([]batch.Batch, error)
		// ListByRecipe returns the batches of the recipe, ordered by number.
		ListByRecipe(ctx context.Context, recipeID int64) ([]batch.Batch, error)
		// Update replaces the dates, notes, checklist, cost and wort
		// correction factor of the batch with the ID of b, or returns an
		// error wrapping [ErrNotFound]. The recipe and number do not change.
		Update(ctx context.Context, b batch.Batch) error
		// Delete removes the batch with the ID, or returns an error wrapping
		// [ErrNotFound].
		Delete(ctx context.Context, id int64) error
	}

	// Batch creates, reads, updates and deletes batches.
	Batch struct {
		repository BatchRepository
		photos     PhotoStorage
	}
)

// NewBatch returns the batch use case on the repository, deleting the
// photos of a deleted batch from the storage.
func NewBatch(repository BatchRepository, photos PhotoStorage) *Batch {
	return &Batch{repository: repository, photos: photos}
}

// Create validates the batch and stores it. It returns the batch with its new
// ID and number, or the error of [batch.Batch.Validate].
func (u *Batch) Create(ctx context.Context, b batch.Batch) (batch.Batch, error) {
	if err := b.Validate(); err != nil {
		return batch.Batch{}, err
	}

	id, number, err := u.repository.Create(ctx, b)
	if err != nil {
		return batch.Batch{}, fmt.Errorf("create batch: %w", err)
	}

	b.ID, b.Number = id, number

	return b, nil
}

// Get returns the batch with the ID, or an error wrapping [ErrNotFound].
func (u *Batch) Get(ctx context.Context, id int64) (batch.Batch, error) {
	b, err := u.repository.Get(ctx, id)
	if err != nil {
		return batch.Batch{}, fmt.Errorf("get batch %d: %w", id, err)
	}

	return b, nil
}

// List returns every batch, ordered by ID.
func (u *Batch) List(ctx context.Context) ([]batch.Batch, error) {
	batches, err := u.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list batches: %w", err)
	}

	return batches, nil
}

// ListByRecipe returns the batches of the recipe, ordered by number.
func (u *Batch) ListByRecipe(ctx context.Context, recipeID int64) ([]batch.Batch, error) {
	batches, err := u.repository.ListByRecipe(ctx, recipeID)
	if err != nil {
		return nil, fmt.Errorf("list batches of recipe %d: %w", recipeID, err)
	}

	return batches, nil
}

// Update validates the batch and replaces the dates, notes, checklist, cost
// and wort correction factor of the stored one with its ID; the recipe and
// number do not change. It returns the stored batch, the error of
// [batch.Batch.Validate], or an error wrapping [ErrNotFound] when no batch
// has the ID (or the ID is zero).
func (u *Batch) Update(ctx context.Context, b batch.Batch) (batch.Batch, error) {
	if err := b.Validate(); err != nil {
		return batch.Batch{}, err
	}

	if b.ID == 0 {
		return batch.Batch{}, fmt.Errorf("update batch: no ID: %w", ErrNotFound)
	}

	if err := u.repository.Update(ctx, b); err != nil {
		return batch.Batch{}, fmt.Errorf("update batch %d: %w", b.ID, err)
	}

	return u.Get(ctx, b.ID)
}

// Delete removes the batch with the ID, with its logbook, then the photos
// of its incidents. It returns an error wrapping [ErrNotFound], or the
// error of the storage, the batch already removed.
func (u *Batch) Delete(ctx context.Context, id int64) error {
	if err := u.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete batch %d: %w", id, err)
	}

	if err := u.photos.DeletePrefix(ctx, batchPhotoPrefix(id)); err != nil {
		return fmt.Errorf("delete photos of batch %d: %w", id, err)
	}

	return nil
}
