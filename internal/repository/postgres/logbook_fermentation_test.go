package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/usecase"
)

func TestLogbookRepository_Events(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, rec, b := logbookOf(t)
	_, _, other := logbookOf(t)

	dryHopIndex := slices.IndexFunc(rec.Hops, func(h recipe.Hop) bool {
		return h.Application.Type == hop.DryHoppingApplication
	})

	// Added out of order: the cold crash, a dry hop, then the pitch at 0 °C.
	coldCrash := batch.Event{
		Kind: batch.ColdCrashEvent, StartDay: 11, EndDay: 13, Description: "2 °C por 3 dias",
		Temperature: new(temperature.NewInCelsius(2)),
	}
	dryHop := batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: &dryHopIndex}
	pitch := batch.Event{
		Kind: batch.PitchEvent, StartedAt: brewTime(13, 55), EndedAt: brewTime(13, 55),
		Temperature: new(temperature.NewInCelsius(0)), Quantity: mass.NewInGram(23), Generation: 1, Hydrated: true,
	}

	for _, e := range []*batch.Event{&coldCrash, &dryHop, &pitch} {
		stored, err := uc.AddEvent(ctx, b.ID, *e)
		if err != nil {
			t.Fatalf("AddEvent(%s) error = %v", e.Kind, err)
		}

		*e = stored
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.Events) != 3 {
		t.Fatalf("Get().Events has %d, want 3", len(got.Events))
	}

	assertEvent(t, got.Events[0], pitch)
	assertEvent(t, got.Events[1], dryHop)
	assertEvent(t, got.Events[2], coldCrash)

	// A second pitch breaks the unique index, past the use case.
	repository := postgres.NewLogbookRepository(db)
	if _, err := repository.CreateEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent}); err == nil {
		t.Error("CreateEvent(second pitch) error = nil, want a unique violation")
	}

	dryHop.StartedAt = brewTime(9, 0).AddDate(0, 0, 7)
	if err := uc.UpdateEvent(ctx, b.ID, dryHop); err != nil {
		t.Fatalf("UpdateEvent() error = %v", err)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || !got.Events[1].StartedAt.Equal(dryHop.StartedAt) {
		t.Errorf("Get() after UpdateEvent = %+v, %v; want the dry hop started", got.Events, err)
	}

	if err := uc.UpdateEvent(ctx, other.ID, dryHop); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, other.ID, pitch.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); err != nil {
		t.Errorf("DeleteEvent() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with events) error = %v", err)
	}
}

