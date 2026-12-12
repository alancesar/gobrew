package logbook_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/handler/logbook"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/usecase"
)

type (
	fakeService struct {
		err error

		log         batch.Log
		report      batch.Report
		reportAt    time.Time
		step        batch.StepLog
		deletedStep batch.Stage
		hop         batch.HopAddition
		misc        batch.MiscAddition
		deletedHop  int
		deletedMisc int
		measurement batch.Measurement
		deletedID   int64
		batchID     int64

		event      batch.Event
		maturation batch.Maturation
		addition   batch.MaturationAddition
		incident   batch.Incident
		contentTyp string
		photoKey   string
		deleted    [3]int64
		deletedMat bool
		urls       map[int64]usecase.PresignedRequest

		carbonation  batch.Carbonation
		packaging    batch.Packaging
		conditioning batch.Conditioning
		tasting      batch.Tasting
		deletedStage string
	}
)

func (f *fakeService) Get(_ context.Context, id int64) (batch.Log, error) {
	f.batchID = id

	return f.log, f.err
}

func (f *fakeService) Report(_ context.Context, id int64, now time.Time) (batch.Report, error) {
	f.batchID, f.reportAt = id, now

	return f.report, f.err
}

func (f *fakeService) SaveStep(_ context.Context, id int64, s batch.StepLog) error {
	f.batchID, f.step = id, s

	return f.err
}

func (f *fakeService) DeleteStep(_ context.Context, id int64, stage batch.Stage) error {
	f.batchID, f.deletedStep = id, stage

	return f.err
}

func (f *fakeService) SaveHopAddition(_ context.Context, id int64, a batch.HopAddition) error {
	f.batchID, f.hop = id, a

	return f.err
}

func (f *fakeService) DeleteHopAddition(_ context.Context, id int64, hop int) error {
	f.batchID, f.deletedHop = id, hop

	return f.err
}

func (f *fakeService) SaveMiscAddition(_ context.Context, id int64, a batch.MiscAddition) error {
	f.batchID, f.misc = id, a

	return f.err
}

func (f *fakeService) DeleteMiscAddition(_ context.Context, id int64, misc int) error {
	f.batchID, f.deletedMisc = id, misc

	return f.err
}

func (f *fakeService) AddMeasurement(_ context.Context, id int64, m batch.Measurement) (batch.Measurement, error) {
	f.batchID, f.measurement = id, m
	m.ID = 12

	return m, f.err
}

func (f *fakeService) UpdateMeasurement(_ context.Context, id int64, m batch.Measurement) error {
	f.batchID, f.measurement = id, m

	return f.err
}

func (f *fakeService) DeleteMeasurement(_ context.Context, id, measurementID int64) error {
	f.batchID, f.deletedID = id, measurementID

	return f.err
}

