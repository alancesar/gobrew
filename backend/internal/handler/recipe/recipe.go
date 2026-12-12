package recipe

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
	idParam = "recipeID"
)

type (
	// Service is the use case contract behind the recipe endpoints.
	Service interface {
		Create(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error)
		Get(ctx context.Context, id int64) (recipe.Recipe, error)
		List(ctx context.Context, filter recipe.Filter) ([]recipe.Recipe, error)
		ListVersions(ctx context.Context, id int64) ([]recipe.Recipe, error)
		Update(ctx context.Context, r recipe.Recipe) (recipe.Recipe, error)
		Delete(ctx context.Context, id int64) error
	}

	// BatchLister lists the batches of a recipe.
	BatchLister interface {
		ListByRecipe(ctx context.Context, recipeID int64) ([]batch.Batch, error)
	}

	// Option customizes a [Handler].
	Option func(*Handler)

	// Handler serves the recipe endpoints.
	Handler struct {
		responder *handler.Responder
		recipes   Service
		batches   BatchLister
		now       func() time.Time
	}
)

// NewHandler returns a Handler backed by recipes, that lists the batches of a
// recipe with batches.
func NewHandler(responder *handler.Responder, recipes Service, batches BatchLister, opts ...Option) *Handler {
	h := &Handler{
		responder: responder,
		recipes:   recipes,
		batches:   batches,
		now:       time.Now,
	}

	for _, opt := range opts {
		opt(h)
	}

	return h
}

// Routes returns the recipe routes, to be mounted at /recipes.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{"+idParam+"}", h.Get)
	r.Put("/{"+idParam+"}", h.Update)
	r.Delete("/{"+idParam+"}", h.Delete)
	r.Get("/{"+idParam+"}/versions", h.ListVersions)
	r.Get("/{"+idParam+"}/batches", h.ListBatches)

	return r
}

// List serves the latest version of every recipe that matches the optional
// search and style (the slug of a catalog style) query parameters.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	recipes, err := h.recipes.List(r.Context(), recipe.Filter{
		Search: q.Get("search"),
		Style:  q.Get("style"),
	})

	handler.RespondList(h.responder, w, r, presenter.Slice(recipes, presenter.NewRecipe), err)
}

// Create stores the recipe in the body as its version 1 and serves it.
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := handler.Decode[request](r)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	rec, err := h.recipes.Create(r.Context(), req.toDomain())

	h.responder.RespondStatus(w, r, http.StatusCreated, presenter.NewRecipe(rec), err)
}

// Get serves one recipe.
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	rec, err := h.recipes.Get(r.Context(), id)

	h.responder.Respond(w, r, presenter.NewRecipe(rec), err)
}

// Update replaces the recipe with the ID in the URL by the one in the body and
// serves it. A recipe with batches is not changed: the body is stored as its
// next version and served with the ID and version it got.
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

	rec := req.toDomain()
	rec.ID = id

	rec, err = h.recipes.Update(r.Context(), rec)

	h.responder.Respond(w, r, presenter.NewRecipe(rec), err)
}

// Delete removes the recipe with the ID in the URL, unless batches or later
// versions use it.
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.NoContent(w, r, h.recipes.Delete(r.Context(), id))
}

// ListVersions serves every version of the recipe, ordered by version.
func (h Handler) ListVersions(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	versions, err := h.recipes.ListVersions(r.Context(), id)

	handler.RespondList(h.responder, w, r, presenter.Slice(versions, presenter.NewRecipe), err)
}

// ListBatches serves the batches of the recipe with the ID in the URL, ordered
// by number, each with its pre-brew checklist. Batches of other versions of the
// recipe are not included.
func (h Handler) ListBatches(w http.ResponseWriter, r *http.Request) {
	id, err := handler.URLInt64(r, idParam)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	rec, err := h.recipes.Get(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	batches, err := h.batches.ListByRecipe(r.Context(), id)
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	today := h.now()

	handler.RespondList(h.responder, w, r, presenter.Slice(batches, func(b batch.Batch) presenter.Batch {
		return presenter.NewBatch(b, today, &rec)
	}), nil)
}

// WithClock sets the clock that gives the day the status and day Dn of the
// batches are derived on. It defaults to [time.Now].
func WithClock(now func() time.Time) Option {
	return func(h *Handler) {
		h.now = now
	}
}
