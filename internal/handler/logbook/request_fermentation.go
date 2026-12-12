package logbook

import (
	"gobrew/internal/handler"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
)

type (
	// eventRequest is the JSON body of a fermentation event. Days are Dn
	// from the brew day, times are RFC 3339 and left out while the event is
	// not started or ended. The yeast details (quantity_g, generation,
	// hydrated) are for a pitch only, hop for a dry hop only.
	eventRequest struct {
		Kind         string   `json:"kind"`
		StartDay     int      `json:"start_day"`
		EndDay       int      `json:"end_day"`
		StartedAt    string   `json:"started_at"`
		EndedAt      string   `json:"ended_at"`
		Description  string   `json:"description"`
		TemperatureC *float64 `json:"temperature_c"`
		Hop          *int     `json:"hop"`
		QuantityG    float64  `json:"quantity_g"`
		Generation   int      `json:"generation"`
		Hydrated     bool     `json:"hydrated"`
	}

	// maturationRequest is the JSON body of the maturation step. Dates are
	// YYYY-MM-DD and temperatures in °C; anything left out is not given.
	maturationRequest struct {
		Vessel       string   `json:"vessel"`
		Barrel       string   `json:"barrel"`
		StartedOn    string   `json:"started_on"`
		Days         int      `json:"days"`
		TemperatureC *float64 `json:"temperature_c"`
		EndedOn      string   `json:"ended_on"`
		Notes        string   `json:"notes"`
	}

	// maturationAdditionRequest is the JSON body of an ingredient added
	// during maturation: misc is its index in the recipe, or left out for an
	// ad hoc ingredient named by name. The unit is g, ml or item.
	maturationAdditionRequest struct {
		Misc      *int    `json:"misc"`
		Name      string  `json:"name"`
		Amount    float64 `json:"amount"`
		Unit      string  `json:"unit"`
		AddedAt   string  `json:"added_at"`
		RemovedAt string  `json:"removed_at"`
		Notes     string  `json:"notes"`
	}
)

// toDomain returns the event the request describes, or an error wrapping
// [handler.ErrInvalidBody] for a malformed time.
func (q eventRequest) toDomain() (batch.Event, error) {
	started, err := parseTime("started_at", q.StartedAt)
	if err != nil {
		return batch.Event{}, err
	}

	ended, err := parseTime("ended_at", q.EndedAt)
	if err != nil {
		return batch.Event{}, err
	}

	return batch.Event{
		Kind:        batch.EventKind(q.Kind),
		StartDay:    q.StartDay,
		EndDay:      q.EndDay,
		StartedAt:   started,
		EndedAt:     ended,
		Description: q.Description,
		Temperature: celsius(q.TemperatureC),
		Hop:         q.Hop,
		Quantity:    mass.NewInGram(q.QuantityG),
		Generation:  q.Generation,
		Hydrated:    q.Hydrated,
	}, nil
}

// toDomain returns the maturation the request describes, or an error
// wrapping [handler.ErrInvalidBody] for a malformed date.
func (q maturationRequest) toDomain() (batch.Maturation, error) {
	started, err := handler.ParseDate("started_on", q.StartedOn)
	if err != nil {
		return batch.Maturation{}, err
	}

	ended, err := handler.ParseDate("ended_on", q.EndedOn)
	if err != nil {
		return batch.Maturation{}, err
	}

	return batch.Maturation{
		Vessel:      batch.Vessel(q.Vessel),
		Barrel:      q.Barrel,
		StartedOn:   started,
		Days:        q.Days,
		Temperature: celsius(q.TemperatureC),
		EndedOn:     ended,
		Notes:       q.Notes,
	}, nil
}

// toDomain returns the maturation addition the request describes, or an
// error wrapping [handler.ErrInvalidBody] for a malformed time.
func (q maturationAdditionRequest) toDomain() (batch.MaturationAddition, error) {
	added, err := parseTime("added_at", q.AddedAt)
	if err != nil {
		return batch.MaturationAddition{}, err
	}

	removed, err := parseTime("removed_at", q.RemovedAt)
	if err != nil {
		return batch.MaturationAddition{}, err
	}

	return batch.MaturationAddition{
		Misc:      q.Misc,
		Name:      q.Name,
		Amount:    q.Amount,
		Unit:      recipe.MiscUnit(q.Unit),
		AddedAt:   added,
		RemovedAt: removed,
		Notes:     q.Notes,
	}, nil
}

// celsius returns the temperature of c °C, or nil when c is nil.
func celsius(c *float64) *temperature.Temperature {
	if c == nil {
		return nil
	}

	t := temperature.NewInCelsius(*c)

	return &t
}