func TestHandler_Log(t *testing.T) {
	t.Parallel()

	svc := &fakeService{log: batch.Log{}}

	rec := serve(t, svc, http.MethodGet, "/batches/4/log", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if svc.batchID != 4 {
		t.Errorf("batch = %d, want 4", svc.batchID)
	}

	var got map[string][]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{"steps", "hop_additions", "misc_additions", "measurements"} {
		if got[key] == nil {
			t.Errorf("%s = null, want []", key)
		}
	}
}

func TestHandler_Report(t *testing.T) {
	t.Parallel()

	svc := &fakeService{report: batch.Report{Brew: batch.BrewReport{StepsDone: 2, Elapsed: 90 * time.Minute}}}

	rec := serve(t, svc, http.MethodGet, "/batches/4/report", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if !svc.reportAt.Equal(clock()) {
		t.Errorf("report at %v, want the handler clock %v", svc.reportAt, clock())
	}

	var got struct {
		Brew struct {
			StepsDone      int  `json:"steps_done"`
			ElapsedSeconds int  `json:"elapsed_seconds"`
			Efficiency     *int `json:"efficiency"`
		} `json:"brew"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got.Brew.StepsDone != 2 || got.Brew.ElapsedSeconds != 5400 || got.Brew.Efficiency != nil {
		t.Errorf("brew = %+v", got.Brew)
	}
}

func TestHandler_SaveStep(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"started_at": "2026-12-14T09:00:00-03:00", "completed_at": "2026-12-14T10:30:00Z"}`

	rec := serve(t, svc, http.MethodPut, "/batches/4/steps/mash", body)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	want := batch.StepLog{
		Stage:       batch.MashStage,
		StartedAt:   time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		CompletedAt: time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC),
	}
	if svc.batchID != 4 || svc.step != want {
		t.Errorf("saved batch %d step %+v, want 4 %+v", svc.batchID, svc.step, want)
	}
}

func TestHandler_DeleteStep(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	if rec := serve(t, svc, http.MethodDelete, "/batches/4/steps/boil", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}

	if svc.deletedStep != batch.BoilStage {
		t.Errorf("deleted %q, want boil", svc.deletedStep)
	}
}

func TestHandler_Additions(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"added_at": "2026-12-14T12:00:00Z"}`
	at := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	if rec := serve(t, svc, http.MethodPut, "/batches/4/hop-additions/1", body); rec.Code != http.StatusNoContent {
		t.Fatalf("hop status = %d: %s", rec.Code, rec.Body)
	}

	if svc.hop != (batch.HopAddition{Hop: 1, AddedAt: at}) {
		t.Errorf("hop = %+v", svc.hop)
	}

	if rec := serve(t, svc, http.MethodPut, "/batches/4/misc-additions/0", body); rec.Code != http.StatusNoContent {
		t.Fatalf("misc status = %d: %s", rec.Code, rec.Body)
	}

	if svc.misc != (batch.MiscAddition{Misc: 0, AddedAt: at}) {
		t.Errorf("misc = %+v", svc.misc)
	}

	serve(t, svc, http.MethodDelete, "/batches/4/hop-additions/2", "")
	serve(t, svc, http.MethodDelete, "/batches/4/misc-additions/3", "")

	if svc.deletedHop != 2 || svc.deletedMisc != 3 {
		t.Errorf("deleted hop %d misc %d, want 2 and 3", svc.deletedHop, svc.deletedMisc)
	}
}

func TestHandler_AddMeasurement(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"stage": "boil", "taken_at": "2026-12-14T11:00:00Z", "point": "pre_boil",
		"volume_l": 27.5, "temperature_c": 0, "gravity": 12.5, "gravity_unit": "Brix"}`

	rec := serve(t, svc, http.MethodPost, "/batches/4/measurements", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	assertMeasurement(t, svc.measurement)
	assertMeasurementBody(t, rec.Body.Bytes())
}

func TestHandler_UpdateAndDeleteMeasurement(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/measurements/9",
		`{"stage": "fermentation", "taken_at": "2026-12-16T08:00:00Z", "ph": 4.4}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d: %s", rec.Code, rec.Body)
	}

	if svc.measurement.ID != 9 || svc.measurement.PH == nil || *svc.measurement.PH != 4.4 {
		t.Errorf("measurement = %+v", svc.measurement)
	}

	if rec := serve(t, svc, http.MethodDelete, "/batches/4/measurements/9", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", rec.Code)
	}

	if svc.deletedID != 9 {
		t.Errorf("deleted %d, want 9", svc.deletedID)
	}
}

func TestHandler_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		target string
		body   string
		err    error
		want   int
	}{
		{"bad batch id", http.MethodGet, "/batches/x/log", "", nil, http.StatusBadRequest},
		{"bad batch id on report", http.MethodGet, "/batches/0/report", "", nil, http.StatusBadRequest},
		{"log not found", http.MethodGet, "/batches/9/log", "", usecase.ErrNotFound, http.StatusNotFound},
		{"report not found", http.MethodGet, "/batches/9/report", "", usecase.ErrNotFound, http.StatusNotFound},
		{"report unexpected", http.MethodGet, "/batches/9/report", "", io.ErrUnexpectedEOF, http.StatusInternalServerError},
		{"not a brew-day step", http.MethodPut, "/batches/4/steps/fermentation", `{}`, nil, http.StatusBadRequest},
		{"delete not a brew-day step", http.MethodDelete, "/batches/4/steps/nope", "", nil, http.StatusBadRequest},
		{"malformed step body", http.MethodPut, "/batches/4/steps/mash", `{`, nil, http.StatusBadRequest},
		{"malformed step time", http.MethodPut, "/batches/4/steps/mash", `{"started_at": "9h"}`, nil, http.StatusBadRequest},
		{"malformed completion", http.MethodPut, "/batches/4/steps/mash", `{"completed_at": "9h"}`, nil, http.StatusBadRequest},
		{"invalid step", http.MethodPut, "/batches/4/steps/mash", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"step batch not found", http.MethodPut, "/batches/9/steps/mash", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete step not found", http.MethodDelete, "/batches/9/steps/mash", "", usecase.ErrNotFound, http.StatusNotFound},
		{"bad hop index", http.MethodPut, "/batches/4/hop-additions/-1", `{}`, nil, http.StatusBadRequest},
		{"bad hop body", http.MethodPut, "/batches/4/hop-additions/0", `[`, nil, http.StatusBadRequest},
		{"bad hop time", http.MethodPut, "/batches/4/hop-additions/0", `{"added_at": "x"}`, nil, http.StatusBadRequest},
		{"invalid hop", http.MethodPut, "/batches/4/hop-additions/0", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"delete bad hop index", http.MethodDelete, "/batches/4/hop-additions/x", "", nil, http.StatusBadRequest},
		{"bad misc index", http.MethodPut, "/batches/4/misc-additions/x", `{}`, nil, http.StatusBadRequest},
		{"delete misc not found", http.MethodDelete, "/batches/4/misc-additions/0", "", usecase.ErrNotFound, http.StatusNotFound},
		{"delete bad misc index", http.MethodDelete, "/batches/4/misc-additions/x", "", nil, http.StatusBadRequest},
		{"malformed measurement", http.MethodPost, "/batches/4/measurements", `{`, nil, http.StatusBadRequest},
		{"unknown gravity unit", http.MethodPost, "/batches/4/measurements", `{"gravity": 1.05, "gravity_unit": "plato"}`, nil, http.StatusBadRequest},
		{"malformed taken time", http.MethodPost, "/batches/4/measurements", `{"taken_at": "x"}`, nil, http.StatusBadRequest},
		{"invalid measurement", http.MethodPost, "/batches/4/measurements", `{}`, batch.ErrInvalidLog, http.StatusBadRequest},
		{"measurement bad batch id", http.MethodPost, "/batches/x/measurements", `{}`, nil, http.StatusBadRequest},
		{"update bad measurement id", http.MethodPut, "/batches/4/measurements/0", `{}`, nil, http.StatusBadRequest},
		{"update malformed", http.MethodPut, "/batches/4/measurements/1", `{`, nil, http.StatusBadRequest},
		{"update not found", http.MethodPut, "/batches/4/measurements/1", `{}`, usecase.ErrNotFound, http.StatusNotFound},
		{"delete bad measurement id", http.MethodDelete, "/batches/4/measurements/x", "", nil, http.StatusBadRequest},
		{"delete measurement not found", http.MethodDelete, "/batches/4/measurements/1", "", usecase.ErrNotFound, http.StatusNotFound},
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

func assertMeasurement(t *testing.T, m batch.Measurement) {
	t.Helper()

	if m.Stage != batch.BoilStage || m.Point != batch.PreBoilPoint {
		t.Errorf("stage %q point %q", m.Stage, m.Point)
	}

	if m.Volume == nil || m.Volume.InLiters() != 27.5 {
		t.Errorf("volume = %v", m.Volume)
	}

	if m.Temperature == nil || m.Temperature.InCelsius() != 0 {
		t.Errorf("temperature = %v, want 0 °C kept as a value", m.Temperature)
	}

	if m.Gravity == nil || m.Gravity.Unit() != density.Brix.Symbol() || m.Gravity.Amount() != 12.5 {
		t.Errorf("gravity = %v", m.Gravity)
	}

	if m.PH != nil {
		t.Errorf("pH = %v, want not measured", *m.PH)
	}
}

func assertMeasurementBody(t *testing.T, body []byte) {
	t.Helper()

	var got struct {
		ID          int64   `json:"id"`
		Gravity     float64 `json:"gravity"`
		GravityUnit string  `json:"gravity_unit"`
		VolumeL     float64 `json:"volume_l"`
	}

	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}

	if got.ID != 12 || got.Gravity != 12.5 || got.GravityUnit != "brix" || got.VolumeL != 27.5 {
		t.Errorf("body = %+v", got)
	}
}

func clock() time.Time {
	return time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
}

func serve(t *testing.T, svc logbook.Service, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	responder := handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := logbook.NewHandler(responder, svc, logbook.WithClock(clock))

	r := chi.NewRouter()
	r.Route("/batches/{batchID}", h.Register)

	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	return rec
}
