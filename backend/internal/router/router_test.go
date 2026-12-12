package router_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gobrew/internal/router"
)

func TestNew(t *testing.T) {
	t.Parallel()

	resource := func(body string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		})
	}

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Catalog:     resource("catalog"),
		Equipment:   resource("equipment"),
		Recipes:     resource("recipes"),
		Batches:     resource("batches"),
		Calculators: resource("calculators"),
	})

	tests := []struct {
		target   string
		wantBody string
	}{
		{"/api/catalog/styles", "catalog"},
		{"/api/catalog/glassware", "catalog"},
		{"/api/equipment", "equipment"},
		{"/api/equipment/3", "equipment"},
		{"/api/recipes", "recipes"},
		{"/api/recipes/3/batches", "recipes"},
		{"/api/batches", "batches"},
		{"/api/batches/3", "batches"},
		{"/api/calculators/ibu", "calculators"},
		{"/healthz", ""},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != http.StatusOK || rec.Body.String() != tt.wantBody {
				t.Errorf("status = %d, body = %q, want 200 %q", rec.Code, rec.Body.String(), tt.wantBody)
			}
		})
	}

	for _, target := range []string{"/nope", "/catalog/styles"} {
		t.Run("404 "+target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", rec.Code)
			}
		})
	}
}

func TestNew_UnmountedRoutes(t *testing.T) {
	t.Parallel()

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{})

	for _, target := range []string{"/api/catalog/styles", "/api/equipment", "/api/recipes", "/api/batches"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404 without its handler", target, rec.Code)
		}
	}
}

func TestNew_RecoversPanics(t *testing.T) {
	t.Parallel()

	h := router.New(slog.New(slog.NewTextHandler(io.Discard, nil)), router.Routes{
		Catalog: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom")
		}),
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/catalog/styles", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
