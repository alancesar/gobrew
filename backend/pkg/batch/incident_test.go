package batch_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"gobrew/pkg/batch"
)

func TestIncident_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		incident batch.Incident
		want     string
	}{
		{"blow-off", blowOff(), ""},
		{"brew day", func() batch.Incident { i := blowOff(); i.Stage = batch.BoilStage; return i }(), ""},
		{"unknown stage", func() batch.Incident { i := blowOff(); i.Stage = "bottling"; return i }(), "unknown stage"},
		{"no time", func() batch.Incident { i := blowOff(); i.OccurredAt = time.Time{}; return i }(), "no time"},
		{"no title", func() batch.Incident { i := blowOff(); i.Title = "  "; return i }(), "no title"},
		{
			"unknown severity",
			func() batch.Incident { i := blowOff(); i.Severity = "critical"; return i }(),
			"unknown severity",
		},
	}

	for _, tt := range tests {
		err := tt.incident.Validate()

		if tt.want == "" {
			if err != nil {
				t.Errorf("%s: Validate() = %v, want nil", tt.name, err)
			}

			continue
		}

		if !errors.Is(err, batch.ErrInvalidLog) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: Validate() = %v, want an ErrInvalidLog containing %q", tt.name, err, tt.want)
		}
	}
}

func TestLog_Incident(t *testing.T) {
	t.Parallel()

	inc := blowOff()
	inc.ID = 3
	log := batch.Log{Incidents: []batch.Incident{inc}}

	if got, ok := log.Incident(3); !ok || got.Title != inc.Title {
		t.Errorf("Incident(3) = %v, %v, want %q, true", got, ok, inc.Title)
	}

	if _, ok := log.Incident(4); ok {
		t.Error("Incident(4) found, want none")
	}
}

func TestNewReport_Incidents(t *testing.T) {
	t.Parallel()

	log := batch.Log{Incidents: []batch.Incident{blowOff()}}

	brewed := report(t, batch.Batch{BrewedOn: day(2026, time.November, 28)}, paleAle(), log, onDay(5, 12, 0))
	if len(brewed.Incidents) != 1 {
		t.Fatalf("Incidents has %d incidents, want 1", len(brewed.Incidents))
	}

	if d := brewed.Incidents[0].Day; d == nil || *d != 2 {
		t.Errorf("Incidents[0].Day = %v, want 2", d)
	}

	planned := report(t, batch.Batch{}, paleAle(), log, onDay(5, 12, 0))
	if d := planned.Incidents[0].Day; d != nil {
		t.Errorf("Incidents[0].Day without a brew day = %d, want nil", *d)
	}
}

// blowOff is the incident of screen 04.
func blowOff() batch.Incident {
	return batch.Incident{
		Stage:       batch.FermentationStage,
		OccurredAt:  onDay(2, 7, 30),
		Title:       "Blow-off transbordou",
		Description: "Mangueira trocada, sem contaminação aparente",
		Severity:    batch.MediumSeverity,
	}
}
