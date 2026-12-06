package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/recipe/equipment"
)

const (
	selectProfile = `
SELECT id, name, batch_size_l, pre_boil_volume_l, post_boil_volume_l,
       efficiency, boil_time_min, bitterness_method, elevation_m
FROM equipment_profile`
)

type (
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

	return row.toDomain(row.ID, row.Name), nil
}

// List returns every profile, ordered by ID.
func (r *EquipmentRepository) List(ctx context.Context) ([]equipment.Profile, error) {
	var rows []profileRow
	if err := r.db.SelectContext(ctx, &rows, selectProfile+" ORDER BY id"); err != nil {
		return nil, fmt.Errorf("select equipment profiles: %w", err)
	}

	profiles := make([]equipment.Profile, len(rows))
	for i, row := range rows {
		profiles[i] = row.toDomain(row.ID, row.Name)
	}

	return profiles, nil
}

// Update replaces the profile with the ID of p, or returns an error wrapping
// [usecase.ErrNotFound]. Recipes copied from it keep their own values.
func (r *EquipmentRepository) Update(ctx context.Context, p equipment.Profile) error {
	row := profileRow{ID: p.ID, Name: p.Name, equipmentRow: newEquipmentRow(p)}

	result, err := r.db.NamedExecContext(ctx, `
		UPDATE equipment_profile
		SET name = :name, batch_size_l = :batch_size_l, pre_boil_volume_l = :pre_boil_volume_l,
		    post_boil_volume_l = :post_boil_volume_l, efficiency = :efficiency,
		    boil_time_min = :boil_time_min, bitterness_method = :bitterness_method,
		    elevation_m = :elevation_m
		WHERE id = :id`, row)
	if err != nil {
		return fmt.Errorf("update equipment profile: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update equipment profile: %w", err)
	}

	return nil
}

// Delete removes the profile with the ID, or returns an error wrapping
// [usecase.ErrNotFound]. Recipes copied from it keep their values and lose
// the reference (equipment_profile_id becomes NULL).
func (r *EquipmentRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM equipment_profile WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete equipment profile: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete equipment profile: %w", err)
	}

	return nil
}
