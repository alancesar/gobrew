// Package usecase holds the application operations on recipes and equipment
// profiles: it validates the domain values and stores them in a repository.
package usecase

import "errors"

// ErrNotFound is returned, wrapped, when no stored value has the given ID.
var ErrNotFound = errors.New("not found")
