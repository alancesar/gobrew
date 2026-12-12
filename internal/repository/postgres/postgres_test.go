package postgres_test

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/usecase"
)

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

func TestEquipmentRepository_Update(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewEquipment(postgres.NewEquipmentRepository(db))

	created, err := uc.Create(ctx, biab())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	copied, err := recipes.Create(ctx, paleDoQuintal(created))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	want := created
	want.Name = "Panela única 40 L · BIAB · Tinseth"
	want.PostBoilVolume = volume.Volume{}
	want.Efficiency = 0.75
	want.BoilTime = 90
	want.BitternessMethod = hop.TinsethMethod
	want.ElevationInMeters = 0

	if _, err := uc.Update(ctx, want); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := uc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertProfile(t, got, want)

	// The recipe keeps the values it copied; only the name, read from the
	// profile, follows it.
	r, err := recipes.Get(ctx, copied.ID)
	if err != nil {
		t.Fatalf("Get(recipe) error = %v", err)
	}

	kept := created
	kept.Name = want.Name

	assertProfile(t, r.Equipment, kept)

	missing := want
	missing.ID = -1

	if _, err := uc.Update(ctx, missing); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Update(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestEquipmentRepository_Delete(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewEquipment(postgres.NewEquipmentRepository(db))

	created, err := uc.Create(ctx, biab())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	copied, err := recipes.Create(ctx, paleDoQuintal(created))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	if err := uc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Get(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	// The recipe stays, with its values and no source profile.
	r, err := recipes.Get(ctx, copied.ID)
	if err != nil {
		t.Fatalf("Get(recipe) after Delete() error = %v", err)
	}

	kept := created
	kept.ID = 0
	kept.Name = ""

	assertProfile(t, r.Equipment, kept)

	if err := uc.Delete(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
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

	list, err := uc.List(ctx, recipe.Filter{})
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

	if !slices.IsSortedFunc(list, func(a, b recipe.Recipe) int { return int(a.Origin - b.Origin) }) {
		t.Error("List() is not ordered by origin")
	}
}

// TestRecipeRepository_ListFilter checks the search by recipe, style and
// ingredient name, and the style filter. The tests share the database, so
// the recipes carry a token of their own.
func TestRecipeRepository_ListFilter(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	batches := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})
	token := "q" + strconv.FormatInt(time.Now().UnixNano(), 36)

	named := paleDoQuintal(biab())
	named.Name = "Receita " + token + "r"
	named.Fermentables[0].Name = "Malte " + token + "f"
	named.Hops[0].Name = "Lúpulo " + token + "h"
	named.Misc[0].Name = "Sal " + token + "m"
	named.Yeast.Name = "Levedura " + token + "y"
	named.Yeast.Product = token + "p"

	percent := paleDoQuintal(biab())
	percent.Name = "Outra 100% " + token + "w"
	percent.Style = style.Style{}

	old := paleDoQuintal(biab())
	old.Name = "Velha " + token + "v"

	ids := map[string]int64{}

	for key, r := range map[string]recipe.Recipe{"named": named, "percent": percent, "old": old} {
		created, err := recipes.Create(ctx, r)
		if err != nil {
			t.Fatalf("Create(%s) error = %v", r.Name, err)
		}

		ids[key] = created.ID
	}

	// The old recipe gets a batch, so its update is a new version.
	if _, err := batches.Create(ctx, batch.Batch{RecipeID: ids["old"]}); err != nil {
		t.Fatalf("Create(batch) error = %v", err)
	}

	old.ID = ids["old"]
	old.Name = "Nova " + token + "n"

	next, err := recipes.Update(ctx, old)
	if err != nil {
		t.Fatalf("Update(old) error = %v", err)
	}

	ids["new"] = next.ID

	tests := []struct {
		name   string
		filter recipe.Filter
		want   []string
	}{
		{"no filter", recipe.Filter{}, []string{"named", "percent", "new"}},
		{"recipe name", recipe.Filter{Search: token + "r"}, []string{"named"}},
		{"ignores case and spaces", recipe.Filter{Search: "  RECEITA " + strings.ToUpper(token) + "R "}, []string{"named"}},
		{"fermentable", recipe.Filter{Search: token + "f"}, []string{"named"}},
		{"hop", recipe.Filter{Search: token + "h"}, []string{"named"}},
		{"misc", recipe.Filter{Search: token + "m"}, []string{"named"}},
		{"yeast name", recipe.Filter{Search: token + "y"}, []string{"named"}},
		{"yeast product", recipe.Filter{Search: token + "p"}, []string{"named"}},
		{"style name", recipe.Filter{Search: "american pale"}, []string{"named", "new"}},
		{"BJCP code", recipe.Filter{Search: "18b"}, []string{"named", "new"}},
		{"catalog ingredient", recipe.Filter{Search: "crystal 40"}, []string{"named", "percent", "new"}},
		{"percent sign", recipe.Filter{Search: "0% " + token + "w"}, []string{"percent"}},
		{"wildcards escaped", recipe.Filter{Search: "1_0%"}, nil},
		{"latest version only", recipe.Filter{Search: token + "v"}, nil},
		{"latest version", recipe.Filter{Search: token + "n"}, []string{"new"}},
		{"style", recipe.Filter{Style: "american-pale-ale"}, []string{"named", "new"}},
		{"style and search", recipe.Filter{Search: token + "w", Style: "american-pale-ale"}, nil},
	}

	for _, tt := range tests {
		list, err := recipes.List(ctx, tt.filter)
		if err != nil {
			t.Fatalf("%s: List(%+v) error = %v", tt.name, tt.filter, err)
		}

		for key, id := range ids {
			listed := slices.ContainsFunc(list, func(r recipe.Recipe) bool { return r.ID == id })
			if want := slices.Contains(tt.want, key); listed != want {
				t.Errorf("%s: List(%+v) lists %s = %t, want %t", tt.name, tt.filter, key, listed, want)
			}
		}
	}
}

// TestRecipeRepository_Update checks that an update replaces the recipe and
// every ingredient list.
func TestRecipeRepository_Update(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	created, err := uc.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	want := created
	want.Name = "Pale do Quintal v2"
	want.Notes = ""
	want.Style = style.Style{}
	want.Equipment.Efficiency = 0.75
	want.Fermentables = []recipe.Fermentable{created.Fermentables[1], created.Fermentables[0]}
	want.Hops = created.Hops[:1]
	want.Misc = created.Misc[1:]
	want.Yeast.Starter = volume.Volume{}

	if _, err := uc.Update(ctx, want); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got, err := uc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.Name != want.Name || got.Notes != want.Notes || got.Style.Slug != "" ||
		!same(got.Equipment.Efficiency, 0.75) {
		t.Errorf("Get() = %q %q style %q efficiency %v, want %q %q no style 0.75",
			got.Name, got.Notes, got.Style.Slug, got.Equipment.Efficiency, want.Name, want.Notes)
	}

	if got.Origin != created.ID || got.Version != 1 {
		t.Errorf("Get() origin, version = %d, %d; want %d, 1", got.Origin, got.Version, created.ID)
	}

	assertIngredients(t, got, want)
}

func TestRecipeRepository_Delete(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	created, err := uc.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := uc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Get(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	var ingredients int
	if err := db.GetContext(ctx, &ingredients, `
		SELECT (SELECT count(*) FROM recipe_fermentable WHERE recipe_id = $1)
		     + (SELECT count(*) FROM recipe_hop WHERE recipe_id = $1)
		     + (SELECT count(*) FROM recipe_yeast WHERE recipe_id = $1)`, created.ID); err != nil {
		t.Fatal(err)
	}

	if ingredients != 0 {
		t.Errorf("%d ingredient rows left after Delete(), want 0", ingredients)
	}

	if err := uc.Delete(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestRecipeRepository_errors(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc := usecase.NewRecipe(postgres.NewRecipeRepository(db))

	stored, err := uc.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	tests := []struct {
		name string
		edit func(*recipe.Recipe)
		want error
	}{
		{
			name: "unknown style",
			edit: func(r *recipe.Recipe) { r.Style = style.Style{Slug: "no-such-style"} },
			want: postgres.ErrUnknownStyle,
		},
		{
			name: "unknown fermentable",
			edit: func(r *recipe.Recipe) { r.Fermentables[0].Slug = "no-such-malt" },
			want: postgres.ErrUnknownFermentable,
		},
		{
			name: "unknown hop",
			edit: func(r *recipe.Recipe) { r.Hops[1].Slug = "no-such-hop" },
			want: postgres.ErrUnknownHop,
		},
		{
			name: "unknown yeast",
			edit: func(r *recipe.Recipe) { r.Yeast.Slug = "no-such-yeast" },
			want: postgres.ErrUnknownYeast,
		},
		{
			name: "unknown equipment profile",
			edit: func(r *recipe.Recipe) { r.Equipment.ID = 1 << 62 },
			want: postgres.ErrUnknownEquipment,
		},
	}

	for _, tt := range tests {
		r := paleDoQuintal(biab())
		r.Name = "Unknown " + tt.name
		tt.edit(&r)

		if _, err := uc.Create(ctx, r); !errors.Is(err, tt.want) || !errors.Is(err, recipe.ErrInvalidRecipe) {
			t.Errorf("Create(%s) error = %v, want %v and %v", tt.name, err, tt.want, recipe.ErrInvalidRecipe)
		}

		r.ID = stored.ID
		if _, err := uc.Update(ctx, r); !errors.Is(err, tt.want) || !errors.Is(err, recipe.ErrInvalidRecipe) {
			t.Errorf("Update(%s) error = %v, want %v and %v", tt.name, err, tt.want, recipe.ErrInvalidRecipe)
		}
	}

	// The failed creates stored nothing, and the failed updates left the
	// recipe as it was.
	var count int
	if err := db.GetContext(ctx, &count, "SELECT count(*) FROM recipe WHERE name LIKE 'Unknown %'"); err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Errorf("%d recipes stored by failed creates, want 0", count)
	}

	got, err := uc.Get(ctx, stored.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.Name != stored.Name {
		t.Errorf("Get() after failed updates = %q, want %q", got.Name, stored.Name)
	}

	assertIngredients(t, got, stored)

	if _, err := uc.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	missing := stored
	missing.ID = -1

	if _, err := uc.Update(ctx, missing); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Update(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestBatchRepository(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	uc := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})

	rec, err := recipes.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	planned, err := uc.Create(ctx, batch.Batch{RecipeID: rec.ID, PlannedOn: date(2026, time.December, 14)})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	done, err := uc.Create(ctx, batch.Batch{
		RecipeID:    rec.ID,
		BrewedOn:    date(2026, time.November, 28),
		PackagedOn:  date(2026, time.December, 12),
		CompletedOn: date(2027, time.January, 2),
		Notes:       "Dry hop no D5.",

		IngredientsBought: true,
		StarterReady:      true,
		EstimatedCost:     18640,
		WortCorrection:    1.04,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if planned.Number != 1 || done.Number != 2 {
		t.Errorf("Create() numbers = %d, %d; want 1, 2", planned.Number, done.Number)
	}

	for _, want := range []batch.Batch{planned, done} {
		got, err := uc.Get(ctx, want.ID)
		if err != nil {
			t.Fatalf("Get(%d) error = %v", want.ID, err)
		}

		assertBatch(t, got, want)
	}

	if _, err := uc.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.Create(ctx, batch.Batch{RecipeID: 1 << 62}); !errors.Is(err, postgres.ErrUnknownRecipe) || !errors.Is(err, batch.ErrInvalidBatch) {
		t.Errorf("Create(unknown recipe) error = %v, want %v and %v", err, postgres.ErrUnknownRecipe, batch.ErrInvalidBatch)
	}
}

func TestBatchRepository_List(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	uc := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})

	rec, err := recipes.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	for range 2 {
		if _, err := uc.Create(ctx, batch.Batch{RecipeID: rec.ID}); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	byRecipe, err := uc.ListByRecipe(ctx, rec.ID)
	if err != nil {
		t.Fatalf("ListByRecipe() error = %v", err)
	}

	if len(byRecipe) != 2 || byRecipe[0].Number != 1 || byRecipe[1].Number != 2 {
		t.Fatalf("ListByRecipe() = %+v, want #1 and #2", byRecipe)
	}

	list, err := uc.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if !slices.ContainsFunc(list, func(b batch.Batch) bool { return b.ID == byRecipe[1].ID }) {
		t.Errorf("List() has no batch %d", byRecipe[1].ID)
	}

	if !slices.IsSortedFunc(list, func(a, b batch.Batch) int { return int(a.ID - b.ID) }) {
		t.Error("List() is not ordered by ID")
	}
}

func TestBatchRepository_Update(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	uc := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})

	rec, err := recipes.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	created, err := uc.Create(ctx, batch.Batch{RecipeID: rec.ID, PlannedOn: date(2026, time.December, 14)})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	brewed := created
	brewed.PlannedOn = time.Time{}
	brewed.BrewedOn = date(2026, time.December, 15)
	brewed.Notes = "Brassado um dia depois."
	brewed.IngredientsBought = true
	brewed.EstimatedCost = 18640

	got, err := uc.Update(ctx, brewed)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	assertBatch(t, got, brewed)

	if err := uc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Update(ctx, brewed); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Update() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.Delete(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestRecipeRepository_DeleteWithBatches(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	uc := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})

	rec, err := recipes.Create(ctx, paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	b, err := uc.Create(ctx, batch.Batch{RecipeID: rec.ID})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := recipes.Delete(ctx, rec.ID); !errors.Is(err, usecase.ErrInUse) {
		t.Errorf("Delete(recipe with a batch) error = %v, want %v", err, usecase.ErrInUse)
	}

	if err := uc.Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if err := recipes.Delete(ctx, rec.ID); err != nil {
		t.Errorf("Delete(recipe without batches) error = %v", err)
	}
}

func TestRecipeRepository_Versions(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	repository := postgres.NewRecipeRepository(db)
	recipes := usecase.NewRecipe(repository)
	batches := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})
	first, b := usedRecipe(t, recipes, batches)

	changed := first
	changed.Name = "Pale do Quintal v2"
	changed.Hops = first.Hops[:1]

	if err := repository.Update(ctx, changed); !errors.Is(err, usecase.ErrInUse) {
		t.Errorf("repository Update(recipe with a batch) error = %v, want %v", err, usecase.ErrInUse)
	}

	second, err := recipes.Update(ctx, changed)
	if err != nil {
		t.Fatalf("Update(recipe with a batch) error = %v", err)
	}

	if second.ID == first.ID || second.Origin != first.ID || second.Version != 2 || second.Name != changed.Name {
		t.Errorf("Update() = ID %d, origin %d, version %d, %q; want a new ID, origin %d, version 2, %q",
			second.ID, second.Origin, second.Version, second.Name, first.ID, changed.Name)
	}

	assertIngredients(t, second, changed)

	got, err := recipes.Get(ctx, first.ID)
	if err != nil {
		t.Fatalf("Get(version 1) error = %v", err)
	}

	if got.Name != first.Name || got.Version != 1 {
		t.Errorf("Get(version 1) = %q version %d, want %q version 1", got.Name, got.Version, first.Name)
	}

	assertIngredients(t, got, first)

	if got, _ := batches.Get(ctx, b.ID); got.RecipeID != first.ID {
		t.Errorf("batch recipe = %d, want version 1 (%d)", got.RecipeID, first.ID)
	}

	if _, _, err := repository.CreateVersion(ctx, recipe.Recipe{ID: -1}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateVersion(ID -1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestRecipeRepository_ListVersions(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipes := usecase.NewRecipe(postgres.NewRecipeRepository(db))
	batches := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})
	first, b := usedRecipe(t, recipes, batches)

	// Both updates start from version 1: the second one becomes version 3.
	ids := []int64{first.ID}

	for range 2 {
		next, err := recipes.Update(ctx, first)
		if err != nil {
			t.Fatalf("Update(recipe with a batch) error = %v", err)
		}

		ids = append(ids, next.ID)
	}

	list, err := recipes.List(ctx, recipe.Filter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	var listed []int64

	for _, r := range list {
		if slices.Contains(ids, r.ID) {
			listed = append(listed, r.ID)
		}
	}

	if !slices.Equal(listed, ids[2:]) {
		t.Errorf("List() has versions %v of %v, want only the last", listed, ids)
	}

	versions, err := recipes.ListVersions(ctx, ids[1])
	if err != nil {
		t.Fatalf("ListVersions() error = %v", err)
	}

	got := make([]int64, len(versions))
	for i, v := range versions {
		got[i] = v.ID
	}

	if !slices.Equal(got, ids) {
		t.Errorf("ListVersions() IDs = %v, want %v", got, ids)
	}

	if _, err := recipes.ListVersions(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("ListVersions(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := batches.Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch) error = %v", err)
	}

	if err := recipes.Delete(ctx, first.ID); !errors.Is(err, usecase.ErrInUse) {
		t.Errorf("Delete(version 1 with later versions) error = %v, want %v", err, usecase.ErrInUse)
	}

	if err := recipes.Delete(ctx, ids[2]); err != nil {
		t.Errorf("Delete(version 3) error = %v", err)
	}
}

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
		Category: fermentable.GrainCategory,
		Quantity: mass.NewInKilogram(kg),
		Color:    color.NewInLovibond(lovibond),
		PPG:      ppg,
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
// or country, a hop without country, a dry hop and a yeast starter. The
// sugar and the first Cascade are custom; the other ingredients come from
// the catalog.
func paleDoQuintal(profile equipment.Profile) recipe.Recipe {
	sugar := malt("Açúcar invertido", "", "", 0.3, 1, 46)
	sugar.Category = fermentable.SugarCategory
	sugar.LateAddition = true

	pale := malt("Pale Ale", "Crisp", "GBR", 4.5, 3, 37)
	pale.Slug = "crisp-pale-ale"

	crystal := malt("Crystal 40", "Briess", "USA", 0.4, 40, 34)
	crystal.Slug = "briess-caramel-malt-40l"

	magnum := addition("Magnum", "DEU", 20, 0.12, hop.BoilApplication, 60)
	magnum.Slug = "magnum"

	dryHop := addition("Cascade", "USA", 50, 0.055, hop.DryHoppingApplication, 4)
	dryHop.Slug = "cascade"

	return recipe.Recipe{
		Name:         "Pale do Quintal",
		Style:        style.Style{Slug: "american-pale-ale"},
		Equipment:    profile,
		Fermentables: []recipe.Fermentable{pale, crystal, sugar},
		Hops: []recipe.Hop{
			magnum,
			addition("Cascade", "", 30, 0.055, hop.BoilApplication, 5),
			dryHop,
		},
		Misc: []recipe.Misc{
			{Name: "Gypsum", Type: recipe.WaterAgentMisc, Use: recipe.MashMisc, Amount: 5.5, Unit: recipe.GramMisc, Time: 60},
			{Name: "Whirlfloc", Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc, Time: 15,
				Notes: "Meia pastilha basta"},
		},
		Yeast: recipe.Yeast{
			Slug:         "fermentis-safale-american-ale-us-05",
			Name:         "Safale American Ale",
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

	if !reflect.DeepEqual(got.Misc, want.Misc) {
		t.Errorf("misc = %+v, want %+v", got.Misc, want.Misc)
	}

	if !reflect.DeepEqual(got.Yeast, want.Yeast) {
		t.Errorf("yeast = %+v, want %+v", got.Yeast, want.Yeast)
	}
}

// usedRecipe stores a recipe and a batch of it.
func usedRecipe(t *testing.T, recipes *usecase.Recipe, batches *usecase.Batch) (recipe.Recipe, batch.Batch) {
	t.Helper()

	rec, err := recipes.Create(t.Context(), paleDoQuintal(biab()))
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	b, err := batches.Create(t.Context(), batch.Batch{RecipeID: rec.ID})
	if err != nil {
		t.Fatalf("Create(batch) error = %v", err)
	}

	return rec, b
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

func assertBatch(t *testing.T, got, want batch.Batch) {
	t.Helper()

	if got.ID != want.ID || got.RecipeID != want.RecipeID || got.Number != want.Number ||
		!got.PlannedOn.Equal(want.PlannedOn) || !got.BrewedOn.Equal(want.BrewedOn) ||
		!got.PackagedOn.Equal(want.PackagedOn) || !got.CompletedOn.Equal(want.CompletedOn) ||
		got.Notes != want.Notes || got.IngredientsBought != want.IngredientsBought ||
		got.StarterReady != want.StarterReady || got.EstimatedCost != want.EstimatedCost ||
		got.WortCorrection != want.WortCorrection {
		t.Errorf("batch = %+v, want %+v", got, want)
	}
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
