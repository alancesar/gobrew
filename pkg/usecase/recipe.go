package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/style"
)

type (
	// RecipeRepository stores recipes.
	RecipeRepository interface {
		// Create stores the recipe, ignoring its ID, and returns the new ID. The
		// style and the ingredients refer to the catalog by slug; an empty slug
		// means none.
		Create(ctx context.Context, r recipe.Recipe) (int64, error)
		// Get returns the recipe with the ID, with its style's ranges, or an
		// error wrapping [ErrNotFound].
		Get(ctx context.Context, id int64) (recipe.Recipe, error)
		// List returns every recipe, ordered by ID.
		List(ctx context.Context) ([]recipe.Recipe, error)
		// Update replaces the recipe with the ID of r, ingredients included, or
		// returns an error wrapping [ErrNotFound].
		Update(ctx context.Context, r recipe.Recipe) error
		// Delete removes the recipe with the ID and its ingredients, or returns
		// an error wrapping [ErrNotFound], or [ErrInUse] when it has batches.
		Delete(ctx context.Context, id int64) error
	}

	// Recipe creates, reads, updates and deletes recipes.
	Recipe struct {
		repository RecipeRepository
	}
)

// NewRecipe returns the recipe use case on the repository.
func NewRecipe(repository RecipeRepository) *Recipe {
	return &Recipe{repository: repository}
}

// Create validates the recipe and stores it. It returns the recipe with its
// new ID, the error of [recipe.Recipe.Validate], or an error wrapping
// [recipe.ErrInvalidRecipe] for a style without a slug.
func (u *Recipe) Create(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	if err := validate(r); err != nil {
		return recipe.Recipe{}, err
	}

	id, err := u.repository.Create(ctx, r)
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("create recipe: %w", err)
	}

	r.ID = id

	return r, nil
}

// Get returns the recipe with the ID, or an error wrapping [ErrNotFound].
func (u *Recipe) Get(ctx context.Context, id int64) (recipe.Recipe, error) {
	r, err := u.repository.Get(ctx, id)
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("get recipe %d: %w", id, err)
	}

	return r, nil
}

// List returns every recipe, ordered by ID.
func (u *Recipe) List(ctx context.Context) ([]recipe.Recipe, error) {
	recipes, err := u.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}

	return recipes, nil
}

// Update validates the recipe and replaces the stored one with its ID. It
// returns the recipe, the errors of [Recipe.Create], or an error wrapping
// [ErrNotFound] when no recipe has the ID (or the ID is zero).
func (u *Recipe) Update(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	if err := validate(r); err != nil {
		return recipe.Recipe{}, err
	}

	if r.ID == 0 {
		return recipe.Recipe{}, fmt.Errorf("update recipe: no ID: %w", ErrNotFound)
	}

	if err := u.repository.Update(ctx, r); err != nil {
		return recipe.Recipe{}, fmt.Errorf("update recipe %d: %w", r.ID, err)
	}

	return r, nil
}

// Delete removes the recipe with the ID, or returns an error wrapping
// [ErrNotFound], or [ErrInUse] when it has batches.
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
