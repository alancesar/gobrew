// Package usecase holds the application operations on recipes, equipment
// profiles, batches and their logbooks: it validates the domain values and
// stores them in a repository. It also reads the style, hop, fermentable and
// glassware catalogs.
package usecase

import "errors"

var (
	// ErrNotFound is returned, wrapped, when no stored value has the given ID.
	ErrNotFound = errors.New("not found")
	// ErrInUse is returned, wrapped, when a value cannot be deleted because
	// others refer to it, such as a recipe with batches.
	ErrInUse = errors.New("in use")
)
