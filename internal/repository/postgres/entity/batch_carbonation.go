package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/carbonation"
)

type (
	// BatchCarbonation is the database row of the batch_carbonation table.
	BatchCarbonation struct {
		BatchID       int64           `db:"batch_id"`
		Method        string          `db:"method"`
		Pressure      sql.NullFloat64 `db:"pressure_bar"`
		Temperature   sql.NullFloat64 `db:"temperature_c"`
		Elevation     sql.NullFloat64 `db:"elevation_m"`
		TargetVolumes sql.NullFloat64 `db:"target_volumes"`
		Sugar         sql.NullString  `db:"sugar"`
		Volume        sql.NullFloat64 `db:"volume_l"`
		Days          sql.NullInt64   `db:"days"`
	}
)

// NewBatchCarbonation maps the carbonation of the batch to its database row,
// in bar, °C, meters and liters; omitted values and zero days are NULL.
func NewBatchCarbonation(batchID int64, c batch.Carbonation) BatchCarbonation {
	row := BatchCarbonation{
		BatchID: batchID,
		Method:  string(c.Method),
		Sugar:   nullString(c.Sugar.String()),
		Days:    nullPositiveInt(int64(c.Days)),
	}

	if c.Pressure != nil {
		row.Pressure = nullFloat(c.Pressure.InBar())
	}

	if c.Temperature != nil {
		row.Temperature = nullFloat(c.Temperature.InCelsius())
	}

	if c.Elevation != nil {
		row.Elevation = nullFloat(*c.Elevation)
	}

	if c.TargetVolumes != nil {
		row.TargetVolumes = nullFloat(*c.TargetVolumes)
	}

	if c.Volume != nil {
		row.Volume = nullFloat(c.Volume.InLiters())
	}

	return row
}

// ToDomain maps the database row back to its domain carbonation.
func (c BatchCarbonation) ToDomain() batch.Carbonation {
	d := batch.Carbonation{
		Method: batch.CarbonationMethod(c.Method),
		Days:   int(c.Days.Int64),
	}

	if c.Pressure.Valid {
		p := pressure.NewInBar(c.Pressure.Float64)
		d.Pressure = &p
	}

	if c.Temperature.Valid {
		t := temperature.NewInCelsius(c.Temperature.Float64)
		d.Temperature = &t
	}

	if c.Elevation.Valid {
		d.Elevation = &c.Elevation.Float64
	}

	if c.TargetVolumes.Valid {
		d.TargetVolumes = &c.TargetVolumes.Float64
	}

	if c.Sugar.Valid {
		if s, err := carbonation.ParseSugar(c.Sugar.String); err == nil {
			d.Sugar = s
		}
	}

	if c.Volume.Valid {
		v := volume.NewInLiter(c.Volume.Float64)
		d.Volume = &v
	}

	return d
}
