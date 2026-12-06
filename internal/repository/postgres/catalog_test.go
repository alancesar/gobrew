package postgres_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/usecase"
)

func TestCatalogRepository_GetStyle(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	got, err := uc.GetStyle(ctx, "american-pale-ale")
	if err != nil {
		t.Fatalf("GetStyle() error = %v", err)
	}

	gotID := [...]string{got.ID, got.Name, got.Category, got.SuggestedCategory, got.Country}
	if wantID := [...]string{"18B", "American Pale Ale", "Pale American Ale", "", "USA"}; gotID != wantID {
		t.Errorf("GetStyle() code, name, category, suggested category, country = %q, want %q", gotID, wantID)
	}

	if got.Glassware == nil || got.Glassware.Slug != "pint" || got.Glassware.Default {
		t.Errorf("GetStyle() glassware = %v, want pint", got.Glassware)
	}

	if !slices.Contains(got.Tags, "hoppy") || len(got.CommercialExamples) == 0 {
		t.Errorf("GetStyle() tags = %v, examples = %v, want hoppy and some examples",
			got.Tags, got.CommercialExamples)
	}

	if got.OG == nil || got.Bitterness == nil || got.OverallImpression == "" || got.Aroma == "" {
		t.Errorf("GetStyle() has no OG or bitterness range, or no description: %+v", got)
	}

	if _, err := uc.GetStyle(ctx, "no-such-style"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("GetStyle(no-such-style) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestCatalogRepository_ListStyles(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	for name, filter := range map[string]catalog.StyleFilter{
		"search by name":     {Search: "pale ale"},
		"search by code":     {Search: "18b"},
		"category and tag":   {Category: "Pale American Ale", Tag: "hoppy"},
		"everything matches": {},
	} {
		list, err := uc.ListStyles(ctx, filter)
		if err != nil {
			t.Fatalf("ListStyles(%s) error = %v", name, err)
		}

		if !slices.ContainsFunc(list, func(s catalog.Style) bool { return s.Slug == "american-pale-ale" }) {
			t.Errorf("ListStyles(%s) has no american-pale-ale", name)
		}

		if !slices.IsSortedFunc(list, func(a, b catalog.Style) int { return strings.Compare(a.ID, b.ID) }) {
			t.Errorf("ListStyles(%s) is not ordered by BJCP code", name)
		}
	}

	hoppy, err := uc.ListStyles(ctx, catalog.StyleFilter{Tag: "hoppy"})
	if err != nil {
		t.Fatalf("ListStyles(hoppy) error = %v", err)
	}

	for _, s := range hoppy {
		if !slices.Contains(s.Tags, "hoppy") {
			t.Errorf("ListStyles(hoppy) has %s, tagged %v", s.Slug, s.Tags)
		}
	}

	if list, err := uc.ListStyles(ctx, catalog.StyleFilter{Search: "%"}); err != nil || len(list) != 0 {
		t.Errorf("ListStyles(%%) = %d styles, %v, want none", len(list), err)
	}
}

func TestCatalogRepository_GetHop(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	got, err := uc.GetHop(ctx, "cascade-us")
	if err != nil {
		t.Fatalf("GetHop() error = %v", err)
	}

	if got.Country != "USA" || got.AlphaAcids == nil || got.AlphaAcids.Min <= 0 || got.AlphaAcids.Max >= 1 {
		t.Errorf("GetHop() country = %q, alpha acids = %v, want USA and a fraction", got.Country, got.AlphaAcids)
	}

	if len(got.Purposes) == 0 || len(got.Substitutes) == 0 || got.Description == "" {
		t.Errorf("GetHop() purposes = %v, substitutes = %v, want some", got.Purposes, got.Substitutes)
	}

	if _, err := uc.GetHop(ctx, "no-such-hop"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("GetHop(no-such-hop) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestCatalogRepository_ListHops(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	list, err := uc.ListHops(ctx, catalog.HopFilter{Search: "CASCADE"})
	if err != nil {
		t.Fatalf("ListHops() error = %v", err)
	}

	for _, slug := range []string{"cascade-argentina", "cascade-australia", "cascade-new-zealand", "cascade-us"} {
		if !slices.ContainsFunc(list, func(h catalog.Hop) bool { return h.Slug == slug }) {
			t.Errorf("ListHops(cascade) has no %s", slug)
		}
	}

	aroma, err := uc.ListHops(ctx, catalog.HopFilter{Purpose: "Aroma", Characteristic: "Citrus"})
	if err != nil {
		t.Fatalf("ListHops(Aroma, Citrus) error = %v", err)
	}

	if len(aroma) == 0 {
		t.Error("ListHops(Aroma, Citrus) is empty")
	}

	for _, h := range aroma {
		if !slices.Contains(h.Purposes, "Aroma") || !slices.Contains(h.Characteristics, "Citrus") {
			t.Errorf("ListHops(Aroma, Citrus) has %s: %v, %v", h.Slug, h.Purposes, h.Characteristics)
		}
	}

	if !slices.IsSortedFunc(aroma, func(a, b catalog.Hop) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("ListHops() is not ordered by name")
	}
}

func TestCatalogRepository_Fermentables(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	got, err := uc.GetFermentable(ctx, "agraria-pale-ale-malt-bra")
	if err != nil {
		t.Fatalf("GetFermentable() error = %v", err)
	}

	if got.Category != "Grain" || got.Type != "Base malt" || got.Country != "BRA" || !got.Mashed || got.PPG <= 0 {
		t.Errorf("GetFermentable() = %+v, want a mashed Brazilian base malt", got)
	}

	crystal, err := uc.ListFermentables(ctx, catalog.FermentableFilter{Search: "caramel", Type: "Crystal malt"})
	if err != nil {
		t.Fatalf("ListFermentables() error = %v", err)
	}

	if len(crystal) == 0 {
		t.Error("ListFermentables(caramel, Crystal malt) is empty")
	}

	for _, f := range crystal {
		if f.Type != "Crystal malt" || !strings.Contains(strings.ToLower(f.Name), "caramel") {
			t.Errorf("ListFermentables(caramel, Crystal malt) has %s, %s", f.Name, f.Type)
		}
	}

	if _, err := uc.GetFermentable(ctx, "no-such-fermentable"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("GetFermentable(no-such-fermentable) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestCatalogRepository_GetYeast(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	got, err := uc.GetYeast(ctx, "white-labs-wlp001-california-ale")
	if err != nil {
		t.Fatalf("GetYeast() error = %v", err)
	}

	if got.Description == "" || got.BestFor == "" {
		t.Errorf("GetYeast() description %q, best for %q, want both", got.Description, got.BestFor)
	}

	got.Description, got.BestFor = "", ""
	want := catalog.Yeast{
		Slug: "white-labs-wlp001-california-ale", Name: "California Ale", Laboratory: "White Labs",
		Product: "WLP001", Type: "Ale", Form: yeast.LiquidForm, Flocculation: yeast.MediumFlocculation,
		Temperature:      &yeast.TemperatureRange{Min: temperature.NewInCelsius(20), Max: temperature.NewInCelsius(23)},
		Attenuation:      &yeast.AttenuationRange{Min: 0.765, Max: 0.765},
		AlcoholTolerance: "high",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetYeast() = %+v, want %+v", got, want)
	}

	// A brand and a tolerance in percent.
	abv := 0.105
	saflager, err := uc.GetYeast(ctx, "fermentis-s-189-swiss-lager")
	if err != nil {
		t.Fatalf("GetYeast() error = %v", err)
	}

	if saflager.Brand != "Saflager" || saflager.AlcoholToleranceABV == nil || *saflager.AlcoholToleranceABV != abv {
		t.Errorf("GetYeast() = %+v, want brand Saflager and a tolerance of %v", saflager, abv)
	}

	// A reversed temperature range in the source.
	unknown, err := uc.GetYeast(ctx, "white-labs-wlp026-premium-bitter-ale")
	if err != nil {
		t.Fatalf("GetYeast() error = %v", err)
	}

	if unknown.Temperature != nil || unknown.Attenuation == nil {
		t.Errorf("GetYeast() = %+v, want no temperature range", unknown)
	}

	if _, err := uc.GetYeast(ctx, "no-such-yeast"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("GetYeast(no-such-yeast) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestCatalogRepository_ListYeasts(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	byProduct, err := uc.ListYeasts(ctx, catalog.YeastFilter{Search: "us-05", Form: yeast.DryForm})
	if err != nil {
		t.Fatalf("ListYeasts() error = %v", err)
	}

	if len(byProduct) != 1 || byProduct[0].Slug != "fermentis-us-05-american-ale" {
		t.Errorf("ListYeasts(us-05, dry) = %+v, want US-05", byProduct)
	}

	lagers, err := uc.ListYeasts(ctx, catalog.YeastFilter{Laboratory: "Wyeast", Type: "Lager"})
	if err != nil {
		t.Fatalf("ListYeasts() error = %v", err)
	}

	if len(lagers) == 0 {
		t.Error("ListYeasts(Wyeast, Lager) is empty")
	}

	for _, y := range lagers {
		if y.Laboratory != "Wyeast" || y.Type != "Lager" {
			t.Errorf("ListYeasts(Wyeast, Lager) has %s, %s", y.Laboratory, y.Type)
		}
	}
}

func TestCatalogRepository_Glassware(t *testing.T) {
	t.Parallel()

	glassware, err := usecase.NewCatalog(postgres.NewCatalogRepository(open(t))).ListGlassware(t.Context())
	if err != nil {
		t.Fatalf("ListGlassware() error = %v", err)
	}

	if len(glassware) != 12 {
		t.Errorf("ListGlassware() = %d glasses, want 12", len(glassware))
	}

	if !slices.IsSortedFunc(glassware, func(a, b catalog.Glassware) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("ListGlassware() is not ordered by name")
	}
}

func TestCatalogRepository_DefaultGlassware(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	glassware, err := uc.ListGlassware(ctx)
	if err != nil {
		t.Fatalf("ListGlassware() error = %v", err)
	}

	var defaults []string
	for _, g := range glassware {
		if g.Default {
			defaults = append(defaults, g.Slug)
		}
	}

	if !slices.Equal(defaults, []string{"shaker"}) {
		t.Errorf("ListGlassware() default glasses = %v, want [shaker]", defaults)
	}

	if g, err := uc.DefaultGlassware(ctx); err != nil || g.Slug != "shaker" || !g.Default {
		t.Errorf("DefaultGlassware() = %+v, %v, want the default shaker", g, err)
	}

	styles, err := uc.ListStyles(ctx, catalog.StyleFilter{})
	if err != nil {
		t.Fatalf("ListStyles() error = %v", err)
	}

	for _, s := range styles {
		if s.Glassware == nil {
			t.Errorf("ListStyles() %s has no glass", s.Slug)
		}
	}

	// 01C Cream Ale recommends no glass: it is served in the default one.
	cream, err := uc.GetStyle(ctx, "cream-ale")
	if err != nil {
		t.Fatalf("GetStyle(cream-ale) error = %v", err)
	}

	if cream.Glassware == nil || cream.Glassware.Slug != "shaker" || !cream.Glassware.Default {
		t.Errorf("GetStyle(cream-ale) glassware = %v, want the default shaker", cream.Glassware)
	}
}
