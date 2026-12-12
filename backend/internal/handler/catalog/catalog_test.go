package catalog_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gobrew/internal/handler"
	cataloghandler "gobrew/internal/handler/catalog"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/usecase"
)

type (
	fakeReader struct {
		styles       []catalog.Style
		styleBySlug  map[string]catalog.Style
		styleFilter  catalog.StyleFilter
		hops         []catalog.Hop
		hopBySlug    map[string]catalog.Hop
		hopFilter    catalog.HopFilter
		fermentables []catalog.Fermentable
		fermBySlug   map[string]catalog.Fermentable
		fermFilter   catalog.FermentableFilter
		yeasts       []catalog.Yeast
		yeastBySlug  map[string]catalog.Yeast
		yeastFilter  catalog.YeastFilter
		glassware    []catalog.Glassware
		defaultGlass *catalog.Glassware
		err          error
	}
)

func (f *fakeReader) ListStyles(_ context.Context, filter catalog.StyleFilter) ([]catalog.Style, error) {
	f.styleFilter = filter
	return f.styles, f.err
}

func (f *fakeReader) GetStyle(_ context.Context, slug string) (catalog.Style, error) {
	if f.err != nil {
		return catalog.Style{}, f.err
	}

	s, ok := f.styleBySlug[slug]
	if !ok {
		return catalog.Style{}, usecase.ErrNotFound
	}

	return s, nil
}

func (f *fakeReader) ListHops(_ context.Context, filter catalog.HopFilter) ([]catalog.Hop, error) {
	f.hopFilter = filter
	return f.hops, f.err
}

func (f *fakeReader) GetHop(_ context.Context, slug string) (catalog.Hop, error) {
	if f.err != nil {
		return catalog.Hop{}, f.err
	}

	h, ok := f.hopBySlug[slug]
	if !ok {
		return catalog.Hop{}, usecase.ErrNotFound
	}

	return h, nil
}

func (f *fakeReader) ListFermentables(_ context.Context, filter catalog.FermentableFilter) ([]catalog.Fermentable, error) {
	f.fermFilter = filter
	return f.fermentables, f.err
}

func (f *fakeReader) GetFermentable(_ context.Context, slug string) (catalog.Fermentable, error) {
	if f.err != nil {
		return catalog.Fermentable{}, f.err
	}

	item, ok := f.fermBySlug[slug]
	if !ok {
		return catalog.Fermentable{}, usecase.ErrNotFound
	}

	return item, nil
}

func (f *fakeReader) ListYeasts(_ context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error) {
	f.yeastFilter = filter
	return f.yeasts, f.err
}

func (f *fakeReader) GetYeast(_ context.Context, slug string) (catalog.Yeast, error) {
	if f.err != nil {
		return catalog.Yeast{}, f.err
	}

	y, ok := f.yeastBySlug[slug]
	if !ok {
		return catalog.Yeast{}, usecase.ErrNotFound
	}

	return y, nil
}

func (f *fakeReader) ListGlassware(context.Context) ([]catalog.Glassware, error) {
	return f.glassware, f.err
}

func (f *fakeReader) DefaultGlassware(context.Context) (catalog.Glassware, error) {
	if f.err != nil {
		return catalog.Glassware{}, f.err
	}

	if f.defaultGlass == nil {
		return catalog.Glassware{}, usecase.ErrNotFound
	}

	return *f.defaultGlass, nil
}

