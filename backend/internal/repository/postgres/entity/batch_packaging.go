package entity

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/volume"
)

type (
	// BatchPackaging is the database row of the batch_packaging table.
	BatchPackaging struct {
		BatchID     int64           `db:"batch_id"`
		KegVolume   sql.NullFloat64 `db:"keg_volume_l"`
		BottleCount sql.NullInt64   `db:"bottle_count"`
		BottleSize  sql.NullFloat64 `db:"bottle_size_l"`
		Losses      sql.NullFloat64 `db:"losses_l"`
		Label       string          `db:"label"`
	}
)

// NewBatchPackaging maps the packaging of the batch to its database row, in
// liters; omitted volumes and zero bottle count are NULL.
func NewBatchPackaging(batchID int64, p batch.Packaging) BatchPackaging {
	row := BatchPackaging{
		BatchID:     batchID,
		BottleCount: nullPositiveInt(int64(p.BottleCount)),
		Label:       p.Label,
	}

	if p.KegVolume != nil {
		row.KegVolume = nullFloat(p.KegVolume.InLiters())
	}

	if p.BottleSize != nil {
		row.BottleSize = nullFloat(p.BottleSize.InLiters())
	}

	if p.Losses != nil {
		row.Losses = nullFloat(p.Losses.InLiters())
	}

	return row
}

// ToDomain maps the database row back to its domain packaging.
func (p BatchPackaging) ToDomain() batch.Packaging {
	d := batch.Packaging{
		BottleCount: int(p.BottleCount.Int64),
		Label:       p.Label,
	}

	if p.KegVolume.Valid {
		v := volume.NewInLiter(p.KegVolume.Float64)
		d.KegVolume = &v
	}

	if p.BottleSize.Valid {
		v := volume.NewInLiter(p.BottleSize.Float64)
		d.BottleSize = &v
	}

	if p.Losses.Valid {
		v := volume.NewInLiter(p.Losses.Float64)
		d.Losses = &v
	}

	return d
}
