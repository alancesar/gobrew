package logbook_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
	"gobrew/pkg/usecase"
)

func (f *fakeService) AddEvent(_ context.Context, id int64, e batch.Event) (batch.Event, error) {
	f.batchID, f.event = id, e
	e.ID = 21

	return e, f.err
}

func (f *fakeService) UpdateEvent(_ context.Context, id int64, e batch.Event) error {
	f.batchID, f.event = id, e

	return f.err
}

func (f *fakeService) DeleteEvent(_ context.Context, id, eventID int64) error {
	f.batchID, f.deleted[0] = id, eventID

	return f.err
}

func (f *fakeService) SaveMaturation(_ context.Context, id int64, m batch.Maturation) error {
	f.batchID, f.maturation = id, m

	return f.err
}

func (f *fakeService) DeleteMaturation(_ context.Context, id int64) error {
	f.batchID, f.deletedMat = id, true

	return f.err
}

func (f *fakeService) AddMaturationAddition(_ context.Context, id int64, a batch.MaturationAddition) (batch.MaturationAddition, error) {
	f.batchID, f.addition = id, a
	a.ID = 31

	return a, f.err
}

func (f *fakeService) UpdateMaturationAddition(_ context.Context, id int64, a batch.MaturationAddition) error {
	f.batchID, f.addition = id, a

	return f.err
}

func (f *fakeService) DeleteMaturationAddition(_ context.Context, id, additionID int64) error {
	f.batchID, f.deleted[0] = id, additionID

	return f.err
}

func (f *fakeService) AddIncident(_ context.Context, id int64, i batch.Incident) (batch.Incident, error) {
	f.batchID, f.incident = id, i
	i.ID = 41

	return i, f.err
}

func (f *fakeService) UpdateIncident(_ context.Context, id int64, i batch.Incident) error {
	f.batchID, f.incident = id, i

	return f.err
}

func (f *fakeService) DeleteIncident(_ context.Context, id, incidentID int64) error {
	f.batchID, f.deleted[0] = id, incidentID

	return f.err
}

func (f *fakeService) RequestPhotoUpload(_ context.Context, id, incidentID int64, contentType string) (usecase.PhotoUpload, error) {
	f.batchID, f.deleted[0], f.contentTyp = id, incidentID, contentType

	return usecase.PhotoUpload{
		Key:    "batches/4/incidents/41/abc.jpg",
		Method: http.MethodPut,
		URL:    "http://storage/put",
		Header: http.Header{"Content-Type": {contentType}},
	}, f.err
}

func (f *fakeService) AddPhoto(_ context.Context, id, incidentID int64, key string) (batch.Photo, error) {
	f.batchID, f.deleted[0], f.photoKey = id, incidentID, key

	return batch.Photo{ID: 51, Key: key, ContentType: "image/jpeg"}, f.err
}

func (f *fakeService) DeletePhoto(_ context.Context, id, incidentID, photoID int64) error {
	f.batchID, f.deleted[0], f.deleted[1] = id, incidentID, photoID

	return f.err
}

func (f *fakeService) PhotoURLs(_ context.Context, id int64) (map[int64]usecase.PresignedRequest, error) {
	f.batchID = id

	return f.urls, f.err
}

func TestHandler_AddEvent(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"kind": "pitch", "start_day": 0, "end_day": 0, "started_at": "2026-12-14T15:00:00Z",
		"temperature_c": 0, "quantity_g": 23, "generation": 1, "hydrated": true}`

	rec := serve(t, svc, http.MethodPost, "/batches/4/events", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	e := svc.event
	if svc.batchID != 4 || e.Kind != batch.PitchEvent || e.Quantity.InGrams() != 23 || e.Generation != 1 || !e.Hydrated {
		t.Errorf("batch %d event %+v", svc.batchID, e)
	}

	if e.Temperature == nil || e.Temperature.InCelsius() != 0 {
		t.Errorf("temperature = %v, want 0 °C kept as a value", e.Temperature)
	}

	var got struct {
		ID        int64   `json:"id"`
		Kind      string  `json:"kind"`
		QuantityG float64 `json:"quantity_g"`
	}

	decode(t, rec, &got)

	if got.ID != 21 || got.Kind != "pitch" || got.QuantityG != 23 {
		t.Errorf("body = %+v", got)
	}
}

func TestHandler_UpdateEvent(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/events/9", `{"kind": "dry_hop", "start_day": 5, "end_day": 7, "hop": 1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if svc.event.ID != 9 || svc.event.Hop == nil || *svc.event.Hop != 1 {
		t.Errorf("event = %+v", svc.event)
	}
}

