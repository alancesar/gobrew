package logbook

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

const (
	batchParam       = "batchID"
	stageParam       = "stage"
	hopParam         = "hopIndex"
	miscParam        = "miscIndex"
	measurementParam = "measurementID"
	eventParam       = "eventID"
	additionParam    = "additionID"
	incidentParam    = "incidentID"
	photoParam       = "photoID"
)

type (
	// Service is the use case contract behind the logbook endpoints.
	Service interface {
		Get(ctx context.Context, batchID int64) (batch.Log, error)
		Report(ctx context.Context, batchID int64, now time.Time) (batch.Report, error)
		SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error
		DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error
		SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error
		DeleteHopAddition(ctx context.Context, batchID int64, hop int) error
		SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error
		DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error
		AddMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (batch.Measurement, error)
		UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error
		DeleteMeasurement(ctx context.Context, batchID, id int64) error
		AddEvent(ctx context.Context, batchID int64, e batch.Event) (batch.Event, error)
		UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error
		DeleteEvent(ctx context.Context, batchID, id int64) error
		SaveMaturation(ctx context.Context, batchID int64, m batch.Maturation) error
		DeleteMaturation(ctx context.Context, batchID int64) error
		AddMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) (batch.MaturationAddition, error)
		UpdateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error
		DeleteMaturationAddition(ctx context.Context, batchID, id int64) error
		AddIncident(ctx context.Context, batchID int64, i batch.Incident) (batch.Incident, error)
		UpdateIncident(ctx context.Context, batchID int64, i batch.Incident) error
		DeleteIncident(ctx context.Context, batchID, id int64) error
		RequestPhotoUpload(ctx context.Context, batchID, incidentID int64, contentType string) (usecase.PhotoUpload, error)
		AddPhoto(ctx context.Context, batchID, incidentID int64, key string) (batch.Photo, error)
		DeletePhoto(ctx context.Context, batchID, incidentID, id int64) error
		PhotoURLs(ctx context.Context, batchID int64) (map[int64]usecase.PresignedRequest, error)
		SaveCarbonation(ctx context.Context, batchID int64, v batch.Carbonation) error
		DeleteCarbonation(ctx context.Context, batchID int64) error
		SavePackaging(ctx context.Context, batchID int64, v batch.Packaging) error
		DeletePackaging(ctx context.Context, batchID int64) error
		SaveConditioning(ctx context.Context, batchID int64, v batch.Conditioning) error
		DeleteConditioning(ctx context.Context, batchID int64) error
		SaveTasting(ctx context.Context, batchID int64, v batch.Tasting) error
		DeleteTasting(ctx context.Context, batchID int64) error
	}

	// Option customizes a [Handler].
	Option func(*Handler)

	// Handler serves the logbook endpoints.
	Handler struct {
		responder *handler.Responder
		logbook   Service
		now       func() time.Time
	}
)

