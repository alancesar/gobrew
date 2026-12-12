package batch

import (
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	// LowSeverity is an incident with no effect on the beer expected.
	LowSeverity Severity = "low"
	// MediumSeverity is an incident that may affect the beer.
	MediumSeverity Severity = "medium"
	// HighSeverity is an incident that puts the batch at risk.
	HighSeverity Severity = "high"
)

var (
	// PhotoTypes maps the media types accepted for a photo to the extension
	// of its stored file.
	PhotoTypes = map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
		"image/heic": ".heic",
	}

	severities = []Severity{LowSeverity, MediumSeverity, HighSeverity}
)

type (
	// Severity is how serious an [Incident] is.
	Severity string

	// Incident is something that went wrong with the batch, at a stage, with
	// any photos of it.
	Incident struct {
		// ID identifies a stored incident; zero means not stored yet.
		ID          int64
		Stage       Stage
		OccurredAt  time.Time
		Title       string
		Description string
		Severity    Severity
		// Photos is ordered by upload. They are added once uploaded, never
		// with the incident.
		Photos []Photo
	}

	// Photo is a picture of an incident, kept in the object storage.
	Photo struct {
		// ID identifies a stored photo; zero means not stored yet.
		ID int64
		// Key names the object in the storage.
		Key         string
		ContentType string
		UploadedAt  time.Time
	}

	// IncidentState is an incident with the day it occurred.
	IncidentState struct {
		Incident
		// Day is n in "Dn", from the brew day (see [Batch.Day]); nil
		// without a brew day.
		Day *int
	}
)

// Incident returns the incident with the ID, and false when there is none.
func (l Log) Incident(id int64) (Incident, bool) {
	i := slices.IndexFunc(l.Incidents, func(inc Incident) bool { return inc.ID == id })
	if i < 0 {
		return Incident{}, false
	}

	return l.Incidents[i], true
}

// Validate returns every problem in the incident, joined, each wrapping
// [ErrInvalidLog]. It needs a known stage, a time, a title and a known
// severity.
func (i Incident) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if !slices.Contains(stages, i.Stage) {
		invalid("unknown stage %q", i.Stage)
	}

	if i.OccurredAt.IsZero() {
		invalid("incident has no time")
	}

	if strings.TrimSpace(i.Title) == "" {
		invalid("incident has no title")
	}

	if !slices.Contains(severities, i.Severity) {
		invalid("unknown severity %q", i.Severity)
	}

	return errors.Join(errs...)
}

// incidentStates returns the incidents of the log with their day.
func incidentStates(b Batch, log Log) []IncidentState {
	states := make([]IncidentState, len(log.Incidents))

	for i, inc := range log.Incidents {
		states[i] = IncidentState{Incident: inc, Day: eventDay(b, inc.OccurredAt)}
	}

	return states
}
