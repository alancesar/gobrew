package recipe_test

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

	"gobrew/internal/handler"
	recipehandler "gobrew/internal/handler/recipe"
	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/usecase"
)

const (
	validBody = `{
	"name": "Pale Ale",
	"style_slug": "american-pale-ale",
	"equipment": {
		"id": 2,
		"name": "BIAB",
		"batch_size_l": 23,
		"pre_boil_volume_l": 28,
		"efficiency": 0.72,
		"boil_time_min": 60,
		"bitterness_method": "tinseth"
	},
	"fermentables": [{
		"slug": "pale-ale",
		"name": "Pale Ale",
		"maltster": "Weyermann",
		"country": "DEU",
		"category": "Grain",
		"quantity_g": 5000,
		"color_lovibond": 3,
		"ppg": 37,
		"late_addition": false
	}],
	"hops": [
		{"slug": "cascade", "name": "Cascade", "quantity_g": 30, "alpha_acids": 0.06,
		 "form": "pellet", "application": "boil", "duration": 60},
		{"name": "Citra", "quantity_g": 50, "alpha_acids": 0.12,
		 "form": "pellet", "application": "dry_hopping", "duration": 3}
	],
	"misc": [{"name": "Whirlfloc", "type": "fining", "use": "boil", "amount": 1, "unit": "item", "time": 15}],
	"yeast": {
		"slug": "us-05",
		"name": "SafAle US-05",
		"laboratory": "Fermentis",
		"product": "US-05",
		"quantity_g": 11.5,
		"form": "dry",
		"attenuation_min": 0.78,
		"attenuation_max": 0.82,
		"temperature_min_c": 18,
		"temperature_max_c": 22,
		"flocculation": "medium"
	},
	"notes": "first batch"
}`
)

type (
	fakeService struct {
		created  recipe.Recipe
		updated  recipe.Recipe
		filter   recipe.Filter
		deleted  int64
		stored   map[int64]recipe.Recipe
		versions []recipe.Recipe
		err      error
	}

	fakeBatches struct {
		recipeID int64
		batches  []batch.Batch
		err      error
	}
)

func (f *fakeService) Create(_ context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	f.created = r
	r.ID, r.Origin, r.Version = 1, 1, 1

	return r, f.err
}

func (f *fakeService) Get(_ context.Context, id int64) (recipe.Recipe, error) {
	if f.err != nil {
		return recipe.Recipe{}, f.err
	}

	r, ok := f.stored[id]
	if !ok {
		return recipe.Recipe{}, fmt.Errorf("get %d: %w", id, usecase.ErrNotFound)
	}

	return r, nil
}

func (f *fakeService) List(_ context.Context, filter recipe.Filter) ([]recipe.Recipe, error) {
	f.filter = filter

	return nil, f.err
}

func (f *fakeService) ListVersions(context.Context, int64) ([]recipe.Recipe, error) {
	return f.versions, f.err
}

func (f *fakeService) Update(_ context.Context, r recipe.Recipe) (recipe.Recipe, error) {
	f.updated = r
	r.ID, r.Origin, r.Version = 9, r.ID, 2

	return r, f.err
}

func (f *fakeService) Delete(_ context.Context, id int64) error {
	f.deleted = id

	return f.err
}

func (f *fakeBatches) ListByRecipe(_ context.Context, recipeID int64) ([]batch.Batch, error) {
	f.recipeID = recipeID

	return f.batches, f.err
}

