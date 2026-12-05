package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
)

const (
	selectProfile = `
SELECT id, name, batch_size_l, pre_boil_volume_l, post_boil_volume_l,
       efficiency, boil_time_min, bitterness_method, elevation_m
FROM equipment_profile`
)

type (
	// equipmentRow is the batch values of an equipment_profile or recipe row.
	equipmentRow struct {
		BatchSize        float64         `db:"batch_size_l"`
		PreBoilVolume    float64         `db:"pre_boil_volume_l"`
		PostBoilVolume   sql.NullFloat64 `db:"post_boil_volume_l"`
		Efficiency       float64         `db:"efficiency"`
		BoilTime         int             `db:"boil_time_min"`
		BitternessMethod string          `db:"bitterness_method"`
		Elevation        float64         `db:"elevation_m"`
	}

	profileRow struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
		equipmentRow
	}

	// EquipmentRepository stores equipment profiles in the equipment_profile
	// table.
	EquipmentRepository struct {
		db *sqlx.DB
	}
)

// NewEquipmentRepository returns the repository on db.
func NewEquipmentRepository(db *sqlx.DB) *EquipmentRepository {
	return &EquipmentRepository{db: db}
}

func newEquipmentRow(p equipment.Profile) equipmentRow {
	return equipmentRow{
		BatchSize:        p.BatchSize.InLiters(),
		PreBoilVolume:    p.PreBoilVolume.InLiters(),
		PostBoilVolume:   nullPositive(p.PostBoilVolume.InLiters()),
		Efficiency:       p.Efficiency,
		BoilTime:         p.BoilTime,
		BitternessMethod: string(p.BitternessMethod),
		Elevation:        p.ElevationInMeters,
	}
}

// Create stores the profile, ignoring its ID, and returns the new ID.
func (r *EquipmentRepository) Create(ctx context.Context, p equipment.Profile) (int64, error) {
	row := profileRow{Name: p.Name, equipmentRow: newEquipmentRow(p)}

	query, args, err := r.db.BindNamed(`
		INSERT INTO equipment_profile (name, batch_size_l, pre_boil_volume_l, post_boil_volume_l,
		                               efficiency, boil_time_min, bitterness_method, elevation_m)
		VALUES (:name, :batch_size_l, :pre_boil_volume_l, :post_boil_volume_l,
		        :efficiency, :boil_time_min, :bitterness_method, :elevation_m)
		RETURNING id`, row)
	if err != nil {
		return 0, fmt.Errorf("bind equipment profile: %w", err)
	}

	var id int64
	if err := r.db.GetContext(ctx, &id, query, args...); err != nil {
		return 0, fmt.Errorf("insert equipment profile: %w", err)
	}

	return id, nil
}

// Get returns the profile with the ID, or an error wrapping
// [usecase.ErrNotFound].
func (r *EquipmentRepository) Get(ctx context.Context, id int64) (equipment.Profile, error) {
	var row profileRow
	if err := r.db.GetContext(ctx, &row, selectProfile+" WHERE id = $1", id); err != nil {
		return equipment.Profile{}, fmt.Errorf("select equipment profile: %w", notFound(err))
	}

	return row.profile(row.ID, row.Name), nil
}

// List returns every profile, ordered by ID.
func (r *EquipmentRepository) List(ctx context.Context) ([]equipment.Profile, error) {
	var rows []profileRow
	if err := r.db.SelectContext(ctx, &rows, selectProfile+" ORDER BY id"); err != nil {
		return nil, fmt.Errorf("select equipment profiles: %w", err)
	}

	profiles := make([]equipment.Profile, len(rows))
	for i, row := range rows {
		profiles[i] = row.profile(row.ID, row.Name)
	}

	return profiles, nil
}

func (r equipmentRow) profile(id int64, name string) equipment.Profile {
	p := equipment.Profile{
		ID:                id,
		Name:              name,
		BatchSize:         volume.NewInLiter(r.BatchSize),
		PreBoilVolume:     volume.NewInLiter(r.PreBoilVolume),
		Efficiency:        r.Efficiency,
		BoilTime:          r.BoilTime,
		BitternessMethod:  hop.Method(r.BitternessMethod),
		ElevationInMeters: r.Elevation,
	}

	if r.PostBoilVolume.Valid {
		p.PostBoilVolume = volume.NewInLiter(r.PostBoilVolume.Float64)
	}

	return p
}
