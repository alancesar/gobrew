package logbook

import (
	"fmt"

	"gobrew/internal/handler"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/carbonation"
)

type (
	// carbonationRequest is the JSON body of the carbonation step. A forced
	// carbonation gives pressure_bar, temperature_c and optionally
	// elevation_m; priming gives target_volumes and sugar ("sucrose" or
	// "dextrose"), and optionally temperature_c and volume_l. Anything left
	// out is not given.
	carbonationRequest struct {
		Method        string   `json:"method"`
		PressureBar   *float64 `json:"pressure_bar"`
		TemperatureC  *float64 `json:"temperature_c"`
		ElevationM    *float64 `json:"elevation_m"`
		TargetVolumes *float64 `json:"target_volumes"`
		Sugar         string   `json:"sugar"`
		VolumeL       *float64 `json:"volume_l"`
		Days          int      `json:"days"`
	}

	// packagingRequest is the JSON body of the packaging step, with volumes
	// in liters. A losses_l of 0 is a value; left out, the report derives it.
	packagingRequest struct {
		KegVolumeL  *float64 `json:"keg_volume_l"`
		BottleCount int      `json:"bottle_count"`
		BottleSizeL *float64 `json:"bottle_size_l"`
		LossesL     *float64 `json:"losses_l"`
		Label       string   `json:"label"`
	}

	// conditioningRequest is the JSON body of the conditioning step. The date
	// is YYYY-MM-DD and the temperature in °C.
	conditioningRequest struct {
		Days         int      `json:"days"`
		TemperatureC *float64 `json:"temperature_c"`
		EndedOn      string   `json:"ended_on"`
		Notes        string   `json:"notes"`
	}

	// tastingRequest is the JSON body of the tasting. The date is
	// YYYY-MM-DD and the scores are in [0, 5]; a score left out is not given.
	tastingRequest struct {
		TastedOn    string   `json:"tasted_on"`
		Appearance  *float64 `json:"appearance"`
		Aroma       *float64 `json:"aroma"`
		Flavor      *float64 `json:"flavor"`
		Body        *float64 `json:"body"`
		Carbonation *float64 `json:"carbonation"`
		Overall     *float64 `json:"overall"`
		Impressions string   `json:"impressions"`
		NextTime    string   `json:"next_time"`
	}
)

// toDomain returns the carbonation the request describes, or an error
// wrapping [handler.ErrInvalidBody] for an unknown sugar.
func (q carbonationRequest) toDomain() (batch.Carbonation, error) {
	c := batch.Carbonation{
		Method:        batch.CarbonationMethod(q.Method),
		Temperature:   celsius(q.TemperatureC),
		Elevation:     q.ElevationM,
		TargetVolumes: q.TargetVolumes,
		Volume:        liters(q.VolumeL),
		Days:          q.Days,
	}

	if q.PressureBar != nil {
		p := pressure.NewInBar(*q.PressureBar)
		c.Pressure = &p
	}

	if q.Sugar != "" {
		sugar, err := carbonation.ParseSugar(q.Sugar)
		if err != nil {
			return batch.Carbonation{}, fmt.Errorf("%w: %w", handler.ErrInvalidBody, err)
		}

		c.Sugar = sugar
	}

	return c, nil
}

// toDomain returns the packaging the request describes.
func (q packagingRequest) toDomain() batch.Packaging {
	return batch.Packaging{
		KegVolume:   liters(q.KegVolumeL),
		BottleCount: q.BottleCount,
		BottleSize:  liters(q.BottleSizeL),
		Losses:      liters(q.LossesL),
		Label:       q.Label,
	}
}

// toDomain returns the conditioning the request describes, or an error
// wrapping [handler.ErrInvalidBody] for a malformed date.
func (q conditioningRequest) toDomain() (batch.Conditioning, error) {
	ended, err := handler.ParseDate("ended_on", q.EndedOn)
	if err != nil {
		return batch.Conditioning{}, err
	}

	return batch.Conditioning{
		Days:        q.Days,
		Temperature: celsius(q.TemperatureC),
		EndedOn:     ended,
		Notes:       q.Notes,
	}, nil
}

// toDomain returns the tasting the request describes, or an error wrapping
// [handler.ErrInvalidBody] for a malformed date.
func (q tastingRequest) toDomain() (batch.Tasting, error) {
	tasted, err := handler.ParseDate("tasted_on", q.TastedOn)
	if err != nil {
		return batch.Tasting{}, err
	}

	return batch.Tasting{
		TastedOn:    tasted,
		Appearance:  q.Appearance,
		Aroma:       q.Aroma,
		Flavor:      q.Flavor,
		Body:        q.Body,
		Carbonation: q.Carbonation,
		Overall:     q.Overall,
		Impressions: q.Impressions,
		NextTime:    q.NextTime,
	}, nil
}

// liters returns the volume of l liters, or nil when l is nil.
func liters(l *float64) *volume.Volume {
	if l == nil {
		return nil
	}

	v := volume.NewInLiter(*l)

	return &v
}
