// Package usecase holds the application operations on recipes and equipment
// profiles: it validates the domain values and stores them in a repository.
package usecase

import "errors"

var (
	// ErrNotFound is returned, wrapped, when no stored value has the given ID.
	ErrNotFound = errors.New("not found")
)
