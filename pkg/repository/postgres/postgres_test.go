package postgres_test

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/repository/postgres"
	"gobrew/pkg/usecase"
)

// open connects to DATABASE_URL (make db-up). It skips the test when
// DATABASE_URL is not set. Tests only add rows and look up the ones they
// added, so they run in parallel and leave existing data alone.
func open(t *testing.T) *sqlx.DB {
	t.Helper()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; run make db-up and make test-integration")
	}

	db, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}

func biab() equipment.Profile {
	return equipment.Profile{
		Name:              "Panela única 40 L · BIAB",
		BatchSize:         volume.NewInLiter(23),
		PreBoilVolume:     volume.NewInLiter(28),
		PostBoilVolume:    volume.NewInLiter(24.5),
		Efficiency:        0.72,
		BoilTime:          60,
		BitternessMethod:  hop.GaretzMethod,
		ElevationInMeters: 760,
	}
}

func malt(name, maltster, country string, kg, lovibond, ppg float64) recipe.Fermentable {
	return recipe.Fermentable{
		Name:     name,
		Maltster: maltster,
		Country:  country,
		Quantity: mass.NewInKilogram(kg),
		Color:    color.NewInLovibond(lovibond),
		PPG:      ppg,
		Mashed:   true,
	}
}

func addition(name, country string, grams, alpha float64, app hop.ApplicationType, duration int) recipe.Hop {
	return recipe.Hop{
		Name:        name,
		Country:     country,
		Quantity:    mass.NewInGram(grams),
		AlphaAcids:  alpha,
		Form:        hop.PelletHopForm,
		Application: hop.Application{Type: app, Duration: duration},
	}
}

// paleDoQuintal covers the optional values: a late sugar without maltster
// or country, a hop without country, a dry hop and a yeast starter.
func paleDoQuintal(profile equipment.Profile) recipe.Recipe {
	sugar := malt("Açúcar invertido", "", "", 0.3, 1, 46)
	sugar.Mashed = false
	sugar.LateAddition = true

	return recipe.Recipe{
		Name:      "Pale do Quintal",
		Style:     style.Style{Slug: "american-pale-ale"},
		Equipment: profile,
		Fermentables: []recipe.Fermentable{
			malt("Pale Ale", "Crisp", "GBR", 4.5, 3, 37),
			malt("Crystal 40", "Briess", "USA", 0.4, 40, 34),
			sugar,
		},
		Hops: []recipe.Hop{
			addition("Magnum", "DEU", 20, 0.12, hop.BoilApplication, 60),
			addition("Cascade", "", 30, 0.055, hop.BoilApplication, 5),
			addition("Cascade", "USA", 50, 0.055, hop.DryHoppingApplication, 4),
		},
		Yeast: recipe.Yeast{
			Name:         "SafAle American Ale",
			Laboratory:   "Fermentis",
			Product:      "US-05",
			Quantity:     mass.NewInGram(23),
			Starter:      volume.NewInLiter(1.5),
			Form:         yeast.DryForm,
			Attenuation:  yeast.AttenuationRange{Min: 0.78, Max: 0.82},
			Temperature:  yeast.TemperatureRange{Min: temperature.NewInCelsius(18), Max: temperature.NewInCelsius(22)},
			Flocculation: yeast.MediumFlocculation,
		},
		Notes: "Dry hop no D5.",
	}
}

