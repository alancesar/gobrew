package equipment_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gobrew/internal/handler"
	equipmenthandler "gobrew/internal/handler/equipment"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/usecase"
)

const (
	validBody = `{
	"name": "Panela única 40 L",
	"batch_size_l": 23,
	"pre_boil_volume_l": 28,
	"post_boil_volume_l": 25,
	"efficiency": 0.72,
	"boil_time_min": 60,
	"bitterness_method": "tinseth",
	"elevation_m": 760
}`
)

type (
	fakeService struct {
		created equipment.Profile
		updated equipment.Profile
		deleted int64
		list    []equipment.Profile
		err     error
	}
)

func (f *fakeService) Create(_ context.Context, p equipment.Profile) (equipment.Profile, error) {
	f.created = p
	p.ID = 5

	return p, f.err
}

func (f *fakeService) Get(_ context.Context, id int64) (equipment.Profile, error) {
	if f.err != nil {
		return equipment.Profile{}, f.err
	}

	if id != 5 {
		return equipment.Profile{}, fmt.Errorf("get %d: %w", id, usecase.ErrNotFound)
	}

	return equipment.Profile{ID: 5, Name: "Stored"}, nil
}

func (f *fakeService) List(context.Context) ([]equipment.Profile, error) {
	return f.list, f.err
}

func (f *fakeService) Update(_ context.Context, p equipment.Profile) (equipment.Profile, error) {
	f.updated = p

	return p, f.err
}

func (f *fakeService) Delete(_ context.Context, id int64) error {
	f.deleted = id

	return f.err
}

func TestHandler_Create(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	rec := serve(t, svc, http.MethodPost, "/", validBody)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	got := svc.created
	if got.Name != "Panela única 40 L" || got.BatchSize.InLiters() != 23 || got.PostBoilVolume.InLiters() != 25 ||
		got.Efficiency != 0.72 || got.BoilTime != 60 || got.BitternessMethod != "tinseth" || got.ElevationInMeters != 760 {
		t.Errorf("created = %+v, want the body's profile", got)
	}

	var body struct {
		ID         int64   `json:"id"`
		BatchSizeL float64 `json:"batch_size_l"`
		Method     string  `json:"bitterness_method"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.ID != 5 || body.BatchSizeL != 23 || body.Method != "tinseth" {
		t.Errorf("body = %+v, want the stored profile", body)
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
		{"malformed body", http.MethodPost, "/", `{`, nil, http.StatusBadRequest},
		{"invalid profile", http.MethodPost, "/", validBody, equipment.ErrInvalidProfile, http.StatusBadRequest},
		{"bad id", http.MethodGet, "/abc", "", nil, http.StatusBadRequest},
		{"zero id", http.MethodDelete, "/0", "", nil, http.StatusBadRequest},
		{"not found", http.MethodGet, "/9", "", nil, http.StatusNotFound},
		{"update not found", http.MethodPut, "/9", validBody, usecase.ErrNotFound, http.StatusNotFound},
		{"delete not found", http.MethodDelete, "/9", "", usecase.ErrNotFound, http.StatusNotFound},
		{"unexpected", http.MethodGet, "/", "", io.ErrUnexpectedEOF, http.StatusInternalServerError},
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

func TestHandler_Read(t *testing.T) {
	t.Parallel()

	t.Run("empty list is []", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, &fakeService{}, http.MethodGet, "/", "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("status = %d, body = %s, want 200 []", rec.Code, rec.Body)
		}
	})

	t.Run("list", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, &fakeService{list: []equipment.Profile{{ID: 1}, {ID: 2}}}, http.MethodGet, "/", "")

		var body []struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body) != 2 || body[1].ID != 2 {
			t.Errorf("body = %s (%v), want two profiles", rec.Body, err)
		}
	})

	t.Run("get", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, &fakeService{}, http.MethodGet, "/5", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"Stored"`) {
			t.Errorf("status = %d, body = %s, want the stored profile", rec.Code, rec.Body)
		}
	})
}

func TestHandler_UpdateDelete(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/5", strings.Replace(validBody, `"name"`, `"id": 99, "name"`, 1))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if svc.updated.ID != 5 || svc.updated.Name != "Panela única 40 L" {
		t.Errorf("updated = %+v, want ID 5 from the URL, not the body", svc.updated)
	}

	if rec := serve(t, svc, http.MethodDelete, "/5", ""); rec.Code != http.StatusNoContent || svc.deleted != 5 {
		t.Errorf("DELETE status = %d, deleted = %d, want 204 and 5", rec.Code, svc.deleted)
	}
}

func serve(t *testing.T, svc equipmenthandler.Service, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	h := equipmenthandler.NewHandler(handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))), svc).Routes()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	return rec
}