func TestHandler_SaveMaturation(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"vessel": "barrel", "barrel": "bourbon", "started_on": "2026-12-30", "days": 30, "temperature_c": 12}`

	rec := serve(t, svc, http.MethodPut, "/batches/4/maturation", body)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	m := svc.maturation
	if m.Vessel != batch.BarrelVessel || !m.StartedOn.Equal(time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)) ||
		m.Days != 30 || m.Temperature == nil || m.Temperature.InCelsius() != 12 || !m.EndedOn.IsZero() {
		t.Errorf("maturation = %+v", m)
	}
}

func TestHandler_DeleteMaturation(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	if rec := serve(t, svc, http.MethodDelete, "/batches/4/maturation", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}

	if !svc.deletedMat || svc.batchID != 4 {
		t.Errorf("deleted = %v batch %d", svc.deletedMat, svc.batchID)
	}
}

func TestHandler_MaturationAddition(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"name": "Oak", "amount": 20, "unit": "g", "added_at": "2026-12-30T10:00:00Z"}`

	rec := serve(t, svc, http.MethodPost, "/batches/4/maturation/additions", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	if a := svc.addition; a.Name != "Oak" || a.Unit != recipe.GramMisc || a.Amount != 20 || a.Misc != nil {
		t.Errorf("addition = %+v", a)
	}

	rec = serve(t, svc, http.MethodPut, "/batches/4/maturation/additions/7", body)
	if rec.Code != http.StatusOK || svc.addition.ID != 7 {
		t.Errorf("update status = %d addition %+v", rec.Code, svc.addition)
	}

	rec = serve(t, svc, http.MethodDelete, "/batches/4/maturation/additions/7", "")
	if rec.Code != http.StatusNoContent || svc.deleted[0] != 7 {
		t.Errorf("delete status = %d deleted %v", rec.Code, svc.deleted)
	}
}

