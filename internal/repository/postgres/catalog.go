package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/catalog"
)

const (
	selectStyle = `
SELECT s.slug AS style_slug, s.bjcp_id AS style_bjcp_id, s.name AS style_name,
       sc.name AS style_category, ssc.name AS suggested_category, s.country,
       s.og_min, s.og_max, s.fg_min, s.fg_max, s.bitterness_min, s.bitterness_max,
       s.color_min, s.color_max, s.alcohol_by_volume_min, s.alcohol_by_volume_max,
       s.carbonation_min, s.carbonation_max,
       g.slug AS glassware_slug, g.name AS glassware_name, g.is_default AS glassware_default,
       ARRAY(SELECT t.name FROM style_tags st JOIN style_tag t ON t.id = st.tag_id
             WHERE st.style_id = s.id ORDER BY t.name) AS tags,
       ARRAY(SELECT e.name FROM style_commercial_example e
             WHERE e.style_id = s.id ORDER BY e.position) AS commercial_examples,
       s.vital_statistics_notes, s.overall_impression, s.aroma, s.appearance, s.flavor,
       s.mouthfeel, s.comments, s.history, s.characteristic_ingredients,
       s.style_comparison, s.introduction, s.entry_instructions
FROM style s
LEFT JOIN style_category sc ON sc.id = s.category_id
LEFT JOIN style_category ssc ON ssc.id = s.suggested_category_id
LEFT JOIN glassware g
       ON g.id = COALESCE(s.glassware_id, (SELECT id FROM glassware WHERE is_default))`

	selectHop = `
SELECT h.slug, h.name, h.country, h.alt_names, h.alpha_level, h.alpha_acids_min, h.alpha_acids_max,
       h.beta_acids_min, h.beta_acids_max, h.description,
       ARRAY(SELECT p.name FROM hop_purposes hp JOIN hop_purpose p ON p.id = hp.purpose_id
             WHERE hp.hop_id = h.id ORDER BY p.name) AS purposes,
       ARRAY(SELECT f.name FROM hop_flavors hf JOIN hop_flavor f ON f.id = hf.flavor_id
             WHERE hf.hop_id = h.id ORDER BY f.name) AS flavors,
       ARRAY(SELECT c.name FROM hop_flavors hf JOIN hop_flavor f ON f.id = hf.flavor_id
             JOIN hop_flavor_category c ON c.id = f.category_id
             WHERE hf.hop_id = h.id ORDER BY f.name) AS flavor_categories,
       ARRAY(SELECT sub.slug FROM hop_substitutes hs JOIN hop sub ON sub.id = hs.substitute_id
             WHERE hs.hop_id = h.id ORDER BY sub.name, sub.slug) AS substitutes,
       ARRAY(SELECT p.slug FROM hop_pairings hp JOIN hop p ON p.id = hp.paired_id
             WHERE hp.hop_id = h.id ORDER BY hp.rank) AS pairings
FROM hop h`

	selectFermentable = `
SELECT f.slug, f.name, fc.name AS category, ft.name AS type, f.country,
       f.color, f.ppg
FROM fermentable f
JOIN fermentable_category fc ON fc.id = f.category_id
JOIN fermentable_type ft ON ft.id = f.type_id`

	selectYeast = `
SELECT y.slug, y.name, yl.name AS laboratory, y.product, yt.name AS type, y.form,
       y.temperature_min_c, y.temperature_max_c, y.attenuation_min, y.attenuation_max,
       y.flocculation, y.alcohol_tolerance, y.alcohol_tolerance_abv, y.alt_names, y.description
FROM yeast y
JOIN yeast_laboratory yl ON yl.id = y.laboratory_id
JOIN yeast_type yt ON yt.id = y.type_id`

	selectGlassware = "SELECT slug, name, is_default FROM glassware"
)

type (
	// CatalogRepository reads the style, hop, fermentable, yeast and
	// glassware catalogs.
	CatalogRepository struct {
		db *sqlx.DB
	}
)

// NewCatalogRepository returns the repository on db.
func NewCatalogRepository(db *sqlx.DB) *CatalogRepository {
	return &CatalogRepository{db: db}
}

