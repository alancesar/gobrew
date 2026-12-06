package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gobrew/pkg/catalog"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
	"gobrew/pkg/usecase"
)

type (
	// catalogs is an in-memory catalog repository that records the last
	// filters it was given.
	catalogs struct {
		styles       map[string]catalog.Style
		hops         map[string]catalog.Hop
		fermentables map[string]catalog.Fermentable
		yeasts       map[string]catalog.Yeast

		styleFilter       catalog.StyleFilter
		hopFilter         catalog.HopFilter
		fermentableFilter catalog.FermentableFilter
		yeastFilter       catalog.YeastFilter
	}
)

func (c *catalogs) ListStyles(_ context.Context, filter catalog.StyleFilter) ([]catalog.Style, error) {
	c.styleFilter = filter

	return nil, nil
}

func (c *catalogs) GetStyle(_ context.Context, slug string) (catalog.Style, error) {
	return get(c.styles, slug)
}

func (c *catalogs) ListHops(_ context.Context, filter catalog.HopFilter) ([]catalog.Hop, error) {
	c.hopFilter = filter

	return nil, nil
}

func (c *catalogs) GetHop(_ context.Context, slug string) (catalog.Hop, error) {
	return get(c.hops, slug)
}

func (c *catalogs) ListFermentables(_ context.Context, filter catalog.FermentableFilter) ([]catalog.Fermentable, error) {
	c.fermentableFilter = filter

	return nil, nil
}

func (c *catalogs) GetFermentable(_ context.Context, slug string) (catalog.Fermentable, error) {
	return get(c.fermentables, slug)
}

func (c *catalogs) ListYeasts(_ context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error) {
	c.yeastFilter = filter

	return nil, nil
}

func (c *catalogs) GetYeast(_ context.Context, slug string) (catalog.Yeast, error) {
	return get(c.yeasts, slug)
}

func (c *catalogs) ListGlassware(context.Context) ([]catalog.Glassware, error) {
	return []catalog.Glassware{{Slug: "pint", Name: "Pint"}}, nil
}

func (c *catalogs) DefaultGlassware(context.Context) (catalog.Glassware, error) {
	return catalog.Glassware{Slug: "shaker", Name: "Shaker", Default: true}, nil
}

func TestCatalog_Get(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := &catalogs{
		styles:       map[string]catalog.Style{"american-pale-ale": {Style: style.Style{ID: "18B", Slug: "american-pale-ale"}}},
		hops:         map[string]catalog.Hop{"cascade-us": {Slug: "cascade-us"}},
		fermentables: map[string]catalog.Fermentable{"pilsner": {Slug: "pilsner"}},
		yeasts:       map[string]catalog.Yeast{"us-05": {Slug: "us-05"}},
	}
	uc := usecase.NewCatalog(repo)

	s, err := uc.GetStyle(ctx, "american-pale-ale")
	if err != nil || s.ID != "18B" {
		t.Errorf("GetStyle() = %+v, %v, want 18B", s.Style, err)
	}

	if h, err := uc.GetHop(ctx, "cascade-us"); err != nil || h.Slug != "cascade-us" {
		t.Errorf("GetHop() = %+v, %v, want cascade-us", h, err)
	}

	if f, err := uc.GetFermentable(ctx, "pilsner"); err != nil || f.Slug != "pilsner" {
		t.Errorf("GetFermentable() = %+v, %v, want pilsner", f, err)
	}

	if y, err := uc.GetYeast(ctx, "us-05"); err != nil || y.Slug != "us-05" {
		t.Errorf("GetYeast() = %+v, %v, want us-05", y, err)
	}

	if g, err := uc.ListGlassware(ctx); err != nil || len(g) != 1 {
		t.Errorf("ListGlassware() = %v, %v, want one glass", g, err)
	}

	for name, get := range map[string]func() error{
		"GetStyle":       func() error { _, err := uc.GetStyle(ctx, "missing"); return err },
		"GetHop":         func() error { _, err := uc.GetHop(ctx, "missing"); return err },
		"GetFermentable": func() error { _, err := uc.GetFermentable(ctx, "missing"); return err },
		"GetYeast":       func() error { _, err := uc.GetYeast(ctx, "missing"); return err },
	} {
		if err := get(); !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("%s(missing) error = %v, want %v", name, err, usecase.ErrNotFound)
		}
	}
}

func TestCatalog_List(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := &catalogs{}
	uc := usecase.NewCatalog(repo)

	if _, err := uc.ListStyles(ctx, catalog.StyleFilter{Search: "  pale ale ", Tag: "hoppy"}); err != nil {
		t.Fatalf("ListStyles() error = %v", err)
	}

	if want := (catalog.StyleFilter{Search: "pale ale", Tag: "hoppy"}); repo.styleFilter != want {
		t.Errorf("ListStyles() filter = %+v, want %+v", repo.styleFilter, want)
	}

	if _, err := uc.ListHops(ctx, catalog.HopFilter{Search: " cascade\t", Purpose: "Aroma"}); err != nil {
		t.Fatalf("ListHops() error = %v", err)
	}

	if want := (catalog.HopFilter{Search: "cascade", Purpose: "Aroma"}); repo.hopFilter != want {
		t.Errorf("ListHops() filter = %+v, want %+v", repo.hopFilter, want)
	}

	if _, err := uc.ListFermentables(ctx, catalog.FermentableFilter{Search: " pils ", Type: "Base malt"}); err != nil {
		t.Fatalf("ListFermentables() error = %v", err)
	}

	if want := (catalog.FermentableFilter{Search: "pils", Type: "Base malt"}); repo.fermentableFilter != want {
		t.Errorf("ListFermentables() filter = %+v, want %+v", repo.fermentableFilter, want)
	}

	if _, err := uc.ListYeasts(ctx, catalog.YeastFilter{Search: " wlp001 ", Form: yeast.LiquidForm}); err != nil {
		t.Fatalf("ListYeasts() error = %v", err)
	}

	if want := (catalog.YeastFilter{Search: "wlp001", Form: yeast.LiquidForm}); repo.yeastFilter != want {
		t.Errorf("ListYeasts() filter = %+v, want %+v", repo.yeastFilter, want)
	}
}

func get[T any](items map[string]T, slug string) (T, error) {
	item, ok := items[slug]
	if !ok {
		return item, fmt.Errorf("slug %q: %w", slug, usecase.ErrNotFound)
	}

	return item, nil
}