func TestHandler_Incident(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"stage": "fermentation", "occurred_at": "2026-12-16T08:00:00Z", "title": "Blow-off", "severity": "medium"}`

	rec := serve(t, svc, http.MethodPost, "/batches/4/incidents", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	if i := svc.incident; i.Stage != batch.FermentationStage || i.Severity != batch.MediumSeverity || i.Title != "Blow-off" {
		t.Errorf("incident = %+v", i)
	}

	var got struct {
		ID     int64 `json:"id"`
		Photos []any `json:"photos"`
	}

	decode(t, rec, &got)

	if got.ID != 41 || got.Photos == nil {
		t.Errorf("body = %+v, want ID 41 and photos []", got)
	}

	if rec = serve(t, svc, http.MethodPut, "/batches/4/incidents/41", body); rec.Code != http.StatusOK || svc.incident.ID != 41 {
		t.Errorf("update status = %d incident %+v", rec.Code, svc.incident)
	}

	if rec = serve(t, svc, http.MethodDelete, "/batches/4/incidents/41", ""); rec.Code != http.StatusNoContent || svc.deleted[0] != 41 {
		t.Errorf("delete status = %d deleted %v", rec.Code, svc.deleted)
	}
}

func TestHandler_RequestPhotoUpload(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, "/batches/4/incidents/41/photos/upload", `{"content_type": "image/jpeg"}`)
	if rec.Code != http.StatusOK || svc.contentTyp != "image/jpeg" || svc.deleted[0] != 41 {
		t.Fatalf("status = %d type %q incident %d: %s", rec.Code, svc.contentTyp, svc.deleted[0], rec.Body)
	}

	var upload struct {
		Key     string            `json:"key"`
		Method  string            `json:"method"`
		Headers map[string]string `json:"headers"`
	}

	decode(t, rec, &upload)

	if upload.Key == "" || upload.Method != http.MethodPut || upload.Headers["Content-Type"] != "image/jpeg" {
		t.Errorf("upload = %+v", upload)
	}
}

func TestHandler_AddAndDeletePhoto(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPost, "/batches/4/incidents/41/photos", `{"key": "batches/4/incidents/41/abc.jpg"}`)
	if rec.Code != http.StatusCreated || svc.photoKey != "batches/4/incidents/41/abc.jpg" {
		t.Errorf("add status = %d key %q: %s", rec.Code, svc.photoKey, rec.Body)
	}

	rec = serve(t, svc, http.MethodDelete, "/batches/4/incidents/41/photos/51", "")
	if rec.Code != http.StatusNoContent || svc.deleted[0] != 41 || svc.deleted[1] != 51 {
		t.Errorf("delete status = %d deleted %v", rec.Code, svc.deleted)
	}
}

func TestHandler_Photos(t *testing.T) {
	t.Parallel()

	svc := &fakeService{urls: map[int64]usecase.PresignedRequest{
		9: {Method: http.MethodGet, URL: "http://storage/9"},
		2: {Method: http.MethodGet, URL: "http://storage/2"},
	}}

	rec := serve(t, svc, http.MethodGet, "/batches/4/photos", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var urls []struct {
		PhotoID int64  `json:"photo_id"`
		URL     string `json:"url"`
	}

	decode(t, rec, &urls)

	if len(urls) != 2 || urls[0].PhotoID != 2 || urls[1].PhotoID != 9 || urls[1].URL != "http://storage/9" {
		t.Errorf("urls = %+v, want the two photos by ID", urls)
	}
}

func TestHandler_Fermentation_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		target string
		body   string
		err    error
		want   int
	}{
		{"malformed event", http.MethodPost, "/batches/4/events", `{`, nil, http.StatusBadRequest},
		{"bad event time", http.MethodPost, "/batches/4/events", `{"started_at": "x"}`, nil, http.StatusBadRequest},
		{"invalid event", http.MethodPost, "/batches/4/events", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"event bad batch", http.MethodPost, "/batches/x/events", `{}`, nil, http.StatusBadRequest},
		{"update bad event id", http.MethodPut, "/batches/4/events/0", `{}`, nil, http.StatusBadRequest},
		{"update event not found", http.MethodPut, "/batches/4/events/1", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete event not found", http.MethodDelete, "/batches/4/events/1", "", usecase.ErrNotFound, http.StatusNotFound},
		{"bad maturation date", http.MethodPut, "/batches/4/maturation", `{"started_on": "30/12"}`, nil, http.StatusBadRequest},
		{"maturation not found", http.MethodPut, "/batches/4/maturation", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete maturation not found", http.MethodDelete, "/batches/4/maturation", "", usecase.ErrNotFound, http.StatusNotFound},
		{"bad addition time", http.MethodPost, "/batches/4/maturation/additions", `{"added_at": "x"}`, nil, http.StatusBadRequest},
		{"invalid addition", http.MethodPost, "/batches/4/maturation/additions", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"update addition not found", http.MethodPut, "/batches/4/maturation/additions/1", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete bad addition id", http.MethodDelete, "/batches/4/maturation/additions/x", "", nil, http.StatusBadRequest},
		{"bad incident time", http.MethodPost, "/batches/4/incidents", `{"occurred_at": "x"}`, nil, http.StatusBadRequest},
		{"invalid incident", http.MethodPost, "/batches/4/incidents", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"update incident not found", http.MethodPut, "/batches/4/incidents/1", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete bad incident id", http.MethodDelete, "/batches/4/incidents/x", "", nil, http.StatusBadRequest},
		{"upload malformed", http.MethodPost, "/batches/4/incidents/1/photos/upload", `{`, nil, http.StatusBadRequest},
		{"upload bad type", http.MethodPost, "/batches/4/incidents/1/photos/upload", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"upload incident not found", http.MethodPost, "/batches/4/incidents/1/photos/upload", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"add photo malformed", http.MethodPost, "/batches/4/incidents/1/photos", `{`, nil, http.StatusBadRequest},
		{"add photo missing object", http.MethodPost, "/batches/4/incidents/1/photos", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete bad photo id", http.MethodDelete, "/batches/4/incidents/1/photos/x", "", nil, http.StatusBadRequest},
		{"delete photo not found", http.MethodDelete, "/batches/4/incidents/1/photos/2", "", usecase.ErrNotFound, http.StatusNotFound},
		{"photos bad batch", http.MethodGet, "/batches/x/photos", "", nil, http.StatusBadRequest},
		{"photos not found", http.MethodGet, "/batches/4/photos", "", usecase.ErrNotFound, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if rec := serve(t, &fakeService{err: tt.err}, tt.method, tt.target, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()

	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatal(err)
	}
}