// ListStyles returns the styles that match the filter, ordered by BJCP code,
// then name. The search matches part of the name or the whole BJCP code,
// ignoring case; category and tag are matched by name.
func (r *CatalogRepository) ListStyles(ctx context.Context, filter catalog.StyleFilter) ([]catalog.Style, error) {
	var rows []entity.CatalogStyle
	if err := r.db.SelectContext(ctx, &rows, selectStyle+`
WHERE ($1 = '' OR s.name ILIKE $2 OR s.bjcp_id = upper($1))
  AND ($3 = '' OR sc.name = $3)
  AND ($4 = '' OR EXISTS (SELECT 1 FROM style_tags st JOIN style_tag t ON t.id = st.tag_id
                          WHERE st.style_id = s.id AND t.name = $4))
ORDER BY s.bjcp_id, s.name`,
		filter.Search, likePattern(filter.Search), filter.Category, filter.Tag); err != nil {
		return nil, fmt.Errorf("select styles: %w", err)
	}

	styles := make([]catalog.Style, len(rows))
	for i, row := range rows {
		styles[i] = row.ToDomain()
	}

	return styles, nil
}

// GetStyle returns the style with the slug, or an error wrapping
// [usecase.ErrNotFound].
func (r *CatalogRepository) GetStyle(ctx context.Context, slug string) (catalog.Style, error) {
	var row entity.CatalogStyle
	if err := r.db.GetContext(ctx, &row, selectStyle+" WHERE s.slug = $1", slug); err != nil {
		return catalog.Style{}, fmt.Errorf("select style: %w", notFound(err))
	}

	return row.ToDomain(), nil
}

// ListHops returns the hops that match the filter, ordered by name, then
// slug. The search matches part of the name or of an alternative name,
// ignoring case; purpose, flavor, flavor category and alpha level are
// matched by name.
func (r *CatalogRepository) ListHops(ctx context.Context, filter catalog.HopFilter) ([]catalog.Hop, error) {
	var rows []entity.CatalogHop
	if err := r.db.SelectContext(ctx, &rows, selectHop+`
WHERE ($1 = '' OR h.name ILIKE $2 OR EXISTS (SELECT 1 FROM unnest(h.alt_names) a WHERE a ILIKE $2))
  AND ($3 = '' OR EXISTS (SELECT 1 FROM hop_purposes hp JOIN hop_purpose p ON p.id = hp.purpose_id
                          WHERE hp.hop_id = h.id AND p.name = $3))
  AND ($4 = '' OR EXISTS (SELECT 1 FROM hop_flavors hf JOIN hop_flavor f ON f.id = hf.flavor_id
                          WHERE hf.hop_id = h.id AND f.name = $4))
  AND ($5 = '' OR EXISTS (SELECT 1 FROM hop_flavors hf JOIN hop_flavor f ON f.id = hf.flavor_id
                          JOIN hop_flavor_category c ON c.id = f.category_id
                          WHERE hf.hop_id = h.id AND c.name = $5))
  AND ($6 = '' OR h.alpha_level = $6)
ORDER BY h.name, h.slug`,
		filter.Search, likePattern(filter.Search), filter.Purpose, filter.Flavor, filter.FlavorCategory,
		filter.AlphaLevel); err != nil {
		return nil, fmt.Errorf("select hops: %w", err)
	}

	hops := make([]catalog.Hop, len(rows))
	for i, row := range rows {
		hops[i] = row.ToDomain()
	}

	return hops, nil
}

// GetHop returns the hop with the slug, or an error wrapping
// [usecase.ErrNotFound].
func (r *CatalogRepository) GetHop(ctx context.Context, slug string) (catalog.Hop, error) {
	var row entity.CatalogHop
	if err := r.db.GetContext(ctx, &row, selectHop+" WHERE h.slug = $1", slug); err != nil {
		return catalog.Hop{}, fmt.Errorf("select hop: %w", notFound(err))
	}

	return row.ToDomain(), nil
}