func TestLogbookRepository_Maturation(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	if got := getLog(t, uc, b.ID); got.Maturation != nil {
		t.Fatalf("empty log Maturation = %+v, want nil", got.Maturation)
	}

	started := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	barrel := batch.Maturation{
		Vessel:      batch.BarrelVessel,
		Barrel:      "Carvalho americano · 2º uso bourbon",
		StartedOn:   started,
		Days:        60,
		Temperature: new(temperature.NewInCelsius(0)),
		Notes:       "Trasfega fechada com CO₂.",
	}

	if err := uc.SaveMaturation(ctx, b.ID, barrel); err != nil {
		t.Fatalf("SaveMaturation(barrel) error = %v", err)
	}

	got := getLog(t, uc, b.ID)
	if got.Maturation == nil {
		t.Fatal("Get().Maturation = nil, want barrel maturation")
	}

	assertMaturation(t, *got.Maturation, barrel)

	// Replacing with an ended secondary maturation clears barrel and updates fields.
	ended := batch.Date(time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC))
	secondary := batch.Maturation{
		Vessel:    batch.SecondaryVessel,
		StartedOn: started,
		EndedOn:   ended,
		Notes:     "Finalizada.",
	}

	if err := uc.SaveMaturation(ctx, b.ID, secondary); err != nil {
		t.Fatalf("SaveMaturation(secondary) error = %v", err)
	}

	got = getLog(t, uc, b.ID)
	if got.Maturation == nil {
		t.Fatal("Get().Maturation = nil, want secondary maturation")
	}

	assertMaturation(t, *got.Maturation, secondary)

	if err := uc.DeleteMaturation(ctx, b.ID); err != nil {
		t.Fatalf("DeleteMaturation() error = %v", err)
	}

	if got := getLog(t, uc, b.ID); got.Maturation != nil {
		t.Errorf("Get().Maturation after delete = %+v, want nil", got.Maturation)
	}

	if err := uc.DeleteMaturation(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMaturation(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	// Re-save and verify cascade on batch deletion.
	if err := uc.SaveMaturation(ctx, b.ID, barrel); err != nil {
		t.Fatalf("SaveMaturation(re-save) error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with maturation) error = %v", err)
	}
}

func TestLogbookRepository_MaturationAdditions(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	recipeRepository := postgres.NewRecipeRepository(db)
	batchRepository := postgres.NewBatchRepository(db)
	uc := usecase.NewLogbook(postgres.NewLogbookRepository(db), batchRepository, recipeRepository, noPhotos{})

	r := paleDoQuintal(biab())
	r.Misc = append(r.Misc, recipe.Misc{
		Name: "Baunilha", Type: recipe.FlavorMisc, Use: recipe.SecondaryMisc,
		Amount: 2, Unit: recipe.ItemMisc, Time: 14,
	})
	secondaryIdx := len(r.Misc) - 1

	storedRecipe, err := usecase.NewRecipe(recipeRepository).Create(ctx, r)
	if err != nil {
		t.Fatalf("Create(recipe) error = %v", err)
	}

	b, err := usecase.NewBatch(batchRepository, noPhotos{}).Create(ctx, batch.Batch{RecipeID: storedRecipe.ID})
	if err != nil {
		t.Fatalf("Create(batch) error = %v", err)
	}

	_, _, other := logbookOf(t)

	// Added out of order: ad-hoc coffee on D18, then linked vanilla on D15.
	coffee := batch.MaturationAddition{
		Name:    "Café cold brew",
		Amount:  250,
		Unit:    recipe.MilliliterMisc,
		AddedAt: brewTime(9, 0).AddDate(0, 0, 18),
		Notes:   "Torra média.",
	}
	vanilla := batch.MaturationAddition{
		Misc:    &secondaryIdx,
		AddedAt: brewTime(9, 0).AddDate(0, 0, 15),
	}

	coffee, err = uc.AddMaturationAddition(ctx, b.ID, coffee)
	if err != nil {
		t.Fatalf("AddMaturationAddition(coffee) error = %v", err)
	}

	vanilla, err = uc.AddMaturationAddition(ctx, b.ID, vanilla)
	if err != nil {
		t.Fatalf("AddMaturationAddition(vanilla) error = %v", err)
	}

	got := getLog(t, uc, b.ID)
	if len(got.MaturationAdditions) != 2 {
		t.Fatalf("Get().MaturationAdditions has %d, want 2", len(got.MaturationAdditions))
	}

	// Ordered by added_at: vanilla (D15) then coffee (D18).
	assertMaturationAddition(t, got.MaturationAdditions[0], vanilla)
	assertMaturationAddition(t, got.MaturationAdditions[1], coffee)

	vanilla.RemovedAt = brewTime(9, 0).AddDate(0, 0, 22)
	vanilla.Notes = "Aroma no ponto."
	if err := uc.UpdateMaturationAddition(ctx, b.ID, vanilla); err != nil {
		t.Fatalf("UpdateMaturationAddition() error = %v", err)
	}

	got = getLog(t, uc, b.ID)
	assertMaturationAddition(t, got.MaturationAdditions[0], vanilla)

	if err := uc.UpdateMaturationAddition(ctx, other.ID, coffee); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMaturationAddition(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMaturationAddition(ctx, other.ID, coffee.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMaturationAddition(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMaturationAddition(ctx, b.ID, coffee.ID); err != nil {
		t.Fatalf("DeleteMaturationAddition() error = %v", err)
	}

	if err := usecase.NewBatch(batchRepository, noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with maturation additions) error = %v", err)
	}
}

func assertEvent(t *testing.T, got, want batch.Event) {
	t.Helper()

	if got.ID != want.ID || got.Kind != want.Kind || got.StartDay != want.StartDay || got.EndDay != want.EndDay ||
		!got.StartedAt.Equal(want.StartedAt) || !got.EndedAt.Equal(want.EndedAt) ||
		got.Description != want.Description ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.Hop, want.Hop, func(i int) float64 { return float64(i) }) ||
		!same(got.Quantity.InGrams(), want.Quantity.InGrams()) ||
		got.Generation != want.Generation || got.Hydrated != want.Hydrated {
		t.Errorf("event = %+v, want %+v", got, want)
	}
}

func assertMaturation(t *testing.T, got, want batch.Maturation) {
	t.Helper()

	if got.Vessel != want.Vessel || got.Barrel != want.Barrel ||
		!got.StartedOn.Equal(want.StartedOn) || got.Days != want.Days ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!got.EndedOn.Equal(want.EndedOn) || got.Notes != want.Notes {
		t.Errorf("maturation = %+v, want %+v", got, want)
	}
}

func assertMaturationAddition(t *testing.T, got, want batch.MaturationAddition) {
	t.Helper()

	if got.ID != want.ID ||
		!sameValue(got.Misc, want.Misc, func(i int) float64 { return float64(i) }) ||
		got.Name != want.Name || !same(got.Amount, want.Amount) || got.Unit != want.Unit ||
		!got.AddedAt.Equal(want.AddedAt) || !got.RemovedAt.Equal(want.RemovedAt) ||
		got.Notes != want.Notes {
		t.Errorf("maturation addition = %+v, want %+v", got, want)
	}
}