func TestHandler_Routes(t *testing.T) {
	t.Parallel()

	reader := &fakeReader{
		styleBySlug: map[string]catalog.Style{
			"american-pale-ale": {Style: style.Style{ID: "18B", Slug: "american-pale-ale", Name: "American Pale Ale"}},
		},
		hopBySlug: map[string]catalog.Hop{
			"cascade": {Slug: "cascade", Name: "Cascade"},
		},
		fermBySlug: map[string]catalog.Fermentable{
			"pale-ale": {Slug: "pale-ale", Name: "Pale Ale", Category: fermentable.GrainCategory, Color: color.NewInLovibond(3), PPG: 37},
		},
		yeastBySlug: map[string]catalog.Yeast{
			"us-05": {Slug: "us-05", Name: "SafAle US-05", Laboratory: "Fermentis"},
		},
		defaultGlass: &catalog.Glassware{Slug: "shaker", Name: "Shaker", Default: true},
	}
	h := cataloghandler.NewHandler(newDiscardResponder(), reader).Routes()

	tests := []struct {
		target    string
		status    int
		emptyList bool
	}{
		{"/styles", http.StatusOK, true},
		{"/styles/american-pale-ale", http.StatusOK, false},
		{"/styles/missing", http.StatusNotFound, false},
		{"/hops", http.StatusOK, true},
		{"/hops/cascade", http.StatusOK, false},
		{"/hops/missing", http.StatusNotFound, false},
		{"/fermentables", http.StatusOK, true},
		{"/fermentables/pale-ale", http.StatusOK, false},
		{"/fermentables/missing", http.StatusNotFound, false},
		{"/yeasts", http.StatusOK, true},
		{"/yeasts/us-05", http.StatusOK, false},
		{"/yeasts/missing", http.StatusNotFound, false},
		{"/glassware", http.StatusOK, true},
		{"/glassware/default", http.StatusOK, false},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.target, nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}

			if tt.emptyList && strings.TrimSpace(rec.Body.String()) != "[]" {
				t.Errorf("body = %s, want []", rec.Body.String())
			}
		})
	}
}

func TestHandler_Filters(t *testing.T) {
	t.Parallel()

	t.Run("styles", func(t *testing.T) {
		t.Parallel()

		reader := &fakeReader{}
		cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet,
				"/styles?search=18b&category=Pale+American+Ale&tag=hoppy", nil))

		want := catalog.StyleFilter{Search: "18b", Category: "Pale American Ale", Tag: "hoppy"}
		if reader.styleFilter != want {
			t.Errorf("filter = %+v, want %+v", reader.styleFilter, want)
		}
	})

	t.Run("hops", func(t *testing.T) {
		t.Parallel()

		reader := &fakeReader{}
		cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet,
				"/hops?search=casc&purpose=Aroma&flavor=Grapefruit&flavor_category=Citrus&alpha_level=Moderate", nil))

		want := catalog.HopFilter{
			Search:         "casc",
			Purpose:        "Aroma",
			Flavor:         "Grapefruit",
			FlavorCategory: "Citrus",
			AlphaLevel:     "Moderate",
		}
		if reader.hopFilter != want {
			t.Errorf("filter = %+v, want %+v", reader.hopFilter, want)
		}
	})

	t.Run("fermentables", func(t *testing.T) {
		t.Parallel()

		reader := &fakeReader{}
		cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet,
				"/fermentables?search=pilsen&category=Grain&type=Base", nil))

		want := catalog.FermentableFilter{Search: "pilsen", Category: fermentable.GrainCategory, Type: "Base"}
		if reader.fermFilter != want {
			t.Errorf("filter = %+v, want %+v", reader.fermFilter, want)
		}
	})

	t.Run("yeasts", func(t *testing.T) {
		t.Parallel()

		reader := &fakeReader{}
		cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet,
				"/yeasts?search=us-05&laboratory=Fermentis&type=Ale&form=dry", nil))

		want := catalog.YeastFilter{Search: "us-05", Laboratory: "Fermentis", Type: "Ale", Form: yeast.DryForm}
		if reader.yeastFilter != want {
			t.Errorf("filter = %+v, want %+v", reader.yeastFilter, want)
		}
	})
}

