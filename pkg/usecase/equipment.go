package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/recipe/equipment"
)

type (
	// EquipmentRepository stores equipment profiles.
	EquipmentRepository interface {
		// Create stores the profile, ignoring its ID, and returns the new ID.
		Create(ctx context.Context, profile equipment.Profile) (int64, error)
		// Get returns the profile with the ID, or an error wrapping
		// [ErrNotFound].
		Get(ctx context.Context, id int64) (equipment.Profile, error)
		// List returns every profile, ordered by ID.
		List(ctx context.Context) ([]equipment.Profile, error)
		// Update replaces the profile with the ID of profile, or returns an
		// error wrapping [ErrNotFound].
		Update(ctx context.Context, profile equipment.Profile) error
		// Delete removes the profile with the ID, or returns an error wrapping
		// [ErrNotFound]. Recipes copied from it keep their own values.
		Delete(ctx context.Context, id int64) error
	}

	// Equipment creates, reads, updates and deletes equipment profiles.
	Equipment struct {
		repository EquipmentRepository
	}
)

// NewEquipment returns the equipment use case on the repository.
func NewEquipment(repository EquipmentRepository) *Equipment {
	return &Equipment{repository: repository}
}

// Create validates the profile and stores it. It returns the profile with
// its new ID, or the error of [equipment.Profile.Validate].
func (e *Equipment) Create(ctx context.Context, profile equipment.Profile) (equipment.Profile, error) {
	if err := profile.Validate(); err != nil {
		return equipment.Profile{}, err
	}

	id, err := e.repository.Create(ctx, profile)
	if err != nil {
		return equipment.Profile{}, fmt.Errorf("create equipment profile: %w", err)
	}

	profile.ID = id

	return profile, nil
}

// Get returns the profile with the ID, or an error wrapping [ErrNotFound].
func (e *Equipment) Get(ctx context.Context, id int64) (equipment.Profile, error) {
	profile, err := e.repository.Get(ctx, id)
	if err != nil {
		return equipment.Profile{}, fmt.Errorf("get equipment profile %d: %w", id, err)
	}

	return profile, nil
}

// List returns every profile, ordered by ID.
func (e *Equipment) List(ctx context.Context) ([]equipment.Profile, error) {
	profiles, err := e.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list equipment profiles: %w", err)
	}

	return profiles, nil
}

// Update validates the profile and replaces the stored one with its ID. It
// returns the profile, the error of [equipment.Profile.Validate], or an
// error wrapping [ErrNotFound] when no profile has the ID (or the ID is
// zero). Recipes copied from the profile do not change.
func (e *Equipment) Update(ctx context.Context, profile equipment.Profile) (equipment.Profile, error) {
	if err := profile.Validate(); err != nil {
		return equipment.Profile{}, err
	}

	if profile.ID == 0 {
		return equipment.Profile{}, fmt.Errorf("update equipment profile: no ID: %w", ErrNotFound)
	}

	if err := e.repository.Update(ctx, profile); err != nil {
		return equipment.Profile{}, fmt.Errorf("update equipment profile %d: %w", profile.ID, err)
	}

	return profile, nil
}

// Delete removes the profile with the ID, or returns an error wrapping
// [ErrNotFound]. Recipes copied from it keep their own values.
func (e *Equipment) Delete(ctx context.Context, id int64) error {
	if err := e.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete equipment profile %d: %w", id, err)
	}

	return nil
}
