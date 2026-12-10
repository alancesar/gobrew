package catalog

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/internal/presenter"
	"gobrew/pkg/catalog"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/yeast"
)

type (
	// StyleReader reads the BJCP style catalog.
	StyleReader interface {
		ListStyles(ctx context.Context, filter catalog.StyleFilter) ([]catalog.Style, error)
		GetStyle(ctx context.Context, slug string) (catalog.Style, error)
	}

	// HopReader reads the hop catalog.
	HopReader interface {
		ListHops(ctx context.Context, filter catalog.HopFilter) ([]catalog.Hop, error)
		GetHop(ctx context.Context, slug string) (catalog.Hop, error)
	}

	// FermentableReader reads the fermentable catalog.
	FermentableReader interface {
		ListFermentables(ctx context.Context, filter catalog.FermentableFilter) ([]catalog.Fermentable, error)
		GetFermentable(ctx context.Context, slug string) (catalog.Fermentable, error)
	}

	// YeastReader reads the yeast catalog.
	YeastReader interface {
		ListYeasts(ctx context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error)
		GetYeast(ctx context.Context, slug string) (catalog.Yeast, error)
	}

	// GlasswareReader reads the glassware catalog.
	GlasswareReader interface {
		ListGlassware(ctx context.Context) ([]catalog.Glassware, error)
		DefaultGlassware(ctx context.Context) (catalog.Glassware, error)
	}

	// Reader is the use case contract behind the catalog endpoints.
	Reader interface {
		StyleReader
		HopReader
		FermentableReader
		YeastReader
		GlasswareReader
	}

	// Handler serves the read-only catalog endpoints.
	Handler struct {
		responder *handler.Responder
		catalog   Reader
	}
)

// NewHandler returns a Handler backed by catalog.
func NewHandler(responder *handler.Responder, catalog Reader) *Handler {
	return &Handler{
		responder: responder,
		catalog:   catalog,
	}
}

// Routes returns the catalog routes, to be mounted at /catalog.
func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/styles", h.ListStyles)
	r.Get("/styles/{slug}", h.GetStyle)
	r.Get("/hops", h.ListHops)
	r.Get("/hops/{slug}", h.GetHop)
	r.Get("/fermentables", h.ListFermentables)
	r.Get("/fermentables/{slug}", h.GetFermentable)
	r.Get("/yeasts", h.ListYeasts)
	r.Get("/yeasts/{slug}", h.GetYeast)
	r.Get("/glassware", h.ListGlassware)
	r.Get("/glassware/default", h.DefaultGlassware)

	return r
}

// ListStyles serves beer styles matching optional search, category and tag
// query parameters.
func (h Handler) ListStyles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	styles, err := h.catalog.ListStyles(r.Context(), catalog.StyleFilter{
		Search:   q.Get("search"),
		Category: q.Get("category"),
		Tag:      q.Get("tag"),
	})
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	handler.RespondList(h.responder, w, r, presenter.Slice(styles, presenter.NewCatalogStyle), nil)
}

// GetStyle serves one beer style by slug.
func (h Handler) GetStyle(w http.ResponseWriter, r *http.Request) {
	s, err := h.catalog.GetStyle(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewCatalogStyle(s), nil)
}

// ListHops serves hops matching optional search, purpose, flavor,
// flavor_category and alpha_level query parameters.
func (h Handler) ListHops(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	hops, err := h.catalog.ListHops(r.Context(), catalog.HopFilter{
		Search:         q.Get("search"),
		Purpose:        q.Get("purpose"),
		Flavor:         q.Get("flavor"),
		FlavorCategory: q.Get("flavor_category"),
		AlphaLevel:     q.Get("alpha_level"),
	})
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	handler.RespondList(h.responder, w, r, presenter.Slice(hops, presenter.NewCatalogHop), nil)
}

// GetHop serves one hop variety by slug.
func (h Handler) GetHop(w http.ResponseWriter, r *http.Request) {
	hop, err := h.catalog.GetHop(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewCatalogHop(hop), nil)
}

// ListFermentables serves fermentables matching optional search, category and
// type query parameters.
func (h Handler) ListFermentables(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fermentables, err := h.catalog.ListFermentables(r.Context(), catalog.FermentableFilter{
		Search:   q.Get("search"),
		Category: fermentable.Category(q.Get("category")),
		Type:     q.Get("type"),
	})
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	handler.RespondList(h.responder, w, r, presenter.Slice(fermentables, presenter.NewCatalogFermentable), nil)
}

// GetFermentable serves one fermentable by slug.
func (h Handler) GetFermentable(w http.ResponseWriter, r *http.Request) {
	f, err := h.catalog.GetFermentable(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewCatalogFermentable(f), nil)
}

// ListYeasts serves yeasts matching optional search, laboratory, type and form
// query parameters.
func (h Handler) ListYeasts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	yeasts, err := h.catalog.ListYeasts(r.Context(), catalog.YeastFilter{
		Search:     q.Get("search"),
		Laboratory: q.Get("laboratory"),
		Type:       q.Get("type"),
		Form:       yeast.Form(q.Get("form")),
	})
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	handler.RespondList(h.responder, w, r, presenter.Slice(yeasts, presenter.NewCatalogYeast), nil)
}

// GetYeast serves one yeast strain by slug.
func (h Handler) GetYeast(w http.ResponseWriter, r *http.Request) {
	y, err := h.catalog.GetYeast(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewCatalogYeast(y), nil)
}

// ListGlassware serves every glass in the catalog.
func (h Handler) ListGlassware(w http.ResponseWriter, r *http.Request) {
	glasses, err := h.catalog.ListGlassware(r.Context())
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	handler.RespondList(h.responder, w, r, presenter.Slice(glasses, presenter.NewGlassware), nil)
}

// DefaultGlassware serves the default glass used when a style recommends none
// or a recipe has no style.
func (h Handler) DefaultGlassware(w http.ResponseWriter, r *http.Request) {
	glass, err := h.catalog.DefaultGlassware(r.Context())
	if err != nil {
		h.responder.Error(w, r, err)
		return
	}

	h.responder.Respond(w, r, presenter.NewGlassware(glass), nil)
}
