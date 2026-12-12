package batch_test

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
	"time"

	"github.com/go-chi/chi/v5"

	"gobrew/internal/handler"
	batchhandler "gobrew/internal/handler/batch"
	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/usecase"
)

type (
	fakeService struct {
		stored  map[int64]batch.Batch
		created batch.Batch
		updated batch.Batch
		deleted int64
		err     error
	}

	fakeRecipes struct {
		err error
	}
)

func (f *fakeService) Create(_ context.Context, b batch.Batch) (batch.Batch, error) {
	f.created = b
	b.ID, b.Number = 6, 3

	return b, f.err
}

func (f *fakeService) Get(_ context.Context, id int64) (batch.Batch, error) {
	if f.err != nil {
		return batch.Batch{}, f.err
	}

	b, ok := f.stored[id]
	if !ok {
		return batch.Batch{}, fmt.Errorf("get %d: %w", id, usecase.ErrNotFound)
	}

	return b, nil
}

func (f *fakeService) List(context.Context) ([]batch.Batch, error) {
	list := make([]batch.Batch, 0, len(f.stored))
	for id := int64(1); id <= int64(len(f.stored)); id++ {
		list = append(list, f.stored[id])
	}

	return list, f.err
}

func (f *fakeService) Update(_ context.Context, b batch.Batch) (batch.Batch, error) {
	f.updated = b
	b.Number = f.stored[b.ID].Number

	return b, f.err
}

func (f *fakeService) Delete(_ context.Context, id int64) error {
	f.deleted = id

	return f.err
}

func (f fakeRecipes) Get(_ context.Context, id int64) (recipe.Recipe, error) {
	if f.err != nil {
		return recipe.Recipe{}, f.err
	}

	return recipe.Recipe{ID: id, Style: style.Style{Slug: "american-pale-ale"}}, nil
}

func TestHandler_Create(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := `{"recipe_id": 2, "planned_on": "2026-12-20", "notes": "IPA", "ingredients_bought": true,
		"estimated_cost_cents": 18000, "wort_correction": 1.04}`

	rec := serve(t, svc, fakeRecipes{}, http.MethodPost, "/", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	assertCreated(t, svc.created)
	assertCreatedBody(t, rec.Body.Bytes())
}

func TestHandler_Errors(t *testing.T) {
	t.Parallel()

	stored := map[int64]batch.Batch{1: {ID: 1, RecipeID: 2, Number: 1}}

	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		err     error
		recipes error
		want    int
	}{
		{"malformed body", http.MethodPost, "/", `{`, nil, nil, http.StatusBadRequest},
		{"malformed date", http.MethodPost, "/", `{"recipe_id": 2, "brewed_on": "14/12/2026"}`, nil, nil, http.StatusBadRequest},
		{"invalid batch", http.MethodPost, "/", `{"recipe_id": 2}`, batch.ErrInvalidBatch, nil, http.StatusBadRequest},
		{"bad id", http.MethodGet, "/abc", "", nil, nil, http.StatusBadRequest},
		{"bad id on update", http.MethodPut, "/0", `{}`, nil, nil, http.StatusBadRequest},
		{"malformed update body", http.MethodPut, "/1", `[`, nil, nil, http.StatusBadRequest},
		{"malformed update date", http.MethodPut, "/1", `{"packaged_on": "x"}`, nil, nil, http.StatusBadRequest},
		{"bad id on delete", http.MethodDelete, "/-4", "", nil, nil, http.StatusBadRequest},
		{"not found", http.MethodGet, "/9", "", nil, nil, http.StatusNotFound},
		{"update not found", http.MethodPut, "/9", `{}`, nil, nil, http.StatusNotFound},
		{"delete not found", http.MethodDelete, "/9", "", usecase.ErrNotFound, nil, http.StatusNotFound},
		{"update invalid", http.MethodPut, "/1", `{"packaged_on": "2026-12-14"}`, batch.ErrInvalidBatch, nil, http.StatusBadRequest},
		{"unexpected", http.MethodGet, "/", "", io.ErrUnexpectedEOF, nil, http.StatusInternalServerError},
		{"recipe unreadable", http.MethodGet, "/1", "", nil, io.ErrUnexpectedEOF, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := &fakeService{stored: stored, err: tt.err}
			if rec := serve(t, svc, fakeRecipes{err: tt.recipes}, tt.method, tt.target, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func TestHandler_Read(t *testing.T) {
	t.Parallel()

	svc := &fakeService{stored: map[int64]batch.Batch{
		1: {ID: 1, RecipeID: 2, Number: 1, BrewedOn: day(2026, time.December, 10)},
		2: {ID: 2, RecipeID: 2, Number: 2, PlannedOn: day(2026, time.December, 20)},
	}}

	t.Run("get has the checklist", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, svc, fakeRecipes{}, http.MethodGet, "/1", "")

		var out struct {
			Status    string `json:"status"`
			Day       int    `json:"day"`
			Checklist *struct {
				Total int `json:"total"`
			} `json:"checklist"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}

		if rec.Code != http.StatusOK || out.Status != "fermenting" || out.Day != 4 || out.Checklist == nil || out.Checklist.Total != 4 {
			t.Errorf("status = %d, body = %s, want fermenting on day 4 with a checklist", rec.Code, rec.Body)
		}
	})

	t.Run("list has no checklist", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, svc, fakeRecipes{}, http.MethodGet, "/", "")

		var out []struct {
			ID        int64  `json:"id"`
			Status    string `json:"status"`
			Checklist *struct {
			} `json:"checklist"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}

		if len(out) != 2 || out[1].Status != "planned" || out[0].Checklist != nil || out[1].Checklist != nil {
			t.Errorf("body = %s, want two batches without checklist", rec.Body)
		}
	})

	t.Run("empty list is []", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, &fakeService{}, fakeRecipes{}, http.MethodGet, "/", "")
		if strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("body = %s, want []", rec.Body)
		}
	})
}

