// Package batch models a batch: one brew of a recipe, with the dates of what
// happened to it. The recipe holds the plan (ingredients and estimates); the
// batch refers to it and records what was done.
package batch

import (
	"errors"
	"fmt"
	"time"

	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/yeast"
)

const (
	// PlannedStatus is a batch not brewed yet.
	PlannedStatus Status = "planned"
	// BrewDayStatus is a batch brewed today.
	BrewDayStatus Status = "brew_day"
	// FermentingStatus is a batch brewed before today and not packaged.
	FermentingStatus Status = "fermenting"
	// ConditioningStatus is a packaged batch not completed yet.
	ConditioningStatus Status = "conditioning"
	// CompletedStatus is a completed batch.
	CompletedStatus Status = "completed"

	// RecipeItem is done when the recipe is valid and has a style, whose
	// ranges are its targets.
	RecipeItem ChecklistItem = "recipe"
	// IngredientsItem is done when the ingredients were bought.
	IngredientsItem ChecklistItem = "ingredients"
	// StarterItem is done when the yeast starter is ready, or not needed.
	StarterItem ChecklistItem = "starter"
	// CostItem is done when the estimated cost is given.
	CostItem ChecklistItem = "cost"
)

var (
	// ErrInvalidBatch is returned, wrapped, by [Batch.Validate] for each
	// invalid field.
	ErrInvalidBatch = errors.New("invalid batch")
)

type (
	// Status is the stage of a batch, derived from its dates by
	// [Batch.Status].
	Status string

	// Batch is one brew of a recipe. Dates are days at midnight UTC (see
	// [Date]); a zero date means not given.
	Batch struct {
		// ID identifies a stored batch; zero means not stored yet.
		ID int64
		// RecipeID is the recipe brewed.
		RecipeID int64
		// Number counts the batches of the recipe, from 1; it is set when the
		// batch is stored.
		Number int
		// PlannedOn is the day the brew is planned for.
		PlannedOn time.Time
		// BrewedOn is the brew day, day 0 of the batch.
		BrewedOn time.Time
		// PackagedOn is the day the beer was kegged or bottled.
		PackagedOn time.Time
		// CompletedOn is the day the batch was closed.
		CompletedOn time.Time
		Notes       string
		// IngredientsBought marks the ingredients as bought.
		IngredientsBought bool
		// StarterReady marks the yeast starter as ready, when the recipe
		// needs one.
		StarterReady bool
		// EstimatedCost is the cost of the batch in cents; zero means not
		// given.
		EstimatedCost int64
		// WortCorrection is the wort correction factor (WCF) of the
		// refractometer, used for its readings; zero means not given (no
		// correction).
		WortCorrection float64
	}

	// ChecklistItem names an item of the pre-brew checklist.
	ChecklistItem string

	// Check is one item of the pre-brew checklist.
	Check struct {
		Item ChecklistItem
		Done bool
		// NotNeeded marks an item done because it does not apply, such as
		// the starter of a dry yeast.
		NotNeeded bool
	}

	// Checklist is the pre-brew checklist, in the order of its items.
	Checklist []Check
)

// Status returns the stage of the batch on the day today: planned without a
// brew day, brew day when brewed today, fermenting until packaged,
// conditioning until completed, then completed.
func (b Batch) Status(today time.Time) Status {
	switch {
	case b.BrewedOn.IsZero():
		return PlannedStatus
	case Date(b.BrewedOn).Equal(Date(today)):
		return BrewDayStatus
	case b.PackagedOn.IsZero():
		return FermentingStatus
	case b.CompletedOn.IsZero():
		return ConditioningStatus
	default:
		return CompletedStatus
	}
}

// Day returns n in "Dn", the whole days from the brew day (D0) to today, and
// false when the batch has no brew day.
func (b Batch) Day(today time.Time) (int, bool) {
	if b.BrewedOn.IsZero() {
		return 0, false
	}

	return int(Date(today).Sub(Date(b.BrewedOn)).Hours() / 24), true
}

// Checklist returns the pre-brew checklist of the batch, brewing rec:
//
//   - [RecipeItem]: rec is valid and has a style;
//   - [IngredientsItem]: the ingredients were bought;
//   - [StarterItem]: not needed for a dry yeast or a recipe without a
//     starter, otherwise the starter is ready;
//   - [CostItem]: the estimated cost is given.
func (b Batch) Checklist(rec recipe.Recipe) Checklist {
	noStarter := rec.Yeast.Form == yeast.DryForm || rec.Yeast.Starter.Amount() <= 0

	return Checklist{
		{Item: RecipeItem, Done: rec.Validate() == nil && rec.Style.Slug != ""},
		{Item: IngredientsItem, Done: b.IngredientsBought},
		{Item: StarterItem, Done: noStarter || b.StarterReady, NotNeeded: noStarter},
		{Item: CostItem, Done: b.EstimatedCost > 0},
	}
}

// Validate returns every problem in the batch, joined, each wrapping
// [ErrInvalidBatch]. The recipe ID must be positive, the estimated cost not
// negative, the wort correction factor zero or positive, and the dates at midnight UTC, as [Date] returns them. Packaging needs a brew day and completion a packaging day,
// in that order (the same day is allowed). It returns nil for a valid batch.
func (b Batch) Validate() error {
	var errs []error

	invalid := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%w: "+format, append([]any{ErrInvalidBatch}, args...)...))
	}

	if b.RecipeID <= 0 {
		invalid("recipe ID must be positive, got %d", b.RecipeID)
	}

	if b.EstimatedCost < 0 {
		invalid("estimated cost must not be negative, got %d", b.EstimatedCost)
	}

	if b.WortCorrection != 0 && !positive(b.WortCorrection) {
		invalid("wort correction factor must be positive, got %v", b.WortCorrection)
	}

	for _, d := range []struct {
		name string
		date time.Time
	}{
		{"planned", b.PlannedOn},
		{"brew", b.BrewedOn},
		{"packaging", b.PackagedOn},
		{"completion", b.CompletedOn},
	} {
		if !d.date.IsZero() && !Date(d.date).Equal(d.date.UTC()) {
			invalid("%s date must be a day at midnight UTC (see Date), got %v", d.name, d.date)
		}
	}

	if !b.PackagedOn.IsZero() {
		switch {
		case b.BrewedOn.IsZero():
			invalid("packaging date needs a brew date")
		case b.PackagedOn.Before(b.BrewedOn):
			invalid("packaging date %s is before the brew date %s", day(b.PackagedOn), day(b.BrewedOn))
		}
	}

	if !b.CompletedOn.IsZero() {
		switch {
		case b.PackagedOn.IsZero():
			invalid("completion date needs a packaging date")
		case b.CompletedOn.Before(b.PackagedOn):
			invalid("completion date %s is before the packaging date %s", day(b.CompletedOn), day(b.PackagedOn))
		}
	}

	return errors.Join(errs...)
}

// Done returns the number of items done.
func (c Checklist) Done() int {
	n := 0

	for _, check := range c {
		if check.Done {
			n++
		}
	}

	return n
}

// Date returns the day of t (its year, month and day in its own location) at
// midnight UTC, the form a batch keeps its dates in.
func Date(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func day(t time.Time) string {
	return t.Format(time.DateOnly)
}
