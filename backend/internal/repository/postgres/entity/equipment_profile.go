package entity

import (
	"gobrew/pkg/recipe/equipment"
)

type (
	// EquipmentProfile is the database row of the equipment_profile table.
	EquipmentProfile struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
		Equipment
	}
)

// NewEquipmentProfile maps the domain profile to its database row.
func NewEquipmentProfile(p equipment.Profile) EquipmentProfile {
	return EquipmentProfile{
		ID:        p.ID,
		Name:      p.Name,
		Equipment: newEquipment(p),
	}
}

// ToDomain maps the database row back to its domain equipment profile.
func (p EquipmentProfile) ToDomain() equipment.Profile {
	return p.toDomain(p.ID, p.Name)
}
