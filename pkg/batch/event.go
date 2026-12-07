package batch

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
)

const (
	// PitchEvent is the pitch of the yeast, with its details.
	PitchEvent EventKind = "pitch"
	// KrausenEvent is the krausen and any blow-off.
	KrausenEvent EventKind = "krausen"
	// DryHopEvent is a dry hop of the recipe, from its entry to its removal.
	DryHopEvent EventKind = "dry_hop"
	// DiacetylRestEvent is the diacetyl rest, at a raised temperature.
	DiacetylRestEvent EventKind = "diacetyl_rest"
	// ColdCrashEvent is the cold crash, at a low temperature.
	ColdCrashEvent EventKind = "cold_crash"
)

var (
	eventKinds = []EventKind{PitchEvent, KrausenEvent, DryHopEvent, DiacetylRestEvent, ColdCrashEvent}
)

type (
	// EventKind is what happens in an [Event].
	EventKind string

	// Event is something planned for, or done to, the batch over a range of
	// days: the plan is a range of days Dn from the brew day, what happened
	// the times it started and ended. A zero time means not yet.
	Event struct {
		// ID identifies a stored event; zero means not stored yet.
		ID   int64
		Kind EventKind
		// StartDay and EndDay are the planned days Dn, EndDay included; equal
		// for a one-day event.
		StartDay    int
		EndDay      int
		StartedAt   time.Time
		EndedAt     time.Time
		Description string
		// Temperature is the target temperature: of the pitch, the diacetyl
		// rest or the cold crash. Nil means none.
		Temperature *temperature.Temperature
		// Hop is the index of the dry hop in [recipe.Recipe.Hops]; given for
		// [DryHopEvent] only.
		Hop *int
		// Quantity is the yeast pitched (two 11.5 g packs are 23 g), for
		// [PitchEvent] only; zero means not given.
		Quantity mass.Mass
		// Generation counts the uses of the yeast, 1 for a fresh pack, for
		// [PitchEvent] only; zero means not given.
		Generation int
		// Hydrated marks a dry yeast rehydrated before the pitch, for
		// [PitchEvent] only.
		Hydrated bool
	}
)

// Event returns the event of the kind, and false when there is none. For a
// kind with several events it returns the first.
func (l Log) Event(k EventKind) (Event, bool) {
	i := slices.IndexFunc(l.Events, func(e Event) bool { return e.Kind == k })
	if i < 0 {
		return Event{}, false
	}

	return l.Events[i], true
}

// ValidateEvent returns an error wrapping [ErrInvalidLog] when another event
// of the log (one with another ID) is the pitch, for a pitch event, or the
// same dry hop, for a dry hop event.
func (l Log) ValidateEvent(e Event) error {
	for _, other := range l.Events {
		if other.ID == e.ID || other.Kind != e.Kind {
			continue
		}

		switch {
		case e.Kind == PitchEvent:
			return fmt.Errorf("%w: the pitch is already recorded (event %d)", ErrInvalidLog, other.ID)
		case e.Kind == DryHopEvent && e.Hop != nil && other.Hop != nil && *e.Hop == *other.Hop:
			return fmt.Errorf("%w: dry hop %d is already recorded (event %d)", ErrInvalidLog, *e.Hop, other.ID)
		}
	}

	return nil
}

// Status returns done when the event ended, current when it only started,
// and pending otherwise.
func (e Event) Status() StepStatus {
	return StepLog{StartedAt: e.StartedAt, CompletedAt: e.EndedAt}.Status()
}

// Validate returns every problem in the event, joined, each wrapping
// [ErrInvalidLog]. It needs a known kind and 0 ≤ StartDay ≤ EndDay; an end
// time needs a start time and does not come before it. Hop is given only
// for a dry hop, and is a dry hop of rec; Quantity, Generation and Hydrated
// only for a pitch, with a positive quantity.
func (e Event) Validate(rec recipe.Recipe) error {
	var errs []error

	invalid := reporter(&errs)

	if !slices.Contains(eventKinds, e.Kind) {
		invalid("unknown event %q", e.Kind)
	}

	if e.StartDay < 0 || e.EndDay < e.StartDay {
		invalid("event %q must have 0 ≤ start day ≤ end day, got D%d to D%d", e.Kind, e.StartDay, e.EndDay)
	}

	if !e.EndedAt.IsZero() && (e.StartedAt.IsZero() || e.EndedAt.Before(e.StartedAt)) {
		invalid("event %q ends at %v, without a start or before it at %v", e.Kind, e.EndedAt, e.StartedAt)
	}

	if e.Temperature != nil && !finite(e.Temperature.Amount()) {
		invalid("temperature must be a number, got %v", e.Temperature.Amount())
	}

	e.validateHop(rec, invalid)
	e.validatePitch(invalid)

	return errors.Join(errs...)
}

// validateHop reports a dry hop without a dry hop of rec, or a hop on
// another event.
func (e Event) validateHop(rec recipe.Recipe, invalid func(format string, args ...any)) {
	switch {
	case e.Kind != DryHopEvent:
		if e.Hop != nil {
			invalid("event %q has a hop; only a dry hop has one", e.Kind)
		}
	case e.Hop == nil:
		invalid("dry hop has no hop")
	case *e.Hop < 0 || *e.Hop >= len(rec.Hops):
		invalid("hop %d is not in the recipe, which has %d", *e.Hop, len(rec.Hops))
	case rec.Hops[*e.Hop].Application.Type != hop.DryHoppingApplication:
		invalid("hop %d is not a dry hop", *e.Hop)
	}
}

// validatePitch reports pitch details out of range, or on another event.
func (e Event) validatePitch(invalid func(format string, args ...any)) {
	if e.Kind != PitchEvent {
		if e.Quantity.Amount() != 0 || e.Generation != 0 || e.Hydrated {
			invalid("event %q has pitch details; only the pitch has them", e.Kind)
		}

		return
	}

	if e.Quantity.Amount() != 0 && !positive(e.Quantity.Amount()) {
		invalid("yeast quantity must be positive, got %v", e.Quantity)
	}

	if e.Generation < 0 {
		invalid("generation must not be negative, got %d", e.Generation)
	}
}
