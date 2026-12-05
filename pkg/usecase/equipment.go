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
	}

	// Equipment creates and reads equipment profiles.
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
