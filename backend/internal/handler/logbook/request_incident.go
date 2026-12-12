package logbook

import "gobrew/pkg/batch"

type (
	// incidentRequest is the JSON body of an incident. The time is RFC 3339;
	// the severity is low, medium or high. Photos are added apart.
	incidentRequest struct {
		Stage       string `json:"stage"`
		OccurredAt  string `json:"occurred_at"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Severity    string `json:"severity"`
	}

	// photoUploadRequest is the JSON body that asks where to upload a photo:
	// its media type, such as image/jpeg.
	photoUploadRequest struct {
		ContentType string `json:"content_type"`
	}

	// photoRequest is the JSON body that records an uploaded photo by the key
	// the upload request gave.
	photoRequest struct {
		Key string `json:"key"`
	}
)

// toDomain returns the incident the request describes, or an error wrapping
// [handler.ErrInvalidBody] for a malformed time.
func (q incidentRequest) toDomain() (batch.Incident, error) {
	at, err := parseTime("occurred_at", q.OccurredAt)
	if err != nil {
		return batch.Incident{}, err
	}

	return batch.Incident{
		Stage:       batch.Stage(q.Stage),
		OccurredAt:  at,
		Title:       q.Title,
		Description: q.Description,
		Severity:    batch.Severity(q.Severity),
	}, nil
}
