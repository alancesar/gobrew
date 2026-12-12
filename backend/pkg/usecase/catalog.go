package usecase

import (
	"context"
	"fmt"
	"strings"

	"gobrew/pkg/catalog"
)

type (
	// CatalogRepository reads the style, hop, fermentable, yeast and
	// glassware catalogs.
	CatalogRepository interface {
		// ListStyles returns the styles that match the filter, ordered by
		// BJCP code, then name.
		ListStyles(ctx context.Context, filter catalog.StyleFilter) ([]catalog.Style, error)
		// GetStyle returns the style with the slug, or an error wrapping
		// [ErrNotFound].
		GetStyle(ctx context.Context, slug string) (catalog.Style, error)
		// ListHops returns the hops that match the filter, ordered by name,
		// then slug.
		ListHops(ctx context.Context, filter catalog.HopFilter) ([]catalog.Hop, error)
		// GetHop returns the hop with the slug, or an error wrapping
		// [ErrNotFound].
		GetHop(ctx context.Context, slug string) (catalog.Hop, error)
		// ListFermentables returns the fermentables that match the filter,
		// ordered by name, then slug.
		ListFermentables(ctx context.Context, filter catalog.FermentableFilter) ([]catalog.Fermentable, error)
		// GetFermentable returns the fermentable with the slug, or an error
		// wrapping [ErrNotFound].
		GetFermentable(ctx context.Context, slug string) (catalog.Fermentable, error)
		// ListYeasts returns the yeasts that match the filter, ordered by
		// laboratory, product, name, then slug.
		ListYeasts(ctx context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error)
		// GetYeast returns the yeast with the slug, or an error wrapping
		// [ErrNotFound].
		GetYeast(ctx context.Context, slug string) (catalog.Yeast, error)
		// ListGlassware returns every glass, ordered by name.
		ListGlassware(ctx context.Context) ([]catalog.Glassware, error)
		// DefaultGlassware returns the glass served when the style
		// recommends none, or there is no style, or an error wrapping
		// [ErrNotFound].
		DefaultGlassware(ctx context.Context) (catalog.Glassware, error)
	}

	// Catalog reads the style, hop, fermentable, yeast and glassware
	// catalogs.
	Catalog struct {
		repository CatalogRepository
	}
)

// NewCatalog returns the catalog use case on the repository.
func NewCatalog(repository CatalogRepository) *Catalog {
	return &Catalog{repository: repository}
}

// ListStyles returns the styles that match the filter, ordered by BJCP code,
// then name. Spaces around the search are ignored.
func (c *Catalog) ListStyles(ctx context.Context, filter catalog.StyleFilter) ([]catalog.Style, error) {
	filter.Search = strings.TrimSpace(filter.Search)

	styles, err := c.repository.ListStyles(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list styles: %w", err)
	}

	return styles, nil
}

// GetStyle returns the style with the slug, or an error wrapping
// [ErrNotFound].
func (c *Catalog) GetStyle(ctx context.Context, slug string) (catalog.Style, error) {
	s, err := c.repository.GetStyle(ctx, slug)
	if err != nil {
		return catalog.Style{}, fmt.Errorf("get style %q: %w", slug, err)
	}

	return s, nil
}

// ListHops returns the hops that match the filter, ordered by name, then
// slug. Spaces around the search are ignored.
func (c *Catalog) ListHops(ctx context.Context, filter catalog.HopFilter) ([]catalog.Hop, error) {
	filter.Search = strings.TrimSpace(filter.Search)

	hops, err := c.repository.ListHops(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list hops: %w", err)
	}

	return hops, nil
}

// GetHop returns the hop with the slug, or an error wrapping [ErrNotFound].
func (c *Catalog) GetHop(ctx context.Context, slug string) (catalog.Hop, error) {
	h, err := c.repository.GetHop(ctx, slug)
	if err != nil {
		return catalog.Hop{}, fmt.Errorf("get hop %q: %w", slug, err)
	}

	return h, nil
}

// ListFermentables returns the fermentables that match the filter, ordered
// by name, then slug. Spaces around the search are ignored.
func (c *Catalog) ListFermentables(ctx context.Context, filter catalog.FermentableFilter) ([]catalog.Fermentable, error) {
	filter.Search = strings.TrimSpace(filter.Search)

	fermentables, err := c.repository.ListFermentables(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list fermentables: %w", err)
	}

	return fermentables, nil
}

// GetFermentable returns the fermentable with the slug, or an error wrapping
// [ErrNotFound].
func (c *Catalog) GetFermentable(ctx context.Context, slug string) (catalog.Fermentable, error) {
	f, err := c.repository.GetFermentable(ctx, slug)
	if err != nil {
		return catalog.Fermentable{}, fmt.Errorf("get fermentable %q: %w", slug, err)
	}

	return f, nil
}

// ListYeasts returns the yeasts that match the filter, ordered by laboratory,
// product, name, then slug. Spaces around the search are ignored.
func (c *Catalog) ListYeasts(ctx context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error) {
	filter.Search = strings.TrimSpace(filter.Search)

	yeasts, err := c.repository.ListYeasts(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list yeasts: %w", err)
	}

	return yeasts, nil
}

// GetYeast returns the yeast with the slug, or an error wrapping
// [ErrNotFound].
func (c *Catalog) GetYeast(ctx context.Context, slug string) (catalog.Yeast, error) {
	y, err := c.repository.GetYeast(ctx, slug)
	if err != nil {
		return catalog.Yeast{}, fmt.Errorf("get yeast %q: %w", slug, err)
	}

	return y, nil
}

// ListGlassware returns every glass, ordered by name.
func (c *Catalog) ListGlassware(ctx context.Context) ([]catalog.Glassware, error) {
	glassware, err := c.repository.ListGlassware(ctx)
	if err != nil {
		return nil, fmt.Errorf("list glassware: %w", err)
	}

	return glassware, nil
}

// DefaultGlassware returns the glass served when the style recommends none, or
// the recipe has no style yet.
func (c *Catalog) DefaultGlassware(ctx context.Context) (catalog.Glassware, error) {
	g, err := c.repository.DefaultGlassware(ctx)
	if err != nil {
		return catalog.Glassware{}, fmt.Errorf("get default glassware: %w", err)
	}

	return g, nil
}