func TestEquipmentRepository(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewEquipment(postgres.NewEquipmentRepository(db))

	withPostBoil, err := uc.Create(ctx, biab())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	p := biab()
	p.PostBoilVolume = volume.Volume{}

	withoutPostBoil, err := uc.Create(ctx, p)
	if err != nil {
		t.Fatalf("Create(no post-boil volume) error = %v", err)
	}

	got, err := uc.Get(ctx, withPostBoil.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertProfile(t, got, withPostBoil)

	list, err := uc.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, want := range []equipment.Profile{withPostBoil, withoutPostBoil} {
		i := slices.IndexFunc(list, func(p equipment.Profile) bool { return p.ID == want.ID })
		if i < 0 {
			t.Fatalf("List() has no profile %d", want.ID)
		}

		assertProfile(t, list[i], want)
	}

	if !slices.IsSortedFunc(list, func(a, b equipment.Profile) int { return int(a.ID - b.ID) }) {
		t.Error("List() is not ordered by ID")
	}

	if _, err := uc.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

// TestRecipeRepository_Get checks the round trip of a recipe with a style
// and a source profile, down to its statistics.
func TestRecipeRepository_Get(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()

	profile, err := usecase.NewEquipment(postgres.NewEquipmentRepository(db)).Create(ctx, biab())
	if err != nil {
		t.Fatal(err)
	}

	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	want := paleDoQuintal(profile)

	created, err := uc.Create(ctx, want)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := uc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.ID != created.ID || got.Name != want.Name || got.Notes != want.Notes {
		t.Errorf("Get() = %d %q %q, want %d %q %q", got.ID, got.Name, got.Notes, created.ID, want.Name, want.Notes)
	}

	assertProfile(t, got.Equipment, profile)
	assertStyle(t, got.Style)
	assertIngredients(t, got, want)

	// The stored recipe gives the statistics of the original one, checked
	// against the style ranges read from the catalog.
	want.Style = got.Style
	assertStats(t, got, want)
}

func TestRecipeRepository_List(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	withStyle := paleDoQuintal(biab())

	noStyle := paleDoQuintal(biab())
	noStyle.Name = "Sem estilo"
	noStyle.Style = style.Style{}

	var ids []int64

	for _, r := range []recipe.Recipe{withStyle, noStyle} {
		created, err := uc.Create(ctx, r)
		if err != nil {
			t.Fatalf("Create(%s) error = %v", r.Name, err)
		}

		ids = append(ids, created.ID)
	}

	list, err := uc.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for i, want := range []recipe.Recipe{withStyle, noStyle} {
		j := slices.IndexFunc(list, func(r recipe.Recipe) bool { return r.ID == ids[i] })
		if j < 0 {
			t.Fatalf("List() has no recipe %d", ids[i])
		}

		got := list[j]
		assertIngredients(t, got, want)

		if got.Equipment.ID != 0 || got.Equipment.Name != "" {
			t.Errorf("%s: profile %d %q, want none", want.Name, got.Equipment.ID, got.Equipment.Name)
		}

		if got.Style.Slug != want.Style.Slug {
			t.Errorf("%s: style %q, want %q", want.Name, got.Style.Slug, want.Style.Slug)
		}
	}

	if !slices.IsSortedFunc(list, func(a, b recipe.Recipe) int { return int(a.ID - b.ID) }) {
		t.Error("List() is not ordered by ID")
	}
}

func TestRecipeRepository_errors(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	unknown := paleDoQuintal(biab())
	unknown.Style = style.Style{Slug: "no-such-style"}

	if _, err := uc.Create(ctx, unknown); !errors.Is(err, postgres.ErrUnknownStyle) {
		t.Errorf("Create(unknown style) error = %v, want %v", err, postgres.ErrUnknownStyle)
	}

	if _, err := uc.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func assertProfile(t *testing.T, got, want equipment.Profile) {
	t.Helper()

	if got.ID != want.ID || got.Name != want.Name || got.BoilTime != want.BoilTime ||
		got.BitternessMethod != want.BitternessMethod ||
		!same(got.BatchSize.InLiters(), want.BatchSize.InLiters()) ||
		!same(got.PreBoilVolume.InLiters(), want.PreBoilVolume.InLiters()) ||
		!same(got.PostBoilVolume.InLiters(), want.PostBoilVolume.InLiters()) ||
		!same(got.Efficiency, want.Efficiency) ||
		!same(got.ElevationInMeters, want.ElevationInMeters) {
		t.Errorf("profile = %+v, want %+v", got, want)
	}
}

func assertStyle(t *testing.T, got style.Style) {
	t.Helper()

	if got.Slug != "american-pale-ale" || got.ID != "18B" || got.Name != "American Pale Ale" || got.Category == "" {
		t.Errorf("style = %q %q %q %q, want american-pale-ale 18B, American Pale Ale and its category",
			got.Slug, got.ID, got.Name, got.Category)
	}

	if got.OG == nil || got.FG == nil || got.Bitterness == nil || got.Color == nil || got.AlcoholByVolume == nil {
		t.Fatalf("style ranges = %+v, want all set", got)
	}

	if !same(got.OG.Min.InSG(), 1.045) || !same(got.Bitterness.Max, 50) {
		t.Errorf("style OG min %v, IBU max %v; want 1.045, 50", got.OG.Min.InSG(), got.Bitterness.Max)
	}
}

func assertStats(t *testing.T, got, want recipe.Recipe) {
	t.Helper()

	wantStats, err := want.Stats()
	if err != nil {
		t.Fatal(err)
	}

	gotStats, err := got.Stats()
	if err != nil {
		t.Fatalf("Stats() of the stored recipe: %v", err)
	}

	if !same(gotStats.Gravity.Original.InSG(), wantStats.Gravity.Original.InSG()) ||
		!same(gotStats.Bitterness.Total(), wantStats.Bitterness.Total()) ||
		!same(gotStats.Color.InSRM(), wantStats.Color.InSRM()) ||
		gotStats.Style != wantStats.Style {
		t.Errorf("Stats() = %+v, want %+v", gotStats, wantStats)
	}
}

// assertIngredients compares the ingredients, rounded as the columns store
// them.
func assertIngredients(t *testing.T, got, want recipe.Recipe) {
	t.Helper()

	got, want = stored(got), stored(want)

	if !reflect.DeepEqual(got.Fermentables, want.Fermentables) {
		t.Errorf("fermentables = %+v, want %+v", got.Fermentables, want.Fermentables)
	}

	if !reflect.DeepEqual(got.Hops, want.Hops) {
		t.Errorf("hops = %+v, want %+v", got.Hops, want.Hops)
	}

	if !reflect.DeepEqual(got.Yeast, want.Yeast) {
		t.Errorf("yeast = %+v, want %+v", got.Yeast, want.Yeast)
	}
}

// stored returns the ingredients of r in grams, liters and °C, rounded to
// the scale of their columns.
func stored(r recipe.Recipe) recipe.Recipe {
	r.Fermentables = slices.Clone(r.Fermentables)
	for i, f := range r.Fermentables {
		f.Quantity = mass.NewInGram(numeric.Round(f.Quantity.InGrams(), 2))
		f.Color = color.NewInLovibond(numeric.Round(f.Color.InLovibond(), 1))
		r.Fermentables[i] = f
	}

	r.Hops = slices.Clone(r.Hops)
	for i, h := range r.Hops {
		h.Quantity = mass.NewInGram(numeric.Round(h.Quantity.InGrams(), 2))
		r.Hops[i] = h
	}

	y := &r.Yeast
	y.Quantity = mass.NewInGram(numeric.Round(y.Quantity.InGrams(), 2))
	y.Starter = volume.NewInLiter(numeric.Round(y.Starter.InLiters(), 3))
	y.Temperature.Min = temperature.NewInCelsius(numeric.Round(y.Temperature.Min.InCelsius(), 1))
	y.Temperature.Max = temperature.NewInCelsius(numeric.Round(y.Temperature.Max.InCelsius(), 1))

	return r
}

func same(a, b float64) bool {
	return numeric.Compare(a, b, 6)
}