func TestHandler_UpdateDelete(t *testing.T) {
	t.Parallel()

	svc := &fakeService{stored: map[int64]batch.Batch{1: {ID: 1, RecipeID: 2, Number: 4}}}
	body := `{"recipe_id": 77, "brewed_on": "2026-12-05", "packaged_on": "2026-12-12", "starter_ready": true}`

	rec := serve(t, svc, fakeRecipes{}, http.MethodPut, "/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}

	got := svc.updated
	if got.ID != 1 || got.RecipeID != 2 || !got.BrewedOn.Equal(day(2026, time.December, 5)) ||
		!got.PackagedOn.Equal(day(2026, time.December, 12)) || !got.StarterReady {
		t.Errorf("updated = %+v, want ID and recipe of the stored batch, not the body's recipe_id", got)
	}

	var out struct {
		Number int    `json:"number"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Number != 4 || out.Status != "conditioning" {
		t.Errorf("body = %s (%v), want number 4 conditioning", rec.Body, err)
	}

	if rec := serve(t, svc, fakeRecipes{}, http.MethodDelete, "/1", ""); rec.Code != http.StatusNoContent || svc.deleted != 1 {
		t.Errorf("DELETE status = %d, deleted = %d, want 204 and 1", rec.Code, svc.deleted)
	}
}

func TestHandler_Subroutes(t *testing.T) {
	t.Parallel()

	h := batchhandler.NewHandler(
		handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))),
		&fakeService{stored: map[int64]batch.Batch{1: {ID: 1, RecipeID: 2, Number: 1}}},
		fakeRecipes{},
		batchhandler.WithSubroutes(func(r chi.Router) {
			r.Get("/log", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
		}),
	).Routes()

	for target, want := range map[string]int{"/1": http.StatusOK, "/1/log": http.StatusOK, "/1/nope": http.StatusNotFound} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", target, rec.Code, want)
		}
	}
}

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func serve(t *testing.T, svc batchhandler.Service, recipes batchhandler.RecipeReader, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	h := batchhandler.NewHandler(
		handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))),
		svc,
		recipes,
		batchhandler.WithClock(func() time.Time { return time.Date(2026, time.December, 14, 18, 30, 0, 0, time.UTC) }),
	).Routes()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	return rec
}

func assertCreated(t *testing.T, got batch.Batch) {
	t.Helper()

	if got.RecipeID != 2 || !got.PlannedOn.Equal(day(2026, time.December, 20)) || !got.BrewedOn.IsZero() ||
		got.Notes != "IPA" || !got.IngredientsBought || got.EstimatedCost != 18000 || got.WortCorrection != 1.04 {
		t.Errorf("created = %+v, want the body's batch", got)
	}
}

func assertCreatedBody(t *testing.T, raw []byte) {
	t.Helper()

	var out struct {
		ID        int64  `json:"id"`
		RecipeID  int64  `json:"recipe_id"`
		Number    int    `json:"number"`
		Status    string `json:"status"`
		PlannedOn string `json:"planned_on"`
		Checklist struct {
			Total int `json:"total"`
		} `json:"checklist"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}

	if out.ID != 6 || out.Number != 3 || out.RecipeID != 2 || out.Status != "planned" || out.PlannedOn != "2026-12-20" {
		t.Errorf("body = %+v, want the stored planned batch", out)
	}

	if out.Checklist.Total != 4 {
		t.Errorf("checklist total = %d, want 4 items", out.Checklist.Total)
	}
}
