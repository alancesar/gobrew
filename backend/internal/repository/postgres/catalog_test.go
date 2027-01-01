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

func TestCatalogRepository_GetStyle_Carbonation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	assertStyleCarbonation(t, uc, "american-pale-ale", 2.2, 2.7)
	assertStyleCarbonation(t, uc, "ordinary-bitter", 1.2, 2.0)
	assertStyleCarbonation(t, uc, "british-golden-ale", 1.3, 2.5)
	assertStyleCarbonation(t, uc, "british-brown-ale", 2.0, 2.5)
	assertStyleCarbonation(t, uc, "sweet-stout", 1.6, 2.3)
	assertStyleCarbonation(t, uc, "oatmeal-stout", 2.0, 2.5)
	assertStyleCarbonation(t, uc, "wee-heavy", 1.8, 2.4)
	assertStyleCarbonation(t, uc, "catharina-sour", 2.5, 3.5)
	assertStyleCarbonation(t, uc, "new-zealand-pilsner", 2.4, 2.7)

	brett, err := uc.GetStyle(ctx, "brett-beer")
	if err != nil {
		t.Fatalf("GetStyle(brett-beer) error = %v", err)
	}

	if brett.Carbonation != nil {
		t.Errorf("GetStyle(brett-beer) carbonation = %+v, want nil", brett.Carbonation)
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

	got, err := uc.GetHop(ctx, "cascade")
	if err != nil {
		t.Fatalf("GetHop() error = %v", err)
	}

	if got.Country != "USA" || got.AlphaLevel != "Moderate" || got.AlphaAcids == nil ||
		got.AlphaAcids.Min <= 0 || got.AlphaAcids.Max >= 1 {
		t.Errorf("GetHop() country = %q, alpha = %q %v, want USA, Moderate and a fraction",
			got.Country, got.AlphaLevel, got.AlphaAcids)
	}

	if !slices.Equal(got.Purposes, []string{"Aroma", "Bittering"}) || len(got.Substitutes) == 0 || got.Description == "" {
		t.Errorf("GetHop() purposes = %v, substitutes = %v, want both and some", got.Purposes, got.Substitutes)
	}

	// The site's order: Centennial is the hop most used with Cascade.
	if len(got.Pairings) == 0 || got.Pairings[0] != "centennial" {
		t.Errorf("GetHop() pairings = %v, want centennial first", got.Pairings)
	}

	if !slices.Contains(got.Flavors, catalog.Flavor{Name: "Grapefruit", Category: "Citrus"}) {
		t.Errorf("GetHop() flavors = %v, want Grapefruit (Citrus)", got.Flavors)
	}

	if _, err := uc.GetHop(ctx, "no-such-hop"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("GetHop(no-such-hop) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestCatalogRepository_ListHops(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	// An alternative name finds the hop.
	list, err := uc.ListHops(ctx, catalog.HopFilter{Search: "hbc 692"})
	if err != nil {
		t.Fatalf("ListHops() error = %v", err)
	}

	if len(list) != 1 || list[0].Slug != "talus" || !slices.Equal(list[0].AltNames, []string{"HBC 692"}) {
		t.Errorf("ListHops(hbc 692) = %+v, want talus", list)
	}

	filter := catalog.HopFilter{Purpose: "Aroma", Flavor: "Grapefruit", FlavorCategory: "Citrus", AlphaLevel: "High"}

	hops, err := uc.ListHops(ctx, filter)
	if err != nil {
		t.Fatalf("ListHops(%+v) error = %v", filter, err)
	}

	if len(hops) == 0 {
		t.Errorf("ListHops(%+v) is empty", filter)
	}

	for _, h := range hops {
		if !slices.Contains(h.Purposes, "Aroma") || h.AlphaLevel != "High" ||
			!slices.Contains(h.Flavors, catalog.Flavor{Name: "Grapefruit", Category: "Citrus"}) {
			t.Errorf("ListHops(%+v) has %s: %v, %s, %v", filter, h.Slug, h.Purposes, h.AlphaLevel, h.Flavors)
		}
	}

	if !slices.IsSortedFunc(hops, func(a, b catalog.Hop) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("ListHops() is not ordered by name")
	}
}

func TestCatalogRepository_Fermentables(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewCatalog(postgres.NewCatalogRepository(open(t)))

	got, err := uc.GetFermentable(ctx, "agraria-pale-ale-malt")
	if err != nil {
		t.Fatalf("GetFermentable() error = %v", err)
	}

	if got.Category != "Grain" || got.Type != "Base malt" || got.Country != "BRA" || got.PPG <= 0 {
		t.Errorf("GetFermentable() = %+v, want a Brazilian grain base malt", got)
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

	got := mustGetYeast(t, uc, "white-labs-california-ale-wlp001")
	if got.Description == "" {
		t.Error("GetYeast() has no description")
	}

	got.Description = ""
	want := catalog.Yeast{
		Slug: "white-labs-california-ale-wlp001", Name: "California Ale", Laboratory: "White Labs",
		Product: "WLP001", Type: "Ale", Form: yeast.LiquidForm, Flocculation: yeast.MediumFlocculation,
		Temperature:      &yeast.TemperatureRange{Min: temperature.NewInCelsius(20), Max: temperature.NewInCelsius(23)},
		Attenuation:      &yeast.AttenuationRange{Min: 0.73, Max: 0.80},
		AlcoholTolerance: "high",
		AltNames:         []string{},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetYeast() = %+v, want %+v", got, want)
	}

	// A tolerance in percent.
	abv := 0.105
	saflager := mustGetYeast(t, uc, "fermentis-saflager-swiss-lager-s-189")

	if saflager.AlcoholTolerance != "" || saflager.AlcoholToleranceABV == nil || *saflager.AlcoholToleranceABV != abv {
		t.Errorf("GetYeast() = %+v, want a tolerance of %v", saflager, abv)
	}

	// An alternative name.
	voyager := mustGetYeast(t, uc, "imperial-yeast-voyager-a05")
	if !slices.Equal(voyager.AltNames, []string{"Four Square"}) {
		t.Errorf("GetYeast() alternative names = %q, want [Four Square]", voyager.AltNames)
	}

	// A reversed temperature range in the source, fixed by yeast_overrides.csv.
	wlp026 := mustGetYeast(t, uc, "white-labs-premium-bitter-ale-wlp026")
	wantTemp := &yeast.TemperatureRange{Min: temperature.NewInCelsius(19), Max: temperature.NewInCelsius(21)}
	wantAtt := &yeast.AttenuationRange{Min: 0.7, Max: 0.75}

	if !reflect.DeepEqual(wlp026.Temperature, wantTemp) || !reflect.DeepEqual(wlp026.Attenuation, wantAtt) {
		t.Errorf("GetYeast(wlp026) = %+v, want temperature %+v and attenuation %+v", wlp026, wantTemp, wantAtt)
	}

	// A pure bacteria culture with genuinely NULL attenuation, flocculation, and tolerance.
	bacteria := mustGetYeast(t, uc, "escarpment-labs-lactobacillus-brevis")
	if bacteria.Temperature == nil || bacteria.Attenuation != nil ||
		bacteria.Flocculation != "" || bacteria.AlcoholTolerance != "" || bacteria.AlcoholToleranceABV != nil {
		t.Errorf("GetYeast(lactobacillus-brevis) = %+v, want temperature only", bacteria)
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

	if len(byProduct) != 1 || byProduct[0].Slug != "fermentis-safale-american-ale-us-05" {
		t.Errorf("ListYeasts(us-05, dry) = %+v, want US-05", byProduct)
	}

	byAltName, err := uc.ListYeasts(ctx, catalog.YeastFilter{Search: "four square"})
	if err != nil {
		t.Fatalf("ListYeasts() error = %v", err)
	}

	if len(byAltName) != 1 || byAltName[0].Slug != "imperial-yeast-voyager-a05" {
		t.Errorf("ListYeasts(four square) = %+v, want Voyager", byAltName)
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

	if len(glassware) != 17 {
		t.Errorf("ListGlassware() = %d glasses, want 17", len(glassware))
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

	// 34C Experimental Beer and 32A Classic Style Smoked Beer recommend no glass
	// (base-beer-dependent) and fall back to the default shaker; resolved styles
	// return their explicitly mapped glasses.
	assertStyleGlassware(t, uc, "experimental-beer", "shaker", true)
	assertStyleGlassware(t, uc, "classic-style-smoked-beer", "shaker", true)
	assertStyleGlassware(t, uc, "cream-ale", "pint", false)
	assertStyleGlassware(t, uc, "rauchbier", "seidel", false)
	assertStyleGlassware(t, uc, "belgian-dark-strong-ale", "chalice", false)
	assertStyleGlassware(t, uc, "flanders-red-ale", "tulip", false)
	assertStyleGlassware(t, uc, "american-lager", "pilsner", false)
}

func assertStyleCarbonation(t *testing.T, uc *usecase.Catalog, slug string, wantMin, wantMax float64) {
	t.Helper()

	s, err := uc.GetStyle(t.Context(), slug)
	if err != nil {
		t.Fatalf("GetStyle(%s) error = %v", slug, err)
	}

	if s.Carbonation == nil || s.Carbonation.Min != wantMin || s.Carbonation.Max != wantMax {
		t.Errorf("GetStyle(%s) carbonation = %+v, want %.1f–%.1f", slug, s.Carbonation, wantMin, wantMax)
	}
}

func assertStyleGlassware(t *testing.T, uc *usecase.Catalog, slug, wantGlass string, wantDefault bool) {
	t.Helper()

	s, err := uc.GetStyle(t.Context(), slug)
	if err != nil {
		t.Fatalf("GetStyle(%s) error = %v", slug, err)
	}

	if s.Glassware == nil || s.Glassware.Slug != wantGlass || s.Glassware.Default != wantDefault {
		t.Errorf("GetStyle(%s) glassware = %v, want %s (default=%v)", slug, s.Glassware, wantGlass, wantDefault)
	}
}

func mustGetYeast(t *testing.T, uc *usecase.Catalog, slug string) catalog.Yeast {
	t.Helper()

	y, err := uc.GetYeast(t.Context(), slug)
	if err != nil {
		t.Fatalf("GetYeast(%s) error = %v", slug, err)
	}

	return y
}
