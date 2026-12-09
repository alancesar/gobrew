package entity

import (
	"database/sql"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

const (
	// sgUnit and brixUnit are the gravity_unit values: a hydrometer reading
	// in SG, a refractometer reading in Brix.
	sgUnit   = "sg"
	brixUnit = "brix"
)

var (
	// gravityUnits maps a density unit symbol to its gravity_unit value.
	gravityUnits = map[string]string{
		density.SG.Symbol():   sgUnit,
		density.Brix.Symbol(): brixUnit,
	}
)

type (
	// BatchMeasurement is the database row of the batch_measurement table.
	BatchMeasurement struct {
		ID          int64           `db:"id"`
		BatchID     int64           `db:"batch_id"`
		Stage       string          `db:"stage"`
		TakenAt     time.Time       `db:"taken_at"`
		Point       sql.NullString  `db:"point"`
		Description string          `db:"description"`
		Volume      sql.NullFloat64 `db:"volume_l"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		PH          sql.NullFloat64 `db:"ph"`
		Gravity     sql.NullFloat64 `db:"gravity"`
		GravityUnit sql.NullString  `db:"gravity_unit"`
	}
)

// NewBatchMeasurement maps the measurement of the batch to its database row,
// in liters and °C; values not measured are NULL.
func NewBatchMeasurement(batchID int64, m batch.Measurement) BatchMeasurement {
	row := BatchMeasurement{
		ID:          m.ID,
		BatchID:     batchID,
		Stage:       string(m.Stage),
		TakenAt:     m.TakenAt,
		Point:       nullString(string(m.Point)),
		Description: m.Description,
	}

	if m.Volume != nil {
		row.Volume = nullFloat(m.Volume.InLiters())
	}

	if m.Temperature != nil {
		row.Temperature = nullFloat(m.Temperature.InCelsius())
	}

	if m.PH != nil {
		row.PH = nullFloat(*m.PH)
	}

	if m.Gravity != nil {
		row.Gravity = nullFloat(m.Gravity.Amount())
		row.GravityUnit = nullString(gravityUnits[m.Gravity.Unit()])
	}

	return row
}

// ToDomain maps the database row back to its domain measurement.
func (m BatchMeasurement) ToDomain() batch.Measurement {
	d := batch.Measurement{
		ID:          m.ID,
		Stage:       batch.Stage(m.Stage),
		TakenAt:     m.TakenAt,
		Point:       batch.Point(m.Point.String),
		Description: m.Description,
	}

	if m.Volume.Valid {
		v := volume.NewInLiter(m.Volume.Float64)
		d.Volume = &v
	}

	if m.Temperature.Valid {
		t := temperature.NewInCelsius(m.Temperature.Float64)
		d.Temperature = &t
	}

	if m.PH.Valid {
		d.PH = &m.PH.Float64
	}

	if m.Gravity.Valid {
		unit := density.SG
		if m.GravityUnit.String == brixUnit {
			unit = density.Brix
		}

		g := density.New(m.Gravity.Float64, unit)
		d.Gravity = &g
	}

	return d
}
