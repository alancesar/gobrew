package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/temperature"
)

type (
	// BatchMaturation is the database row of the batch_maturation table.
	BatchMaturation struct {
		BatchID     int64           `db:"batch_id"`
		Vessel      sql.NullString  `db:"vessel"`
		Barrel      string          `db:"barrel"`
		StartedOn   sql.NullTime    `db:"started_on"`
		Days        sql.NullInt64   `db:"days"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		EndedOn     sql.NullTime    `db:"ended_on"`
		Notes       string          `db:"notes"`
	}
)

// NewBatchMaturation maps the maturation of the batch to its database row, in
// °C; empty vessel, zero dates, zero days and omitted temperature are NULL.
func NewBatchMaturation(batchID int64, m batch.Maturation) BatchMaturation {
	row := BatchMaturation{
		BatchID:   batchID,
		Vessel:    nullString(string(m.Vessel)),
		Barrel:    m.Barrel,
		StartedOn: nullDate(m.StartedOn),
		Days:      nullPositiveInt(int64(m.Days)),
		EndedOn:   nullDate(m.EndedOn),
		Notes:     m.Notes,
	}

	if m.Temperature != nil {
		row.Temperature = nullFloat(m.Temperature.InCelsius())
	}

	return row
}

// ToDomain maps the database row back to its domain maturation.
func (m BatchMaturation) ToDomain() batch.Maturation {
	d := batch.Maturation{
		Vessel:    batch.Vessel(m.Vessel.String),
		Barrel:    m.Barrel,
		StartedOn: dateOf(m.StartedOn),
		Days:      int(m.Days.Int64),
		EndedOn:   dateOf(m.EndedOn),
		Notes:     m.Notes,
	}

	if m.Temperature.Valid {
		t := temperature.NewInCelsius(m.Temperature.Float64)
		d.Temperature = &t
	}

	return d
}
