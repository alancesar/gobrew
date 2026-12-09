package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
)

type (
	// BatchEvent is the database row of the batch_event table.
	BatchEvent struct {
		ID          int64           `db:"id"`
		BatchID     int64           `db:"batch_id"`
		Kind        string          `db:"kind"`
		StartDay    int             `db:"start_day"`
		EndDay      int             `db:"end_day"`
		StartedAt   sql.NullTime    `db:"started_at"`
		EndedAt     sql.NullTime    `db:"ended_at"`
		Description string          `db:"description"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		HopIndex    sql.NullInt64   `db:"hop_index"`
		Yeast       sql.NullFloat64 `db:"yeast_g"`
		Generation  sql.NullInt64   `db:"generation"`
		Hydrated    bool            `db:"hydrated"`
	}
)

// NewBatchEvent maps the event of the batch to its database row, in °C and
// grams; zero times and values not given are NULL.
func NewBatchEvent(batchID int64, e batch.Event) BatchEvent {
	row := BatchEvent{
		ID:          e.ID,
		BatchID:     batchID,
		Kind:        string(e.Kind),
		StartDay:    e.StartDay,
		EndDay:      e.EndDay,
		StartedAt:   sql.NullTime{Time: e.StartedAt, Valid: !e.StartedAt.IsZero()},
		EndedAt:     sql.NullTime{Time: e.EndedAt, Valid: !e.EndedAt.IsZero()},
		Description: e.Description,
		Yeast:       nullPositive(e.Quantity.InGrams()),
		Generation:  nullPositiveInt(int64(e.Generation)),
		Hydrated:    e.Hydrated,
	}

	if e.Temperature != nil {
		row.Temperature = nullFloat(e.Temperature.InCelsius())
	}

	if e.Hop != nil {
		row.HopIndex = sql.NullInt64{Int64: int64(*e.Hop), Valid: true}
	}

	return row
}

// ToDomain maps the database row back to its domain event.
func (e BatchEvent) ToDomain() batch.Event {
	d := batch.Event{
		ID:          e.ID,
		Kind:        batch.EventKind(e.Kind),
		StartDay:    e.StartDay,
		EndDay:      e.EndDay,
		StartedAt:   e.StartedAt.Time,
		EndedAt:     e.EndedAt.Time,
		Description: e.Description,
		Generation:  int(e.Generation.Int64),
		Hydrated:    e.Hydrated,
	}

	if e.Temperature.Valid {
		t := temperature.NewInCelsius(e.Temperature.Float64)
		d.Temperature = &t
	}

	if e.HopIndex.Valid {
		i := int(e.HopIndex.Int64)
		d.Hop = &i
	}

	if e.Yeast.Valid {
		d.Quantity = mass.NewInGram(e.Yeast.Float64)
	}

	return d
}
