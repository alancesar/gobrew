package presenter

import (
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

type (
	// Batch is the JSON representation of a batch. Its status and day Dn are
	// derived from the dates on the day it is rendered; dates are
	// "YYYY-MM-DD" and omitted when not given.
	Batch struct {
		ID                 int64      `json:"id"`
		RecipeID           int64      `json:"recipe_id"`
		Number             int        `json:"number"`
		Status             string     `json:"status"`
		Day                *int       `json:"day,omitempty"`
		PlannedOn          string     `json:"planned_on,omitempty"`
		BrewedOn           string     `json:"brewed_on,omitempty"`
		PackagedOn         string     `json:"packaged_on,omitempty"`
		CompletedOn        string     `json:"completed_on,omitempty"`
		Notes              string     `json:"notes"`
		IngredientsBought  bool       `json:"ingredients_bought"`
		StarterReady       bool       `json:"starter_ready"`
		EstimatedCostCents int64      `json:"estimated_cost_cents"`
		WortCorrection     float64    `json:"wort_correction,omitempty"`
		Checklist          *Checklist `json:"checklist,omitempty"`
	}

	// Checklist is the pre-brew checklist of a batch, with how many of its
	// items are done.
	Checklist struct {
		Items []Check `json:"items"`
		Done  int     `json:"done"`
		Total int     `json:"total"`
	}

	// Check is one item of the pre-brew checklist. NotNeeded marks an item
	// done because it does not apply, such as the starter of a dry yeast.
	Check struct {
		Item      string `json:"item"`
		Done      bool   `json:"done"`
		NotNeeded bool   `json:"not_needed"`
	}
)

// NewBatch returns the JSON representation of b on the day today, with its
// pre-brew checklist when rec, the recipe it brews, is given.
func NewBatch(b batch.Batch, today time.Time, rec *recipe.Recipe) Batch {
	out := Batch{
		ID:                 b.ID,
		RecipeID:           b.RecipeID,
		Number:             b.Number,
		Status:             string(b.Status(today)),
		PlannedOn:          formatDate(b.PlannedOn),
		BrewedOn:           formatDate(b.BrewedOn),
		PackagedOn:         formatDate(b.PackagedOn),
		CompletedOn:        formatDate(b.CompletedOn),
		Notes:              b.Notes,
		IngredientsBought:  b.IngredientsBought,
		StarterReady:       b.StarterReady,
		EstimatedCostCents: b.EstimatedCost,
		WortCorrection:     b.WortCorrection,
	}

	if day, ok := b.Day(today); ok {
		out.Day = &day
	}

	if rec != nil {
		checklist := NewChecklist(b.Checklist(*rec))
		out.Checklist = &checklist
	}

	return out
}

// NewChecklist returns the JSON representation of c.
func NewChecklist(c batch.Checklist) Checklist {
	return Checklist{
		Items: Slice(c, NewCheck),
		Done:  c.Done(),
		Total: len(c),
	}
}

// NewCheck returns the JSON representation of c.
func NewCheck(c batch.Check) Check {
	return Check{
		Item:      string(c.Item),
		Done:      c.Done,
		NotNeeded: c.NotNeeded,
	}
}

// formatDate returns the day of t as "YYYY-MM-DD", or "" for the zero time.
func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.Format(time.DateOnly)
}
