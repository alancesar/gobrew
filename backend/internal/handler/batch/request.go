package batch

import (
	"time"

	"gobrew/internal/handler"
	"gobrew/pkg/batch"
)

type (
	// request is the JSON body of a batch. Dates are "YYYY-MM-DD" and left
	// out when not given; the cost is in cents.
	request struct {
		RecipeID           int64   `json:"recipe_id"`
		PlannedOn          string  `json:"planned_on"`
		BrewedOn           string  `json:"brewed_on"`
		PackagedOn         string  `json:"packaged_on"`
		CompletedOn        string  `json:"completed_on"`
		Notes              string  `json:"notes"`
		IngredientsBought  bool    `json:"ingredients_bought"`
		StarterReady       bool    `json:"starter_ready"`
		EstimatedCostCents int64   `json:"estimated_cost_cents"`
		WortCorrection     float64 `json:"wort_correction"`
	}
)

// toDomain returns the batch the request describes, or an error wrapping
// [handler.ErrInvalidBody] for a malformed date.
func (q request) toDomain() (batch.Batch, error) {
	b := batch.Batch{
		RecipeID:          q.RecipeID,
		Notes:             q.Notes,
		IngredientsBought: q.IngredientsBought,
		StarterReady:      q.StarterReady,
		EstimatedCost:     q.EstimatedCostCents,
		WortCorrection:    q.WortCorrection,
	}

	dates := []struct {
		field string
		raw   string
		to    *time.Time
	}{
		{"planned_on", q.PlannedOn, &b.PlannedOn},
		{"brewed_on", q.BrewedOn, &b.BrewedOn},
		{"packaged_on", q.PackagedOn, &b.PackagedOn},
		{"completed_on", q.CompletedOn, &b.CompletedOn},
	}

	for _, date := range dates {
		day, err := handler.ParseDate(date.field, date.raw)
		if err != nil {
			return batch.Batch{}, err
		}

		*date.to = day
	}

	return b, nil
}
