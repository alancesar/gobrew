package main

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"gobrew/pkg/handler"
	"log"
	"net/http"
	"os"
)

var (
	port = "8080"
)

func init() {
	// TODO temp
	_ = os.Setenv("PORT", "8080")

	port = os.Getenv("PORT")
	if port == "" {
		log.Fatal("$PORT must be set")
	}
}

func main() {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("welcome to gobrew 🚀"))
	})

	h := handler.NewCalculate()
	r.Route("/recipe", func(r chi.Router) {
		r.Route("/calculate", func(r chi.Router) {
			r.Post("/bitterness", h.Bitterness)
		})
	})

	s := http.Server{
		Handler: r,
		Addr:    fmt.Sprintf(":%s", port),
	}

	if err := s.ListenAndServe(); err != nil {
		log.Fatalln(err)
	}
}
