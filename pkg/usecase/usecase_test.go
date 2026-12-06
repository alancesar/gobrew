package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/usecase"
)

type (
	// memory is an in-memory repository; id reads the ID of a value.
	memory[T any] struct {
		items map[int64]T
		next  int64
		id    func(T) int64
	}

	// batches is an in-memory batch repository that numbers the batches of
	// each recipe.
	batches struct {
		memory[batch.Batch]
	}
)

func newMemory[T any](id func(T) int64) *memory[T] {
	return &memory[T]{items: map[int64]T{}, id: id}
}

func (m *memory[T]) Create(_ context.Context, item T) (int64, error) {
	m.next++
	m.items[m.next] = item

	return m.next, nil
}

func (m *memory[T]) Get(_ context.Context, id int64) (T, error) {
	item, ok := m.items[id]
	if !ok {
		return item, fmt.Errorf("id %d: %w", id, usecase.ErrNotFound)
	}

	return item, nil
}

func (m *memory[T]) List(context.Context) ([]T, error) {
	items := make([]T, 0, len(m.items))
	for _, id := range slices.Sorted(maps.Keys(m.items)) {
		items = append(items, m.items[id])
	}

	return items, nil
}

func (m *memory[T]) Update(_ context.Context, item T) error {
	id := m.id(item)
	if _, ok := m.items[id]; !ok {
		return fmt.Errorf("id %d: %w", id, usecase.ErrNotFound)
	}

	m.items[id] = item

	return nil
}

func (m *memory[T]) Delete(_ context.Context, id int64) error {
	if _, ok := m.items[id]; !ok {
		return fmt.Errorf("id %d: %w", id, usecase.ErrNotFound)
	}

	delete(m.items, id)

	return nil
}

func (m *batches) Create(ctx context.Context, b batch.Batch) (int64, int, error) {
	number := 1

	for _, stored := range m.items {
		if stored.RecipeID == b.RecipeID {
			number = max(number, stored.Number+1)
		}
	}

	b.Number = number

	id, err := m.memory.Create(ctx, b)
	if err != nil {
		return 0, 0, err
	}

	b.ID = id
	m.items[id] = b

	return id, number, nil
}