// NewHandler returns a Handler backed by logbook.
func NewHandler(responder *handler.Responder, logbook Service, opts ...Option) *Handler {
	h := &Handler{
		responder: responder,
		logbook:   logbook,
		now:       time.Now,
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

// Register adds the logbook routes to r, which serves a single batch: it is
// mounted at /batches/{batchID}.
func (h Handler) Register(r chi.Router) {
	r.Get("/log", h.Log)
	r.Get("/report", h.Report)
	r.Put("/steps/{"+stageParam+"}", h.SaveStep)
	r.Delete("/steps/{"+stageParam+"}", h.DeleteStep)
	r.Put("/hop-additions/{"+hopParam+"}", h.SaveHopAddition)
	r.Delete("/hop-additions/{"+hopParam+"}", h.DeleteHopAddition)
	r.Put("/misc-additions/{"+miscParam+"}", h.SaveMiscAddition)
	r.Delete("/misc-additions/{"+miscParam+"}", h.DeleteMiscAddition)
	r.Post("/measurements", h.AddMeasurement)
	r.Put("/measurements/{"+measurementParam+"}", h.UpdateMeasurement)
	r.Delete("/measurements/{"+measurementParam+"}", h.DeleteMeasurement)
	r.Post("/events", h.AddEvent)
	r.Put("/events/{"+eventParam+"}", h.UpdateEvent)
	r.Delete("/events/{"+eventParam+"}", h.DeleteEvent)
	r.Put("/maturation", h.SaveMaturation)
	r.Delete("/maturation", h.DeleteMaturation)
	r.Post("/maturation/additions", h.AddMaturationAddition)
	r.Put("/maturation/additions/{"+additionParam+"}", h.UpdateMaturationAddition)
	r.Delete("/maturation/additions/{"+additionParam+"}", h.DeleteMaturationAddition)
	r.Post("/incidents", h.AddIncident)
	r.Put("/incidents/{"+incidentParam+"}", h.UpdateIncident)
	r.Delete("/incidents/{"+incidentParam+"}", h.DeleteIncident)
	r.Post("/incidents/{"+incidentParam+"}/photos/upload", h.RequestPhotoUpload)
	r.Post("/incidents/{"+incidentParam+"}/photos", h.AddPhoto)
	r.Delete("/incidents/{"+incidentParam+"}/photos/{"+photoParam+"}", h.DeletePhoto)
	r.Get("/photos", h.Photos)
	r.Put("/carbonation", h.SaveCarbonation)
	r.Delete("/carbonation", h.DeleteCarbonation)
	r.Put("/packaging", h.SavePackaging)
	r.Delete("/packaging", h.DeletePackaging)
	r.Put("/conditioning", h.SaveConditioning)
	r.Delete("/conditioning", h.DeleteConditioning)
	r.Put("/tasting", h.SaveTasting)
	r.Delete("/tasting", h.DeleteTasting)
}

// Log serves everything recorded for the batch.
func (h Handler) Log(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	log, err := h.logbook.Get(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewLog(log), nil)
}

// Report serves the batch compared with the recipe it brews, today.
func (h Handler) Report(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	report, err := h.logbook.Report(r.Context(), id, h.now())
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewReport(report), nil)
}

// SaveStep records the brew-day step of the stage in the URL, replacing the
// one already recorded.
func (h Handler) SaveStep(w http.ResponseWriter, r *http.Request) {
	id, stage, err := batchStage(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[stepRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	step, err := req.toDomain(stage)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveStep(r.Context(), id, step))
}

// DeleteStep removes the brew-day step of the stage in the URL.
func (h Handler) DeleteStep(w http.ResponseWriter, r *http.Request) {
	id, stage, err := batchStage(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteStep(r.Context(), id, stage))
}

// SaveHopAddition records when the boil hop at the index in the URL was added.
func (h Handler) SaveHopAddition(w http.ResponseWriter, r *http.Request) {
	id, index, at, err := addition(r, hopParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveHopAddition(r.Context(), id, batch.HopAddition{Hop: index, AddedAt: at}))
}

// DeleteHopAddition removes the addition of the boil hop at the index in the
// URL.
func (h Handler) DeleteHopAddition(w http.ResponseWriter, r *http.Request) {
	id, index, err := batchIndex(r, hopParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteHopAddition(r.Context(), id, index))
}

// SaveMiscAddition records when the boil misc ingredient at the index in the
// URL was added.
func (h Handler) SaveMiscAddition(w http.ResponseWriter, r *http.Request) {
	id, index, at, err := addition(r, miscParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.SaveMiscAddition(r.Context(), id, batch.MiscAddition{Misc: index, AddedAt: at}))
}

// DeleteMiscAddition removes the addition of the boil misc ingredient at the
// index in the URL.
func (h Handler) DeleteMiscAddition(w http.ResponseWriter, r *http.Request) {
	id, index, err := batchIndex(r, miscParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteMiscAddition(r.Context(), id, index))
}

// AddMeasurement stores the measurement in the body and serves it with its
// ID.
func (h Handler) AddMeasurement(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := decodeMeasurement(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	created, err := h.logbook.AddMeasurement(r.Context(), id, m)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewMeasurement(created), nil)
}

// UpdateMeasurement replaces the measurement with the ID in the URL by the
// one in the body and serves it.
func (h Handler) UpdateMeasurement(w http.ResponseWriter, r *http.Request) {
	id, measurementID, err := batchMeasurement(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m, err := decodeMeasurement(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	m.ID = measurementID

	if err := h.logbook.UpdateMeasurement(r.Context(), id, m); err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewMeasurement(m), nil)
}

// DeleteMeasurement removes the measurement with the ID in the URL.
func (h Handler) DeleteMeasurement(w http.ResponseWriter, r *http.Request) {
	id, measurementID, err := batchMeasurement(r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.logbook.DeleteMeasurement(r.Context(), id, measurementID))
}

// WithClock sets the clock that gives the moment the report is built at. It
// defaults to [time.Now].
func WithClock(now func() time.Time) Option {
	return func(h *Handler) {
		h.now = now
	}
}

func decodeMeasurement(r *http.Request) (batch.Measurement, error) {
	req, err := handler.Decode[measurementRequest](r)
	if err != nil {
		return batch.Measurement{}, err
	}

	return req.toDomain()
}

// batchStage reads the batch ID and the brew-day stage of the URL.
func batchStage(r *http.Request) (int64, batch.Stage, error) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		return 0, "", err
	}

	stage := batch.Stage(chi.URLParam(r, stageParam))
	if !slices.Contains(batch.BrewDay, stage) {
		return 0, "", fmt.Errorf("%w: %s is not a brew-day step", handler.ErrInvalidParam, stageParam)
	}

	return id, stage, nil
}

// batchIndex reads the batch ID and the ingredient index named param.
func batchIndex(r *http.Request, param string) (int64, int, error) {
	id, err := handler.URLInt64(r, batchParam)
	if err != nil {
		return 0, 0, err
	}

	index, err := handler.URLInt(r, param)
	if err != nil {
		return 0, 0, err
	}

	return id, index, nil
}

// addition reads the batch ID, the ingredient index named param and the time
// of the body.
func addition(r *http.Request, param string) (id int64, index int, at time.Time, err error) {
	id, index, err = batchIndex(r, param)
	if err != nil {
		return 0, 0, time.Time{}, err
	}

	req, err := handler.Decode[additionRequest](r)
	if err != nil {
		return 0, 0, time.Time{}, err
	}

	at, err = req.toTime()

	return id, index, at, err
}

func batchMeasurement(r *http.Request) (batchID, id int64, err error) {
	batchID, err = handler.URLInt64(r, batchParam)
	if err != nil {
		return 0, 0, err
	}

	id, err = handler.URLInt64(r, measurementParam)

	return batchID, id, err
}

// batchResource reads the batch ID and the ID of the resource named param.
func batchResource(r *http.Request, param string) (batchID, id int64, err error) {
	batchID, err = handler.URLInt64(r, batchParam)
	if err != nil {
		return 0, 0, err
	}

	id, err = handler.URLInt64(r, param)

	return batchID, id, err
}