func TestHandler_Create(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	rec := serve(t, svc, &fakeBatches{}, http.MethodPost, "/", validBody)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	got := svc.created
	if got.Name != "Pale Ale" || got.Style.Slug != "american-pale-ale" || got.Notes != "first batch" {
		t.Errorf("created = %+v, want the body's recipe and style slug", got)
	}

	if got.Equipment.ID != 2 || got.Equipment.BatchSize.InLiters() != 23 || got.Equipment.BitternessMethod != "tinseth" {
		t.Errorf("equipment = %+v, want the copy of profile 2", got.Equipment)
	}

	assertFermentable(t, got.Fermentables[0])
	assertHops(t, got.Hops)
	assertMisc(t, got.Misc[0])
	assertYeast(t, got.Yeast)

	var body struct {
		ID    int64 `json:"id"`
		Stats struct {
			OG  float64   `json:"og"`
			IBU float64   `json:"ibu"`
			Per []float64 `json:"ibu_per_hop"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.ID != 1 || body.Stats.OG < 1.04 || body.Stats.IBU <= 0 || len(body.Stats.Per) != 2 {
		t.Errorf("body = %+v, want the stored recipe with its statistics", body)
	}
}

func TestHandler_CreateWithoutStyle(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	body := strings.Replace(validBody, `"style_slug": "american-pale-ale",`, "", 1)

	if rec := serve(t, svc, &fakeBatches{}, http.MethodPost, "/", body); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	if svc.created.Style != (style.Style{}) {
		t.Errorf("style = %+v, want none", svc.created.Style)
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
		{"invalid recipe", http.MethodPost, "/", validBody, recipe.ErrInvalidRecipe, http.StatusBadRequest},
		{"bad id", http.MethodGet, "/abc", "", nil, http.StatusBadRequest},
		{"bad id on update", http.MethodPut, "/0", validBody, nil, http.StatusBadRequest},
		{"bad id on versions", http.MethodGet, "/x/versions", "", nil, http.StatusBadRequest},
		{"bad id on batches", http.MethodGet, "/-1/batches", "", nil, http.StatusBadRequest},
		{"malformed update body", http.MethodPut, "/1", `[`, nil, http.StatusBadRequest},
		{"not found", http.MethodGet, "/9", "", nil, http.StatusNotFound},
		{"batches of a missing recipe", http.MethodGet, "/9/batches", "", nil, http.StatusNotFound},
		{"update not found", http.MethodPut, "/9", validBody, usecase.ErrNotFound, http.StatusNotFound},
		{"versions not found", http.MethodGet, "/9/versions", "", usecase.ErrNotFound, http.StatusNotFound},
		{"delete in use", http.MethodDelete, "/1", "", usecase.ErrInUse, http.StatusConflict},
		{"unexpected", http.MethodGet, "/", "", io.ErrUnexpectedEOF, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := &fakeService{err: tt.err}
			if rec := serve(t, svc, &fakeBatches{}, tt.method, tt.target, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}

func TestHandler_List(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}
	rec := serve(t, svc, &fakeBatches{}, http.MethodGet, "/?search=pale&style=american-ipa", "")

	if want := (recipe.Filter{Search: "pale", Style: "american-ipa"}); svc.filter != want {
		t.Errorf("filter = %+v, want %+v", svc.filter, want)
	}

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("status = %d, body = %s, want 200 []", rec.Code, rec.Body)
	}
}

func TestHandler_UpdateDelete(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, &fakeBatches{}, http.MethodPut, "/4", validBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if svc.updated.ID != 4 || svc.updated.Name != "Pale Ale" {
		t.Errorf("updated = %+v, want ID 4 from the URL", svc.updated)
	}

	var body struct {
		ID      int64 `json:"id"`
		Origin  int64 `json:"origin_id"`
		Version int   `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.ID != 9 || body.Origin != 4 || body.Version != 2 {
		t.Errorf("body = %+v, want the new version the use case stored", body)
	}

	if rec := serve(t, svc, &fakeBatches{}, http.MethodDelete, "/4", ""); rec.Code != http.StatusNoContent || svc.deleted != 4 {
		t.Errorf("DELETE status = %d, deleted = %d, want 204 and 4", rec.Code, svc.deleted)
	}
}

func TestHandler_ListVersions(t *testing.T) {
	t.Parallel()

	svc := &fakeService{versions: []recipe.Recipe{{ID: 1, Origin: 1, Version: 1}, {ID: 9, Origin: 1, Version: 2}}}
	rec := serve(t, svc, &fakeBatches{}, http.MethodGet, "/9/versions", "")

	var body []struct {
		ID      int64 `json:"id"`
		Version int   `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body) != 2 || body[1].ID != 9 || body[1].Version != 2 {
		t.Errorf("body = %s (%v), want both versions in order", rec.Body, err)
	}
}

func TestHandler_ListBatches(t *testing.T) {
	t.Parallel()

	svc := &fakeService{stored: map[int64]recipe.Recipe{
		3: {ID: 3, Style: style.Style{Slug: "american-pale-ale"}},
	}}
	batches := &fakeBatches{batches: []batch.Batch{
		{ID: 1, RecipeID: 3, Number: 1, BrewedOn: day(2026, time.December, 10), IngredientsBought: true},
		{ID: 2, RecipeID: 3, Number: 2, PlannedOn: day(2026, time.December, 20)},
	}}

	rec := serve(t, svc, batches, http.MethodGet, "/3/batches", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if batches.recipeID != 3 {
		t.Errorf("listed batches of recipe %d, want 3", batches.recipeID)
	}

	var body []struct {
		Number    int    `json:"number"`
		Status    string `json:"status"`
		Day       *int   `json:"day"`
		Checklist *struct {
			Total int `json:"total"`
		} `json:"checklist"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if len(body) != 2 {
		t.Fatalf("body = %s, want two batches", rec.Body)
	}

	if body[0].Status != "fermenting" || body[0].Day == nil || *body[0].Day != 4 || body[0].Checklist == nil || body[0].Checklist.Total != 4 {
		t.Errorf("first batch = %+v, want fermenting on day 4 with its checklist", body[0])
	}

	if body[1].Status != "planned" || body[1].Day != nil {
		t.Errorf("second batch = %+v, want planned without a day", body[1])
	}

	empty := serve(t, svc, &fakeBatches{}, http.MethodGet, "/3/batches", "")
	if strings.TrimSpace(empty.Body.String()) != "[]" {
		t.Errorf("body = %s, want []", empty.Body)
	}

	failing := serve(t, svc, &fakeBatches{err: io.ErrUnexpectedEOF}, http.MethodGet, "/3/batches", "")
	if failing.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", failing.Code)
	}
}

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func serve(t *testing.T, svc recipehandler.Service, batches recipehandler.BatchLister, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	h := recipehandler.NewHandler(
		handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil))),
		svc,
		batches,
		recipehandler.WithClock(func() time.Time { return time.Date(2026, time.December, 14, 18, 30, 0, 0, time.UTC) }),
	).Routes()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	return rec
}