func TestHandler_GetStyle(t *testing.T) {
	t.Parallel()

	reader := &fakeReader{
		styleBySlug: map[string]catalog.Style{
			"american-pale-ale": {
				Style: style.Style{
					ID:              "18B",
					Slug:            "american-pale-ale",
					Name:            "American Pale Ale",
					Category:        "Pale American Ale",
					OG:              &style.Range[density.Density]{Min: density.NewInSG(1.045), Max: density.NewInSG(1.060)},
					FG:              &style.Range[density.Density]{Min: density.NewInSG(1.010), Max: density.NewInSG(1.015)},
					Bitterness:      &style.Range[float64]{Min: 30, Max: 50},
					Color:           &style.Range[color.Color]{Min: color.NewInSRM(5), Max: color.NewInSRM(10)},
					AlcoholByVolume: &style.Range[float64]{Min: 0.045, Max: 0.062},
					Carbonation:     &style.Range[float64]{Min: 2.2, Max: 2.7},
				},
				Glassware: &catalog.Glassware{Slug: "pint", Name: "Pint"},
				Tags:      []string{"hoppy"},
			},
		},
	}

	rec := httptest.NewRecorder()
	cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/styles/american-pale-ale", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var body struct {
		ID        string `json:"id"`
		Slug      string `json:"slug"`
		Glassware struct {
			Slug string `json:"slug"`
		} `json:"glassware"`
		OG struct {
			Min float64 `json:"min"`
			Max float64 `json:"max"`
		} `json:"og"`
		Color struct {
			Min struct {
				SRM float64 `json:"srm"`
				EBC float64 `json:"ebc"`
				Hex string  `json:"hex"`
			} `json:"min"`
		} `json:"color"`
		CommercialExamples []string `json:"commercial_examples"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.ID != "18B" || body.Glassware.Slug != "pint" || body.OG.Min != 1.045 {
		t.Errorf("unexpected style body: %+v", body)
	}

	if body.Color.Min.SRM != 5 || body.Color.Min.Hex != "#FBB123" {
		t.Errorf("color.min = %+v, want SRM=5 Hex=#FBB123", body.Color.Min)
	}

	if body.CommercialExamples == nil {
		t.Error("commercial_examples = nil, want []")
	}
}

func TestHandler_GetYeast(t *testing.T) {
	t.Parallel()

	abv := 0.11
	reader := &fakeReader{
		yeastBySlug: map[string]catalog.Yeast{
			"us-05": {
				Slug:                "us-05",
				Name:                "SafAle US-05",
				Laboratory:          "Fermentis",
				Product:             "US-05",
				Type:                "Ale",
				Form:                yeast.DryForm,
				Temperature:         &yeast.TemperatureRange{Min: temperature.NewInFahrenheit(59), Max: temperature.NewInFahrenheit(77)},
				Attenuation:         &yeast.AttenuationRange{Min: 0.78, Max: 0.82},
				Flocculation:        yeast.MediumFlocculation,
				AlcoholToleranceABV: &abv,
			},
		},
	}

	rec := httptest.NewRecorder()
	cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/yeasts/us-05", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var body struct {
		TemperatureC struct {
			Min float64 `json:"min"`
			Max float64 `json:"max"`
		} `json:"temperature_c"`
		AltNames []string `json:"alt_names"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.TemperatureC.Min != 15 || body.TemperatureC.Max != 25 {
		t.Errorf("temperature_c = %+v, want 15–25", body.TemperatureC)
	}

	if body.AltNames == nil {
		t.Error("alt_names = nil, want []")
	}
}

func TestHandler_GetFermentable(t *testing.T) {
	t.Parallel()

	reader := &fakeReader{
		fermBySlug: map[string]catalog.Fermentable{
			"crystal-40": {
				Slug:     "crystal-40",
				Name:     "Crystal 40",
				Category: fermentable.GrainCategory,
				Type:     "Crystal",
				Country:  "USA",
				Color:    color.NewInLovibond(40),
				PPG:      34,
			},
		},
	}

	rec := httptest.NewRecorder()
	cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fermentables/crystal-40", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var body struct {
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.ColorLovibond != 40 || body.PPG != 34 {
		t.Errorf("body = %+v, want color_lovibond=40 ppg=34", body)
	}
}

func TestHandler_GetHop(t *testing.T) {
	t.Parallel()

	reader := &fakeReader{
		hopBySlug: map[string]catalog.Hop{
			"cascade": {
				Slug:       "cascade",
				Name:       "Cascade",
				AlphaAcids: &style.Range[float64]{Min: 0.045, Max: 0.07},
				Flavors:    []catalog.Flavor{{Name: "Grapefruit", Category: "Citrus"}},
			},
		},
	}

	rec := httptest.NewRecorder()
	cataloghandler.NewHandler(newDiscardResponder(), reader).Routes().
		ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/hops/cascade", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var body struct {
		AltNames    []string `json:"alt_names"`
		Purposes    []string `json:"purposes"`
		Substitutes []string `json:"substitutes"`
		Pairings    []string `json:"pairings"`
		Flavors     []struct {
			Name     string `json:"name"`
			Category string `json:"category"`
		} `json:"flavors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body.AltNames == nil || body.Purposes == nil || body.Substitutes == nil || body.Pairings == nil {
		t.Errorf("nil slice in hop body: %+v", body)
	}

	if len(body.Flavors) != 1 || body.Flavors[0].Name != "Grapefruit" {
		t.Errorf("flavors = %+v, want [Grapefruit]", body.Flavors)
	}
}

func newDiscardResponder() *handler.Responder {
	return handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))
}