func (m *batches) ListByRecipe(ctx context.Context, recipeID int64) ([]batch.Batch, error) {
	all, err := m.List(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(all, func(b batch.Batch) bool { return b.RecipeID != recipeID }), nil
}

func (m *batches) Update(ctx context.Context, b batch.Batch) error {
	stored, err := m.Get(ctx, b.ID)
	if err != nil {
		return err
	}

	b.RecipeID, b.Number = stored.RecipeID, stored.Number

	return m.memory.Update(ctx, b)
}

func TestEquipment(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := newMemory(func(p equipment.Profile) int64 { return p.ID })
	uc := usecase.NewEquipment(repository)

	created, err := uc.Create(ctx, biab())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID != 1 {
		t.Errorf("Create() ID = %d, want 1", created.ID)
	}

	invalid := biab()
	invalid.Efficiency = 0

	if _, err := uc.Create(ctx, invalid); !errors.Is(err, equipment.ErrInvalidProfile) {
		t.Errorf("Create(invalid) error = %v, want %v", err, equipment.ErrInvalidProfile)
	}

	if len(repository.items) != 1 {
		t.Errorf("repository has %d profiles, want 1: an invalid one was stored", len(repository.items))
	}

	if got, err := uc.Get(ctx, 1); err != nil || got.Name != biab().Name {
		t.Errorf("Get(1) = %q, %v; want %q, nil", got.Name, err, biab().Name)
	}

	if _, err := uc.Get(ctx, 2); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(2) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if list, err := uc.List(ctx); err != nil || len(list) != 1 {
		t.Errorf("List() = %d profiles, %v; want 1, nil", len(list), err)
	}
}

func TestEquipment_UpdateDelete(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := newMemory(func(p equipment.Profile) int64 { return p.ID })
	uc := usecase.NewEquipment(repository)

	created, err := uc.Create(ctx, biab())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	changed := created
	changed.Name = "Panela única 40 L · BIAB · 75%"
	changed.Efficiency = 0.75

	if _, err := uc.Update(ctx, changed); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got, _ := uc.Get(ctx, created.ID); got.Name != changed.Name {
		t.Errorf("Get() after Update() = %q, want %q", got.Name, changed.Name)
	}

	invalid := changed
	invalid.Efficiency = 0

	if _, err := uc.Update(ctx, invalid); !errors.Is(err, equipment.ErrInvalidProfile) {
		t.Errorf("Update(invalid) error = %v, want %v", err, equipment.ErrInvalidProfile)
	}

	if got, _ := uc.Get(ctx, created.ID); got.Efficiency != changed.Efficiency {
		t.Errorf("Get() after Update(invalid) efficiency = %v, want %v: an invalid profile was stored",
			got.Efficiency, changed.Efficiency)
	}

	for _, id := range []int64{0, 99} {
		p := changed
		p.ID = id

		if _, err := uc.Update(ctx, p); !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("Update(ID %d) error = %v, want %v", id, err, usecase.ErrNotFound)
		}
	}

	if err := uc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Get(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.Delete(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestRecipe(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := newMemory(func(r recipe.Recipe) int64 { return r.ID })
	uc := usecase.NewRecipe(repository)

	created, err := uc.Create(ctx, smash())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID != 1 {
		t.Errorf("Create() ID = %d, want 1", created.ID)
	}

	tests := []struct {
		name string
		edit func(*recipe.Recipe)
	}{
		{name: "invalid recipe", edit: func(r *recipe.Recipe) { r.Name = "" }},
		{name: "style without a slug", edit: func(r *recipe.Recipe) { r.Style = style.Style{ID: "18B", Name: "American Pale Ale"} }},
	}

	for _, tt := range tests {
		r := smash()
		tt.edit(&r)

		if _, err := uc.Create(ctx, r); !errors.Is(err, recipe.ErrInvalidRecipe) {
			t.Errorf("Create(%s) error = %v, want %v", tt.name, err, recipe.ErrInvalidRecipe)
		}
	}

	if len(repository.items) != 1 {
		t.Errorf("repository has %d recipes, want 1: an invalid one was stored", len(repository.items))
	}

	if got, err := uc.Get(ctx, 1); err != nil || got.Name != "SMaSH" {
		t.Errorf("Get(1) = %q, %v; want SMaSH, nil", got.Name, err)
	}

	if _, err := uc.Get(ctx, 2); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(2) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if list, err := uc.List(ctx); err != nil || len(list) != 1 {
		t.Errorf("List() = %d recipes, %v; want 1, nil", len(list), err)
	}
}

func TestRecipe_UpdateDelete(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := newMemory(func(r recipe.Recipe) int64 { return r.ID })
	uc := usecase.NewRecipe(repository)

	created, err := uc.Create(ctx, smash())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	changed := created
	changed.Name = "SMaSH Maris Otter"

	if _, err := uc.Update(ctx, changed); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got, _ := uc.Get(ctx, created.ID); got.Name != changed.Name {
		t.Errorf("Get() after Update() = %q, want %q", got.Name, changed.Name)
	}

	invalid := changed
	invalid.Name = ""

	if _, err := uc.Update(ctx, invalid); !errors.Is(err, recipe.ErrInvalidRecipe) {
		t.Errorf("Update(invalid) error = %v, want %v", err, recipe.ErrInvalidRecipe)
	}

	if got, _ := uc.Get(ctx, created.ID); got.Name != changed.Name {
		t.Errorf("Get() after Update(invalid) = %q, want %q: an invalid recipe was stored", got.Name, changed.Name)
	}

	for _, id := range []int64{0, 99} {
		r := changed
		r.ID = id

		if _, err := uc.Update(ctx, r); !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("Update(ID %d) error = %v, want %v", id, err, usecase.ErrNotFound)
		}
	}

	if err := uc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Get(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.Delete(ctx, created.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestBatch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := &batches{memory: *newMemory(func(b batch.Batch) int64 { return b.ID })}
	uc := usecase.NewBatch(repository)

	planned := batch.Batch{RecipeID: 1, PlannedOn: time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC)}

	first, err := uc.Create(ctx, planned)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	second, err := uc.Create(ctx, planned)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	other, err := uc.Create(ctx, batch.Batch{RecipeID: 2})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if first.Number != 1 || second.Number != 2 || other.Number != 1 {
		t.Errorf("Create() numbers = %d, %d, %d (other recipe); want 1, 2, 1", first.Number, second.Number, other.Number)
	}

	if _, err := uc.Create(ctx, batch.Batch{}); !errors.Is(err, batch.ErrInvalidBatch) {
		t.Errorf("Create(no recipe) error = %v, want %v", err, batch.ErrInvalidBatch)
	}

	if len(repository.items) != 3 {
		t.Errorf("repository has %d batches, want 3: an invalid one was stored", len(repository.items))
	}

	if list, err := uc.ListByRecipe(ctx, 1); err != nil || len(list) != 2 {
		t.Errorf("ListByRecipe(1) = %d batches, %v; want 2, nil", len(list), err)
	}
}

func TestBatch_UpdateDelete(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc := usecase.NewBatch(&batches{memory: *newMemory(func(b batch.Batch) int64 { return b.ID })})

	first, err := uc.Create(ctx, batch.Batch{RecipeID: 1})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	second, err := uc.Create(ctx, batch.Batch{RecipeID: 1})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	brewed := second
	brewed.RecipeID, brewed.Number = 2, 9
	brewed.BrewedOn = time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC)

	got, err := uc.Update(ctx, brewed)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got.RecipeID != 1 || got.Number != 2 || !got.BrewedOn.Equal(brewed.BrewedOn) {
		t.Errorf("Update() = recipe %d #%d brewed %v; want recipe 1 #2 brewed %v",
			got.RecipeID, got.Number, got.BrewedOn, brewed.BrewedOn)
	}

	invalid := got
	invalid.PackagedOn = got.BrewedOn.AddDate(0, 0, -1)

	if _, err := uc.Update(ctx, invalid); !errors.Is(err, batch.ErrInvalidBatch) {
		t.Errorf("Update(invalid) error = %v, want %v", err, batch.ErrInvalidBatch)
	}

	for _, id := range []int64{0, 99} {
		b := got
		b.ID = id

		if _, err := uc.Update(ctx, b); !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("Update(ID %d) error = %v, want %v", id, err, usecase.ErrNotFound)
		}
	}

	if err := uc.Delete(ctx, first.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := uc.Get(ctx, first.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get() after Delete() error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.Delete(ctx, first.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Delete() twice error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func biab() equipment.Profile {
	return equipment.Profile{
		Name:             "Panela única 40 L · BIAB",
		BatchSize:        volume.NewInLiter(23),
		PreBoilVolume:    volume.NewInLiter(28),
		Efficiency:       0.72,
		BoilTime:         60,
		BitternessMethod: hop.TinsethMethod,
	}
}

func smash() recipe.Recipe {
	return recipe.Recipe{
		Name:         "SMaSH",
		Equipment:    biab(),
		Fermentables: []recipe.Fermentable{{Name: "Pale Ale", Quantity: mass.NewInKilogram(5), PPG: 37, Mashed: true}},
		Yeast: recipe.Yeast{
			Name:         "US-05",
			Form:         yeast.DryForm,
			Attenuation:  yeast.AttenuationRange{Min: 0.78, Max: 0.82},
			Temperature:  yeast.TemperatureRange{Min: temperature.NewInCelsius(18), Max: temperature.NewInCelsius(22)},
			Flocculation: yeast.MediumFlocculation,
		},
	}
}
