package equipment

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
)

const (
	idParam = "equipmentID"
)

type (
	// Service is the use case contract behind the equipment endpoints.
	Service interface {
		Create(ctx context.Context, profile equipment.Profile) (equipment.Profile, error)
		Get(ctx context.Context, id int64) (equipment.Profile, error)
		List(ctx context.Context) ([]equipment.Profile, error)
		Update(ctx context.Context, profile equipment.Profile) (equipment.Profile, error)
		Delete(ctx context.Context, id int64) error
	}

	// ProfileRequest is the JSON body of an equipment profile: volumes in
	// liters, efficiency as a decimal fraction and elevation in meters. The
	// recipe endpoints take it as the copy of the profile a recipe keeps, with
	// ID the profile it was copied from.
	ProfileRequest struct {
		ID               int64   `json:"id"`
		Name             string  `json:"name"`
		BatchSizeL       float64 `json:"batch_size_l"`
		PreBoilVolumeL   float64 `json:"pre_boil_volume_l"`
		PostBoilVolumeL  float64 `json:"post_boil_volume_l"`
		Efficiency       float64 `json:"efficiency"`
		BoilTimeMin      int     `json:"boil_time_min"`
		BitternessMethod string  `json:"bitterness_method"`
		ElevationM       float64 `json:"elevation_m"`
	}

	// Handler serves the equipment profile endpoints.
	Handler struct {
		responder *handler.Responder
		service   Service
	}
)

// NewHandler returns a Handler backed by service.
func NewHandler(responder *handler.Responder, service Service) *Handler {
	return &Handler{
		responder: responder,
		service:   service,
	}
}

// ToDomain returns the equipment profile the request describes.
func (p ProfileRequest) ToDomain() equipment.Profile {
	return equipment.Profile{
		ID:                p.ID,
		Name:              p.Name,
		BatchSize:         volume.NewInLiter(p.BatchSizeL),
		PreBoilVolume:     volume.NewInLiter(p.PreBoilVolumeL),
		PostBoilVolume:    volume.NewInLiter(p.PostBoilVolumeL),
		Efficiency:        p.Efficiency,
		BoilTime:          p.BoilTimeMin,
		BitternessMethod:  hop.Method(p.BitternessMethod),
		ElevationInMeters: p.ElevationM,
	}
}

// Routes returns the equipment routes, to be mounted at /equipment.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{"+idParam+"}", h.Get)
	r.Put("/{"+idParam+"}", h.Update)
	r.Delete("/{"+idParam+"}", h.Delete)

	return r
}

// List serves every equipment profile, ordered by ID.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.service.List(r.Context())

	handler.RespondList(h.responder, w, r, presenter.Slice(profiles, presenter.NewEquipmentProfile), err)
}

// Create stores the profile in the body and serves it with its new ID.
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := handler.Decode[ProfileRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	profile, err := h.service.Create(r.Context(), req.ToDomain())

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewEquipmentProfile(profile), err)
}

// Get serves one equipment profile.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	profile, err := h.service.Get(r.Context(), id)

	h.responder.Respond(w, r, presenter.NewEquipmentProfile(profile), err)
}

// Update replaces the profile with the ID in the URL by the one in the body.
// Recipes copied from it keep their own values.
func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[ProfileRequest](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	profile := req.ToDomain()
	profile.ID = id

	profile, err = h.service.Update(r.Context(), profile)

	h.responder.Respond(w, r, presenter.NewEquipmentProfile(profile), err)
}

// Delete removes the profile with the ID in the URL.
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.service.Delete(r.Context(), id))
}