// ListFermentables returns the fermentables that match the filter, ordered
// by name, then slug. The search matches part of the name, ignoring case;
// category and type are matched by name.
func (r *CatalogRepository) ListFermentables(
	ctx context.Context, filter catalog.FermentableFilter,
) ([]catalog.Fermentable, error) {
	var rows []entity.CatalogFermentable
	if err := r.db.SelectContext(ctx, &rows, selectFermentable+`
WHERE ($1 = '' OR f.name ILIKE $2)
  AND ($3 = '' OR fc.name = $3)
  AND ($4 = '' OR ft.name = $4)
ORDER BY f.name, f.slug`,
		filter.Search, likePattern(filter.Search), string(filter.Category), filter.Type); err != nil {
		return nil, fmt.Errorf("select fermentables: %w", err)
	}

	fermentables := make([]catalog.Fermentable, len(rows))
	for i, row := range rows {
		fermentables[i] = row.ToDomain()
	}

	return fermentables, nil
}

// GetFermentable returns the fermentable with the slug, or an error wrapping
// [usecase.ErrNotFound].
func (r *CatalogRepository) GetFermentable(ctx context.Context, slug string) (catalog.Fermentable, error) {
	var row entity.CatalogFermentable
	if err := r.db.GetContext(ctx, &row, selectFermentable+" WHERE f.slug = $1", slug); err != nil {
		return catalog.Fermentable{}, fmt.Errorf("select fermentable: %w", notFound(err))
	}

	return row.ToDomain(), nil
}

// ListYeasts returns the yeasts that match the filter, ordered by
// laboratory, product, name, then slug. The search matches part of the
// name, of an alternative name or of the product code, ignoring case;
// laboratory and type are matched by name.
func (r *CatalogRepository) ListYeasts(ctx context.Context, filter catalog.YeastFilter) ([]catalog.Yeast, error) {
	var rows []entity.CatalogYeast
	if err := r.db.SelectContext(ctx, &rows, selectYeast+`
WHERE ($1 = '' OR y.name ILIKE $2 OR y.product ILIKE $2
       OR EXISTS (SELECT 1 FROM unnest(y.alt_names) a WHERE a ILIKE $2))
  AND ($3 = '' OR yl.name = $3)
  AND ($4 = '' OR yt.name = $4)
  AND ($5 = '' OR y.form = $5)
ORDER BY yl.name, y.product, y.name, y.slug`,
		filter.Search, likePattern(filter.Search), filter.Laboratory, filter.Type, string(filter.Form)); err != nil {
		return nil, fmt.Errorf("select yeasts: %w", err)
	}

	yeasts := make([]catalog.Yeast, len(rows))
	for i, row := range rows {
		yeasts[i] = row.ToDomain()
	}

	return yeasts, nil
}

// GetYeast returns the yeast with the slug, or an error wrapping
// [usecase.ErrNotFound].
func (r *CatalogRepository) GetYeast(ctx context.Context, slug string) (catalog.Yeast, error) {
	var row entity.CatalogYeast
	if err := r.db.GetContext(ctx, &row, selectYeast+" WHERE y.slug = $1", slug); err != nil {
		return catalog.Yeast{}, fmt.Errorf("select yeast: %w", notFound(err))
	}

	return row.ToDomain(), nil
}

// ListGlassware returns every glass, ordered by name.
func (r *CatalogRepository) ListGlassware(ctx context.Context) ([]catalog.Glassware, error) {
	var rows []entity.Glassware
	if err := r.db.SelectContext(ctx, &rows, selectGlassware+" ORDER BY name"); err != nil {
		return nil, fmt.Errorf("select glassware: %w", err)
	}

	glassware := make([]catalog.Glassware, len(rows))
	for i, row := range rows {
		glassware[i] = row.ToDomain()
	}

	return glassware, nil
}

// DefaultGlassware returns the glass served when the style recommends none, or
// there is no style, or an error wrapping [usecase.ErrNotFound].
func (r *CatalogRepository) DefaultGlassware(ctx context.Context) (catalog.Glassware, error) {
	var row entity.Glassware
	if err := r.db.GetContext(ctx, &row, selectGlassware+" WHERE is_default"); err != nil {
		return catalog.Glassware{}, fmt.Errorf("select default glassware: %w", notFound(err))
	}

	return row.ToDomain(), nil
}
