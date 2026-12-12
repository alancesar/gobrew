package logbook

import (
	"fmt"
	"strings"
	"time"

	"gobrew/internal/handler"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

type (
	// stepRequest is the JSON body of a brew-day step. Times are RFC 3339;
	// the completion is left out while the step is not completed.
	stepRequest struct {
		StartedAt   string `json:"started_at"`
		CompletedAt string `json:"completed_at"`
	}

	// additionRequest is the JSON body of a boil hop or misc addition.
	additionRequest struct {
		AddedAt string `json:"added_at"`
	}

	// measurementRequest is the JSON body of a measurement. A value left
	// out is not measured: volumes are in liters, temperatures in °C, and the
	// gravity is in the unit named by gravity_unit ("sg", the default, or
	// "brix").
	measurementRequest struct {
		Stage        string   `json:"stage"`
		TakenAt      string   `json:"taken_at"`
		Point        string   `json:"point"`
		Description  string   `json:"description"`
		VolumeL      *float64 `json:"volume_l"`
		TemperatureC *float64 `json:"temperature_c"`
		PH           *float64 `json:"ph"`
		Gravity      *float64 `json:"gravity"`
		GravityUnit  string   `json:"gravity_unit"`
	}
)

// toDomain returns the step of stage the request describes, or an error
// wrapping [handler.ErrInvalidBody] for a malformed time.
func (q stepRequest) toDomain(stage batch.Stage) (batch.StepLog, error) {
	started, err := parseTime("started_at", q.StartedAt)
	if err != nil {
		return batch.StepLog{}, err
	}

	completed, err := parseTime("completed_at", q.CompletedAt)
	if err != nil {
		return batch.StepLog{}, err
	}

	return batch.StepLog{Stage: stage, StartedAt: started, CompletedAt: completed}, nil
}

// toTime returns the time of the addition, or an error wrapping
// [handler.ErrInvalidBody].
func (q additionRequest) toTime() (time.Time, error) {
	return parseTime("added_at", q.AddedAt)
}

// toDomain returns the measurement the request describes, or an error
// wrapping [handler.ErrInvalidBody] for a malformed time or unknown gravity
// unit.
func (q measurementRequest) toDomain() (batch.Measurement, error) {
	taken, err := parseTime("taken_at", q.TakenAt)
	if err != nil {
		return batch.Measurement{}, err
	}

	m := batch.Measurement{
		Stage:       batch.Stage(q.Stage),
		TakenAt:     taken,
		Point:       batch.Point(q.Point),
		Description: q.Description,
		PH:          q.PH,
	}

	if q.VolumeL != nil {
		v := volume.NewInLiter(*q.VolumeL)
		m.Volume = &v
	}

	if q.TemperatureC != nil {
		t := temperature.NewInCelsius(*q.TemperatureC)
		m.Temperature = &t
	}

	if q.Gravity != nil {
		g, err := q.gravity()
		if err != nil {
			return batch.Measurement{}, err
		}

		m.Gravity = &g
	}

	return m, nil
}

func (q measurementRequest) gravity() (density.Density, error) {
	switch strings.ToLower(q.GravityUnit) {
	case "", "sg":
		return density.NewInSG(*q.Gravity), nil
	case "brix":
		return density.NewInBrix(*q.Gravity), nil
	default:
		return density.Density{}, fmt.Errorf("%w: gravity_unit must be sg or brix", handler.ErrInvalidBody)
	}
}

// parseTime parses an RFC 3339 time. An empty raw is not given: it returns
// the zero time.
func parseTime(field, raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}

	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s must be a time as RFC 3339", handler.ErrInvalidBody, field)
	}

	return t.UTC(), nil
}
