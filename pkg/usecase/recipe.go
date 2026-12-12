package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/style"
)

type (
	// RecipeRepository stores recipes.
	RecipeRepository interface {
		// Create stores the recipe as version 1, ignoring its ID, and returns
		// the new ID. The style and the ingredients refer to the catalog by
		// slug; an empty slug means none.
		Create(ctx context.Context, r recipe.Recipe) (int64, error)
		// CreateVersion stores the recipe as the next version of the recipe
		// with the ID of r, and returns the new ID and version, or an error
		// wrapping [ErrNotFound].
		CreateVersion(ctx context.Context, r recipe.Recipe) (id int64, version int, err error)
		// Get returns the recipe with the ID, with its style's ranges, or an
		// error wrapping [ErrNotFound].
		Get(ctx context.Context, id int64) (recipe.Recipe, error)
		// List returns the latest version of every recipe that matches the
		// filter, ordered by origin.
		List(ctx context.Context, filter recipe.Filter) ([]recipe.Recipe, error)
		// ListVersions returns every version of the recipe with the ID,
		// ordered by version, or an error wrapping [ErrNotFound].
		ListVersions(ctx context.Context, id int64) ([]recipe.Recipe, error)
		// Update replaces the recipe with the ID of r, ingredients included, or
		// returns an error wrapping [ErrNotFound], or [ErrInUse] when it has
		// batches.
		Update(ctx context.Context, r recipe.Recipe) error
		// Delete removes the recipe with the ID and its ingredients, or returns
		// an error wrapping [ErrNotFound], or [ErrInUse] when it has batches
		// or later versions.
		Delete(ctx context.Context, id int64) error
	}

	// Recipe creates, reads, updates and deletes recipes. A recipe used by a
	// batch is not changed or deleted: an update stores a new version.
	Recipe struct {
		repository RecipeRepository
	}
)

// NewRecipe returns the recipe use case on the repository.
func NewRecipe(repository RecipeRepository) *Recipe {
	return &Recipe{repository: repository}
}

// Create validates the recipe and stores it as version 1. It returns the
// stored recipe, read back with its style's ranges and its equipment
// profile's name, the error of [recipe.Recipe.Validate], or an error wrapping
// [recipe.ErrInvalidRecipe] for a style without a slug.
func (u *Recipe) Create(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	if err := validate(r); err != nil {
		return recipe.Recipe{}, err
	}

	id, err := u.repository.Create(ctx, r)
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("create recipe: %w", err)
	}

	return u.Get(ctx, id)
}

// Get returns the recipe with the ID, or an error wrapping [ErrNotFound].
func (u *Recipe) Get(ctx context.Context, id int64) (recipe.Recipe, error) {
	r, err := u.repository.Get(ctx, id)
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("get recipe %d: %w", id, err)
	}

	return r, nil
}

// List returns the latest version of every recipe that matches the filter,
// ordered by origin. Spaces around the search are ignored.
func (u *Recipe) List(ctx context.Context, filter recipe.Filter) ([]recipe.Recipe, error) {
	filter.Search = strings.TrimSpace(filter.Search)

	recipes, err := u.repository.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}

	return recipes, nil
}

// ListVersions returns every version of the recipe with the ID, ordered by
// version, or an error wrapping [ErrNotFound].
func (u *Recipe) ListVersions(ctx context.Context, id int64) ([]recipe.Recipe, error) {
	recipes, err := u.repository.ListVersions(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list versions of recipe %d: %w", id, err)
	}

	return recipes, nil
}

// Update validates the recipe and replaces the stored one with its ID. When
// that recipe has batches it is not changed: r is stored as the next version
// of the recipe, with a new ID. Update returns the stored recipe, the errors
// of [Recipe.Create], or an error wrapping [ErrNotFound] when no recipe has
// the ID (or the ID is zero).
func (u *Recipe) Update(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	if err := validate(r); err != nil {
		return recipe.Recipe{}, err
	}

	if r.ID == 0 {
		return recipe.Recipe{}, fmt.Errorf("update recipe: no ID: %w", ErrNotFound)
	}

	id := r.ID

	err := u.repository.Update(ctx, r)
	if errors.Is(err, ErrInUse) {
		id, _, err = u.repository.CreateVersion(ctx, r)
		if err != nil {
			return recipe.Recipe{}, fmt.Errorf("create version of recipe %d: %w", r.ID, err)
		}
	}

	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("update recipe %d: %w", r.ID, err)
	}

	return u.Get(ctx, id)
}

// Delete removes the recipe with the ID, or returns an error wrapping
// [ErrNotFound], or [ErrInUse] when it has batches or later versions.
func (u *Recipe) Delete(ctx context.Context, id int64) error {
	if err := u.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete recipe %d: %w", id, err)
	}

	return nil
}

// validate returns the error of [recipe.Recipe.Validate], or one wrapping
// [recipe.ErrInvalidRecipe] for a style without a slug.
func validate(r recipe.Recipe) error {
	if err := r.Validate(); err != nil {
		return err
	}

	if r.Style.Slug == "" && r.Style != (style.Style{}) {
		return fmt.Errorf("%w: style %q has no slug", recipe.ErrInvalidRecipe, r.Style.Name)
	}

	return nil
}
