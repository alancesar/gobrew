package entity

import (
	"database/sql"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
)

type (
	// Equipment holds the batch columns shared by equipment_profile and recipe
	// rows.
	Equipment struct {
		BatchSize        float64         `db:"batch_size_l"`
		PreBoilVolume    float64         `db:"pre_boil_volume_l"`
		PostBoilVolume   sql.NullFloat64 `db:"post_boil_volume_l"`
		Efficiency       float64         `db:"efficiency"`
		BoilTime         int             `db:"boil_time_min"`
		BitternessMethod string          `db:"bitterness_method"`
		Elevation        float64         `db:"elevation_m"`
	}
)

func newEquipment(p equipment.Profile) Equipment {
	return Equipment{
		BatchSize:        p.BatchSize.InLiters(),
		PreBoilVolume:    p.PreBoilVolume.InLiters(),
		PostBoilVolume:   nullPositive(p.PostBoilVolume.InLiters()),
		Efficiency:       p.Efficiency,
		BoilTime:         p.BoilTime,
		BitternessMethod: string(p.BitternessMethod),
		Elevation:        p.ElevationInMeters,
	}
}

func (e Equipment) toDomain(id int64, name string) equipment.Profile {
	p := equipment.Profile{
		ID:                id,
		Name:              name,
		BatchSize:         volume.NewInLiter(e.BatchSize),
		PreBoilVolume:     volume.NewInLiter(e.PreBoilVolume),
		Efficiency:        e.Efficiency,
		BoilTime:          e.BoilTime,
		BitternessMethod:  hop.Method(e.BitternessMethod),
		ElevationInMeters: e.Elevation,
	}

	if e.PostBoilVolume.Valid {
		p.PostBoilVolume = volume.NewInLiter(e.PostBoilVolume.Float64)
	}

	return p
}
