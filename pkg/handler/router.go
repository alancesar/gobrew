package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter returns the HTTP handler exposing every gobrew API route.
func NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		// A failed write means the client went away; there is nothing to do.
		_, _ = w.Write([]byte("welcome to gobrew 🚀"))
	})

	recipe := NewRecipe()
	r.Route("/recipe/calculate", func(r chi.Router) {
		r.Post("/bitterness", recipe.Bitterness)
	})

	return r
}
