package presenter

import (
	"gobrew/pkg/recipe/equipment"
)

type (
	// EquipmentProfile is the JSON representation of an equipment profile:
	// volumes in liters, efficiency as a decimal fraction (0.72 is 72%).
	EquipmentProfile struct {
		ID               int64   `json:"id,omitempty"`
		Name             string  `json:"name"`
		BatchSizeL       float64 `json:"batch_size_l"`
		PreBoilVolumeL   float64 `json:"pre_boil_volume_l"`
		PostBoilVolumeL  float64 `json:"post_boil_volume_l,omitempty"`
		Efficiency       float64 `json:"efficiency"`
		BoilTimeMin      int     `json:"boil_time_min"`
		BitternessMethod string  `json:"bitterness_method"`
		ElevationM       float64 `json:"elevation_m,omitempty"`
	}
)

// NewEquipmentProfile returns the JSON representation of p.
func NewEquipmentProfile(p equipment.Profile) EquipmentProfile {
	return EquipmentProfile{
		ID:               p.ID,
		Name:             p.Name,
		BatchSizeL:       p.BatchSize.InLiters(),
		PreBoilVolumeL:   p.PreBoilVolume.InLiters(),
		PostBoilVolumeL:  p.PostBoilVolume.InLiters(),
		Efficiency:       p.Efficiency,
		BoilTimeMin:      p.BoilTime,
		BitternessMethod: string(p.BitternessMethod),
		ElevationM:       p.ElevationInMeters,
	}
}
