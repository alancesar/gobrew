package batch

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

const (
	idParam = "batchID"
)

type (
	// Service is the use case contract behind the batch endpoints.
	Service interface {
		Create(ctx context.Context, b batch.Batch) (batch.Batch, error)
		Get(ctx context.Context, id int64) (batch.Batch, error)
		List(ctx context.Context) ([]batch.Batch, error)
		Update(ctx context.Context, b batch.Batch) (batch.Batch, error)
		Delete(ctx context.Context, id int64) error
	}

	// RecipeReader reads the recipe a batch brews, for its checklist.
	RecipeReader interface {
		Get(ctx context.Context, id int64) (recipe.Recipe, error)
	}

	// Option customizes a [Handler].
	Option func(*Handler)

	// Handler serves the batch endpoints.
	Handler struct {
		responder *handler.Responder
		batches   Service
		recipes   RecipeReader
		now       func() time.Time
		subroutes []func(chi.Router)
	}
)

// NewHandler returns a Handler backed by batches, that reads from recipes the
// recipe each batch brews.
func NewHandler(responder *handler.Responder, batches Service, recipes RecipeReader, opts ...Option) *Handler {
	h := &Handler{
		responder: responder,
		batches:   batches,
		recipes:   recipes,
		now:       time.Now,
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

// Routes returns the batch routes, to be mounted at /batches.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Route("/{"+idParam+"}", func(r chi.Router) {
		r.Get("/", h.Get)
		r.Put("/", h.Update)
		r.Delete("/", h.Delete)

		for _, register := range h.subroutes {
			register(r)
		}
	})

	return r
}

// List serves every batch, ordered by ID, with its derived status and day Dn.
// The pre-brew checklist is left out: it needs the recipe of each batch.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	batches, err := h.batches.List(r.Context())
	today := h.now()

	handler.RespondList(h.responder, w, r, presenter.Slice(batches, func(b batch.Batch) presenter.Batch {
		return presenter.NewBatch(b, today, nil)
	}), err)
}

// Create stores the batch in the body, numbered after the others of its
// recipe, and serves it.
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := handler.Decode[request](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	b, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	created, err := h.batches.Create(r.Context(), b)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.respondBatch(w, r, http.StatusCreated, created)
}

// Get serves one batch with its pre-brew checklist.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	b, err := h.batches.Get(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.respondBatch(w, r, http.StatusOK, b)
}

// Update replaces the dates, notes, checklist marks, cost and wort correction
// factor of the batch with the ID in the URL by those in the body. The recipe
// and number do not change, so the body needs no recipe_id.
func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	req, err := handler.Decode[request](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	b, err := req.toDomain()
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	stored, err := h.batches.Get(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	b.ID, b.RecipeID = id, stored.RecipeID

	updated, err := h.batches.Update(r.Context(), b)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.respondBatch(w, r, http.StatusOK, updated)
}

// Delete removes the batch with the ID in the URL, with its logbook and the
// photos of its incidents.
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.batches.Delete(r.Context(), id))
}

// respondBatch serves b with the pre-brew checklist of the recipe it brews.
func (h Handler) respondBatch(w http.ResponseWriter, r *http.Request, status int, b batch.Batch) {
	rec, err := h.recipes.Get(r.Context(), b.RecipeID)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.RespondStatus(w, r, status, presenter.NewBatch(b, h.now(), &rec), nil)
}

// WithSubroutes adds the routes register puts on the router of a single batch,
// served at /batches/{batchID}, such as its logbook.
func WithSubroutes(register func(chi.Router)) Option {
	return func(h *Handler) {
		h.subroutes = append(h.subroutes, register)
	}
}

// WithClock sets the clock that gives the day the status and day Dn of the
// batches are derived on. It defaults to [time.Now].
func WithClock(now func() time.Time) Option {
	return func(h *Handler) {
		h.now = now
	}
}
