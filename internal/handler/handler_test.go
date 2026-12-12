package handler_test

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/usecase"
)

func TestResponder_Respond(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		value      any
		err        error
		wantStatus int
		wantBody   string
	}{
		{"value", map[string]int{"a": 1}, nil, http.StatusOK, `{"a":1}`},
		{"not found", nil, usecase.ErrNotFound, http.StatusNotFound, `{"error":"not found"}`},
		{"wrapped not found", nil, fmt.Errorf("get recipe 1: %w", usecase.ErrNotFound), http.StatusNotFound, `{"error":"not found"}`},
		{"in use", nil, fmt.Errorf("delete recipe 1: %w", usecase.ErrInUse), http.StatusConflict, `{"error":"delete recipe 1: in use"}`},
		{"invalid param", nil, handler.ErrInvalidParam, http.StatusBadRequest, `{"error":"invalid parameter"}`},
		{"invalid body", nil, handler.ErrInvalidBody, http.StatusBadRequest, `{"error":"invalid request body"}`},
		{"invalid profile", nil, equipment.ErrInvalidProfile, http.StatusBadRequest, `{"error":"invalid equipment profile"}`},
		{"invalid recipe", nil, recipe.ErrInvalidRecipe, http.StatusBadRequest, `{"error":"invalid recipe"}`},
		{"invalid batch", nil, batch.ErrInvalidBatch, http.StatusBadRequest, `{"error":"invalid batch"}`},
		{"invalid log", nil, batch.ErrInvalidLog, http.StatusBadRequest, `{"error":"invalid logbook record"}`},
		{"unexpected", nil, errors.New("db down"), http.StatusInternalServerError, `{"error":"internal error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			newDiscardResponder().Respond(rec, req, tt.value, tt.err)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestResponder_RespondStatus(t *testing.T) {
	t.Parallel()

	t.Run("writes custom status and body", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)

		newDiscardResponder().RespondStatus(rec, req, http.StatusCreated, map[string]int{"id": 7}, nil)

		if rec.Code != http.StatusCreated {
			t.Errorf("status = %d, want 201", rec.Code)
		}

		if got := strings.TrimSpace(rec.Body.String()); got != `{"id":7}` {
			t.Errorf("body = %s, want {\"id\":7}", got)
		}
	})

	t.Run("maps error instead of custom status", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)

		newDiscardResponder().RespondStatus(rec, req, http.StatusCreated, nil, usecase.ErrNotFound)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

func TestResponder_NoContent(t *testing.T) {
	t.Parallel()

	t.Run("writes 204 when err is nil", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/", nil)

		newDiscardResponder().NoContent(rec, req, nil)

		if rec.Code != http.StatusNoContent {
			t.Errorf("status = %d, want 204", rec.Code)
		}

		if rec.Body.Len() != 0 {
			t.Errorf("body = %q, want empty", rec.Body.String())
		}
	})

	t.Run("maps error when err is non-nil", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/", nil)

		newDiscardResponder().NoContent(rec, req, usecase.ErrInUse)

		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want 409", rec.Code)
		}
	})
}

func TestRespondList_NilIsEmptyArray(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	var items []string

	handler.RespondList(newDiscardResponder(), rec, req, items, nil)

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	type payload struct {
		Name string `json:"name"`
	}

	t.Run("valid JSON", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"name":"Pale"}`))

		got, err := handler.Decode[payload](req)
		if err != nil {
			t.Fatalf("Decode() error = %v", err)
		}

		if got.Name != "Pale" {
			t.Errorf("Name = %q, want Pale", got.Name)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{invalid`))

		_, err := handler.Decode[payload](req)
		if !errors.Is(err, handler.ErrInvalidBody) {
			t.Errorf("err = %v, want ErrInvalidBody", err)
		}
	})
}

func TestURLInt64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw     string
		want    int64
		wantErr bool
	}{
		{"42", 42, false},
		{"0", 0, true},
		{"-1", 0, true},
		{"abc", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()

			var (
				got int64
				err error
			)

			router := chi.NewRouter()
			router.Get("/{id}", func(_ http.ResponseWriter, r *http.Request) {
				got, err = handler.URLInt64(r, "id")
			})
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+tt.raw, nil))

			if tt.wantErr {
				if !errors.Is(err, handler.ErrInvalidParam) {
					t.Fatalf("err = %v, want ErrInvalidParam", err)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Errorf("got (%d, %v), want (%d, nil)", got, err, tt.want)
			}
		})
	}
}

func TestURLInt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw     string
		want    int
		wantErr bool
	}{
		{"0", 0, false},
		{"3", 3, false},
		{"-1", 0, true},
		{"abc", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()

			var (
				got int
				err error
			)

			router := chi.NewRouter()
			router.Get("/{index}", func(_ http.ResponseWriter, r *http.Request) {
				got, err = handler.URLInt(r, "index")
			})
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+tt.raw, nil))

			if tt.wantErr {
				if !errors.Is(err, handler.ErrInvalidParam) {
					t.Fatalf("err = %v, want ErrInvalidParam", err)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Errorf("got (%d, %v), want (%d, nil)", got, err, tt.want)
			}
		})
	}
}

func TestQueryInt64(t *testing.T) {
	t.Parallel()

	t.Run("absent is nil", func(t *testing.T) {
		t.Parallel()

		got, err := handler.QueryInt64(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?other=1", nil), "id")
		if err != nil || got != nil {
			t.Errorf("got (%v, %v), want (nil, nil)", got, err)
		}
	})

	t.Run("positive integer", func(t *testing.T) {
		t.Parallel()

		got, err := handler.QueryInt64(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?id=12", nil), "id")
		if err != nil || got == nil || *got != 12 {
			t.Errorf("got (%v, %v), want (&12, nil)", got, err)
		}
	})

	t.Run("zero is invalid", func(t *testing.T) {
		t.Parallel()

		_, err := handler.QueryInt64(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?id=0", nil), "id")
		if !errors.Is(err, handler.ErrInvalidParam) {
			t.Errorf("err = %v, want ErrInvalidParam", err)
		}
	})

	t.Run("garbage is invalid", func(t *testing.T) {
		t.Parallel()

		_, err := handler.QueryInt64(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?id=x", nil), "id")
		if !errors.Is(err, handler.ErrInvalidParam) {
			t.Errorf("err = %v, want ErrInvalidParam", err)
		}
	})
}

func TestParseDate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw     string
		want    time.Time
		wantErr bool
	}{
		{"", time.Time{}, false},
		{"2026-12-14", time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC), false},
		{"14/12/2026", time.Time{}, true},
		{"2026-02-30", time.Time{}, true},
		{"2026-12-14T10:00:00Z", time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()

			got, err := handler.ParseDate("brewed_on", tt.raw)
			if tt.wantErr {
				if !errors.Is(err, handler.ErrInvalidBody) || !strings.Contains(err.Error(), "brewed_on") {
					t.Fatalf("err = %v, want ErrInvalidBody naming brewed_on", err)
				}

				return
			}

			if err != nil || !got.Equal(tt.want) {
				t.Errorf("got (%v, %v), want (%v, nil)", got, err, tt.want)
			}
		})
	}
}

func newDiscardResponder() *handler.Responder {
	return handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
}