func assertFermentable(t *testing.T, f recipe.Fermentable) {
	t.Helper()

	if f.Slug != "pale-ale" || f.Maltster != "Weyermann" || f.Country != "DEU" || f.Quantity.InGrams() != 5000 ||
		f.Color.MaltRating() != 3 || f.PPG != 37 {
		t.Errorf("fermentable = %+v", f)
	}
}

func assertHops(t *testing.T, hops []recipe.Hop) {
	t.Helper()

	if len(hops) != 2 || hops[0].Slug != "cascade" || hops[0].Application.Type != "boil" || hops[0].Application.Duration != 60 {
		t.Fatalf("hops = %+v", hops)
	}

	if dry := hops[1]; dry.Application.Type != "dry_hopping" || dry.Application.Duration != 3 || dry.Quantity.InGrams() != 50 {
		t.Errorf("dry hop = %+v", dry)
	}
}

func assertMisc(t *testing.T, m recipe.Misc) {
	t.Helper()

	if m.Name != "Whirlfloc" || m.Type != recipe.FiningMisc || m.Use != recipe.BoilMisc || m.Unit != recipe.ItemMisc || m.Time != 15 {
		t.Errorf("misc = %+v", m)
	}
}

func assertYeast(t *testing.T, y recipe.Yeast) {
	t.Helper()

	if y.Slug != "us-05" || y.Quantity.InGrams() != 11.5 || y.Attenuation.Max != 0.82 ||
		y.Temperature.Min.InCelsius() != 18 || y.Flocculation != "medium" {
		t.Errorf("yeast = %+v", y)
	}
}
