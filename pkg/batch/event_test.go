package batch_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
)

func TestEvent_Status(t *testing.T) {
	t.Parallel()

	start := onDay(7, 9, 0)

	tests := []struct {
		name  string
		event batch.Event
		want  batch.StepStatus
	}{
		{"planned", batch.Event{Kind: batch.ColdCrashEvent}, batch.PendingStep},
		{"started", batch.Event{Kind: batch.ColdCrashEvent, StartedAt: start}, batch.CurrentStep},
		{"ended", batch.Event{Kind: batch.ColdCrashEvent, StartedAt: start, EndedAt: start.Add(time.Hour)}, batch.DoneStep},
	}

	for _, tt := range tests {
		if got := tt.event.Status(); got != tt.want {
			t.Errorf("%s: Status() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestEvent_Validate(t *testing.T) {
	t.Parallel()

	rec := withHops(paleAle())
	start := onDay(7, 9, 0)

	tests := []struct {
		name  string
		event batch.Event
		want  string
	}{
		{"pitch", pitchEvent(), ""},
		{"one-day event", batch.Event{Kind: batch.KrausenEvent, StartDay: 2, EndDay: 2}, ""},
		{"dry hop", batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: new(2)}, ""},
		{
			"ended",
			batch.Event{Kind: batch.ColdCrashEvent, StartDay: 11, EndDay: 13, StartedAt: start, EndedAt: start},
			"",
		},
		{"unknown kind", batch.Event{Kind: "racking"}, "unknown event"},
		{"negative day", batch.Event{Kind: batch.KrausenEvent, StartDay: -1, EndDay: 2}, "start day ≤ end day"},
		{"end before start", batch.Event{Kind: batch.KrausenEvent, StartDay: 3, EndDay: 1}, "start day ≤ end day"},
		{"ended, not started", batch.Event{Kind: batch.KrausenEvent, EndedAt: start}, "without a start"},
		{
			"ends before it starts",
			batch.Event{Kind: batch.KrausenEvent, StartedAt: start, EndedAt: start.Add(-time.Hour)},
			"without a start or before it",
		},
		{
			"temperature not a number",
			batch.Event{Kind: batch.ColdCrashEvent, Temperature: new(temperature.NewInCelsius(math.NaN()))},
			"temperature must be a number",
		},
		{"dry hop without hop", batch.Event{Kind: batch.DryHopEvent}, "dry hop has no hop"},
		{"dry hop out of range", batch.Event{Kind: batch.DryHopEvent, Hop: new(3)}, "not in the recipe"},
		{"dry hop of a boil hop", batch.Event{Kind: batch.DryHopEvent, Hop: new(0)}, "is not a dry hop"},
		{"hop on another kind", batch.Event{Kind: batch.ColdCrashEvent, Hop: new(2)}, "only a dry hop has one"},
		{
			"pitch details on another kind",
			batch.Event{Kind: batch.KrausenEvent, Hydrated: true},
			"only the pitch has them",
		},
		{
			"negative quantity",
			batch.Event{Kind: batch.PitchEvent, Quantity: mass.NewInGram(-1)},
			"quantity must be positive",
		},
		{"negative generation", batch.Event{Kind: batch.PitchEvent, Generation: -1}, "must not be negative"},
	}

	for _, tt := range tests {
		err := tt.event.Validate(rec)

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

func TestLog_ValidateEvent(t *testing.T) {
	t.Parallel()

	pitch := pitchEvent()
	pitch.ID = 1
	dryHop := batch.Event{ID: 2, Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: new(2)}
	log := batch.Log{Events: []batch.Event{pitch, dryHop}}

	tests := []struct {
		name  string
		event batch.Event
		want  string
	}{
		{"the pitch itself", pitch, ""},
		{"a second pitch", pitchEvent(), "pitch is already recorded"},
		{"the same dry hop", batch.Event{Kind: batch.DryHopEvent, Hop: new(2)}, "dry hop 2 is already recorded"},
		{"another dry hop", batch.Event{Kind: batch.DryHopEvent, Hop: new(1)}, ""},
		{"a second cold crash", batch.Event{Kind: batch.ColdCrashEvent}, ""},
	}

	for _, tt := range tests {
		err := log.ValidateEvent(tt.event)

		if tt.want == "" {
			if err != nil {
				t.Errorf("%s: ValidateEvent() = %v, want nil", tt.name, err)
			}

			continue
		}

		if !errors.Is(err, batch.ErrInvalidLog) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: ValidateEvent() = %v, want an ErrInvalidLog containing %q", tt.name, err, tt.want)
		}
	}
}

func TestNewReport_Events(t *testing.T) {
	t.Parallel()

	b := batch.Batch{BrewedOn: day(2026, time.November, 28), WortCorrection: 1.04}
	log := wireframeLog()
	log.Events = wireframeEvents()

	r := report(t, b, withHops(paleAle()), log, onDay(5, 12, 0))

	if r.Brew.Pitch == nil || r.Brew.Pitch.Quantity.InGrams() != 23 {
		t.Errorf("Brew.Pitch = %+v, want the 23 g pitch", r.Brew.Pitch)
	}

	events := r.Fermentation.Events
	if len(events) != len(log.Events) {
		t.Fatalf("Events has %d events, want %d", len(events), len(log.Events))
	}

	wantStatus := []batch.StepStatus{
		batch.DoneStep, batch.DoneStep, batch.PendingStep, batch.PendingStep, batch.PendingStep,
	}

	for i, e := range events {
		if e.Status != wantStatus[i] {
			t.Errorf("Events[%d] (%s).Status = %q, want %q", i, e.Kind, e.Status, wantStatus[i])
		}
	}

	krausen := events[1]
	if krausen.StartedDay == nil || *krausen.StartedDay != 1 || krausen.EndedDay == nil || *krausen.EndedDay != 3 {
		t.Errorf("krausen days = %v, %v, want 1 and 3", krausen.StartedDay, krausen.EndedDay)
	}

	if events[2].StartedDay != nil || events[2].EndedDay != nil {
		t.Errorf("planned dry hop days = %v, %v, want nil", events[2].StartedDay, events[2].EndedDay)
	}

	if r.Fermentation.TargetEvent != "" || r.Fermentation.TargetTemperature.Max.InCelsius() != 22 {
		t.Errorf("target = %q %v, want the yeast's 18–22 °C",
			r.Fermentation.TargetEvent, r.Fermentation.TargetTemperature)
	}
}

func TestNewReport_EventTargetTemperature(t *testing.T) {
	t.Parallel()

	log := wireframeLog()
	log.Events = wireframeEvents()
	log.Events[3].StartedAt = onDay(8, 9, 0)
	log.Measurements = append(log.Measurements, batch.Measurement{
		Stage: batch.FermentationStage, TakenAt: onDay(8, 20, 0), Temperature: new(temperature.NewInCelsius(21.5)),
	})

	fermentation := report(t, batch.Batch{}, withHops(paleAle()), log, onDay(8, 21, 0)).Fermentation

	if fermentation.TargetEvent != batch.DiacetylRestEvent {
		t.Errorf("TargetEvent = %q, want %q", fermentation.TargetEvent, batch.DiacetylRestEvent)
	}

	if minC, maxC := fermentation.TargetTemperature.Min.InCelsius(),
		fermentation.TargetTemperature.Max.InCelsius(); minC != 20 || maxC != 22 {
		t.Errorf("TargetTemperature = %v–%v °C, want 20–22", minC, maxC)
	}

	if !fermentation.InRange {
		t.Error("InRange = false for 21.5 °C in 20–22 °C, want true")
	}

	log.Events[3].EndedAt = onDay(10, 9, 0)
	log.Events[4].StartedAt = onDay(11, 9, 0)

	fermentation = report(t, batch.Batch{}, withHops(paleAle()), log, onDay(11, 21, 0)).Fermentation

	if fermentation.TargetEvent != batch.ColdCrashEvent || fermentation.TargetTemperature.Max.InCelsius() != 3 {
		t.Errorf("target = %q, max %v °C, want the cold crash up to 3 °C",
			fermentation.TargetEvent, fermentation.TargetTemperature.Max.InCelsius())
	}

	if fermentation.InRange {
		t.Error("InRange = true for 21.5 °C in 1–3 °C, want false")
	}
}

// pitchEvent returns the pitch of screen 04: two hydrated 11.5 g packs at
// 18 °C.
func pitchEvent() batch.Event {
	return batch.Event{
		Kind:        batch.PitchEvent,
		StartedAt:   onDay(0, 13, 55),
		EndedAt:     onDay(0, 13, 55),
		Temperature: new(temperature.NewInCelsius(18)),
		Quantity:    mass.NewInGram(23),
		Generation:  1,
		Hydrated:    true,
	}
}

// wireframeEvents returns the events of screen 04 on day 5: the pitch and
// the krausen done, the dry hop, diacetyl rest and cold crash planned.
func wireframeEvents() []batch.Event {
	return []batch.Event{
		pitchEvent(),
		{
			Kind: batch.KrausenEvent, StartDay: 1, EndDay: 3, Description: "Pico no D2",
			StartedAt: onDay(1, 8, 0), EndedAt: onDay(3, 7, 50),
		},
		{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: new(2)},
		{
			Kind: batch.DiacetylRestEvent, StartDay: 8, EndDay: 10, Description: "Subir para 21 °C",
			Temperature: new(temperature.NewInCelsius(21)),
		},
		{
			Kind: batch.ColdCrashEvent, StartDay: 11, EndDay: 13, Description: "2 °C por 3 dias",
			Temperature: new(temperature.NewInCelsius(2)),
		},
	}
}
