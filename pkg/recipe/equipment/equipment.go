// Package equipment models an equipment profile: the volumes, efficiency,
// boil time and bitterness formula a brewery uses for its batches.
package equipment

import (
	"errors"
	"fmt"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/hop"
)

var (
	// ErrInvalidProfile is returned, wrapped, by [Profile.Validate] for each
	// invalid field.
	ErrInvalidProfile = errors.New("invalid equipment profile")
)

type (
	// Profile is an equipment profile.
	Profile struct {
		// ID identifies a stored profile; zero means not stored yet.
		ID   int64
		Name string
		// BatchSize is the volume in the fermenter.
		BatchSize volume.Volume
		// PreBoilVolume is the wort collected before the boil.
		PreBoilVolume volume.Volume
		// PostBoilVolume is the volume in the kettle at the end of the boil. A
		// zero value means the same as BatchSize.
		PostBoilVolume volume.Volume
		// Efficiency is the brewhouse efficiency into the boil kettle, as a
		// decimal fraction (0.72 means 72%).
		Efficiency float64
		// BoilTime is the boil length in minutes.
		BoilTime int
		// BitternessMethod is the IBU formula.
		BitternessMethod hop.Method
		// ElevationInMeters is the brewery elevation above sea level; only
		// [hop.GaretzMethod] uses it.
		ElevationInMeters float64
	}
)

// WortVolume returns the volume at the end of the boil: PostBoilVolume, or
// BatchSize when it is zero.
func (p Profile) WortVolume() volume.Volume {
	if p.PostBoilVolume.Amount() == 0 {
		return p.BatchSize
	}

	return p.PostBoilVolume
}

// Validate returns every problem in the profile, joined, each wrapping
// [ErrInvalidProfile]. Volumes must be positive (PostBoilVolume may be zero),
// the efficiency in (0, 1], the boil time positive and the bitterness method
// one of the supported ones. It returns nil for a valid profile.
func (p Profile) Validate() error {
	var errs []error

	invalid := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidProfile}, args...)...))
	}

	if p.BatchSize.Amount() <= 0 {
		invalid("batch size must be positive, got %v", p.BatchSize)
	}

	if p.PreBoilVolume.Amount() <= 0 {
		invalid("pre-boil volume must be positive, got %v", p.PreBoilVolume)
	}

	if p.PostBoilVolume.Amount() < 0 {
		invalid("post-boil volume must not be negative, got %v", p.PostBoilVolume)
	}

	if p.Efficiency <= 0 || p.Efficiency > 1 {
		invalid("efficiency must be in (0, 1], got %v", p.Efficiency)
	}

	if p.BoilTime <= 0 {
		invalid("boil time must be positive, got %d min", p.BoilTime)
	}

	if _, err := hop.ParseMethod(string(p.BitternessMethod)); err != nil {
		errs = append(errs, fmt.Errorf("%w: %w", ErrInvalidProfile, err))
	}

	return errors.Join(errs...)
}
