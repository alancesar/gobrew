package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/temperature"
)

type (
	// BatchConditioning is the database row of the batch_conditioning table.
	BatchConditioning struct {
		BatchID     int64           `db:"batch_id"`
		Days        sql.NullInt64   `db:"days"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		EndedOn     sql.NullTime    `db:"ended_on"`
		Notes       string          `db:"notes"`
	}
)

// NewBatchConditioning maps the conditioning of the batch to its database row,
// in °C; zero days, omitted temperature and zero end date are NULL.
func NewBatchConditioning(batchID int64, c batch.Conditioning) BatchConditioning {
	row := BatchConditioning{
		BatchID: batchID,
		Days:    nullPositiveInt(int64(c.Days)),
		EndedOn: nullDate(c.EndedOn),
		Notes:   c.Notes,
	}

	if c.Temperature != nil {
		row.Temperature = nullFloat(c.Temperature.InCelsius())
	}

	return row
}

// ToDomain maps the database row back to its domain conditioning.
func (c BatchConditioning) ToDomain() batch.Conditioning {
	d := batch.Conditioning{
		Days:    int(c.Days.Int64),
		EndedOn: dateOf(c.EndedOn),
		Notes:   c.Notes,
	}

	if c.Temperature.Valid {
		t := temperature.NewInCelsius(c.Temperature.Float64)
		d.Temperature = &t
	}

	return d
}
