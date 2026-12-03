package handler

import (
	"net/http"

	"github.com/go-playground/validator/v10"

	"gobrew/pkg/presenter"
	"gobrew/pkg/recipe/hop"
)

// Recipe serves the recipe calculation endpoints. It is safe for concurrent
// use.
type Recipe struct {
	validate *validator.Validate
}

// NewRecipe returns a ready-to-use Recipe handler.
func NewRecipe() *Recipe {
	return &Recipe{validate: newValidator()}
}

// Bitterness handles POST /recipe/calculate/bitterness: it estimates the
// bitterness (IBU) of the boil hop additions in the request body.
//
// It responds 200 with a [presenter.CalculateBitternessResponse], or 400 with
// the list of failed validation rules.
func (h *Recipe) Bitterness(w http.ResponseWriter, r *http.Request) {
	var payload presenter.CalculateBitternessRequest
	if !decodeAndValidate(w, r, h.validate, &payload) {
		return
	}

	hops := make(hop.Hops, len(payload.Hops))
	for i, ph := range payload.Hops {
		hops[i] = ph.ToDomain()
	}

	wortVolume := payload.WortVolume.ToDomain()

	batchSize := wortVolume
	if payload.BatchSize != nil {
		batchSize = payload.BatchSize.ToDomain()
	}

	method := hop.Method(payload.Method)
	ibu := hops.ExpectedBitterness(payload.WortGravity.ToDomain(), wortVolume, batchSize, method)

	writeJSON(w, r, http.StatusOK, presenter.CalculateBitternessResponse{
		Method: string(method),
		IBU:    ibu,
	})
}
