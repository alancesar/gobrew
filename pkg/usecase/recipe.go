package usecase

import (
	"context"
	"fmt"

	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/style"
)

// RecipeRepository stores recipes.
type RecipeRepository interface {
	// Create stores the recipe, ignoring its ID, and returns the new ID. The
	// style is stored by its slug; a zero style means none.
	Create(ctx context.Context, r recipe.Recipe) (int64, error)
	// Get returns the recipe with the ID, with its style's ranges, or an
	// error wrapping [ErrNotFound].
	Get(ctx context.Context, id int64) (recipe.Recipe, error)
	// List returns every recipe, ordered by ID.
	List(ctx context.Context) ([]recipe.Recipe, error)
}

// Recipe creates and reads recipes.
type Recipe struct {
	repository RecipeRepository
}

// NewRecipe returns the recipe use case on the repository.
func NewRecipe(repository RecipeRepository) *Recipe {
	return &Recipe{repository: repository}
}

// Create validates the recipe and stores it. It returns the recipe with its
// new ID, the error of [recipe.Recipe.Validate], or an error wrapping
// [recipe.ErrInvalidRecipe] for a style without a slug.
func (u *Recipe) Create(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	if err := r.Validate(); err != nil {
		return recipe.Recipe{}, err
	}

	if r.Style.Slug == "" && r.Style != (style.Style{}) {
		return recipe.Recipe{}, fmt.Errorf("%w: style %q has no slug", recipe.ErrInvalidRecipe, r.Style.Name)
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
