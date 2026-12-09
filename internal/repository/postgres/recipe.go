package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/recipe"
	"gobrew/pkg/usecase"
)

const (
	selectRecipe = `
SELECT r.id, COALESCE(r.origin_id, r.id) AS origin_id, r.version, r.name, r.notes, r.style_id, r.equipment_profile_id,
       ep.name AS equipment_profile_name,
       r.batch_size_l, r.pre_boil_volume_l, r.post_boil_volume_l, r.efficiency,
       r.boil_time_min, r.bitterness_method, r.elevation_m,
       s.slug AS style_slug, s.bjcp_id AS style_bjcp_id, s.name AS style_name,
       sc.name AS style_category,
       s.og_min, s.og_max, s.fg_min, s.fg_max, s.bitterness_min, s.bitterness_max,
       s.color_min, s.color_max, s.alcohol_by_volume_min, s.alcohol_by_volume_max,
       s.carbonation_min, s.carbonation_max
FROM recipe r
LEFT JOIN equipment_profile ep ON ep.id = r.equipment_profile_id
LEFT JOIN style s ON s.id = r.style_id
LEFT JOIN style_category sc ON sc.id = s.category_id`

	// latestVersion keeps the latest version of each recipe.
	latestVersion = `
NOT EXISTS (SELECT 1 FROM recipe n
            WHERE COALESCE(n.origin_id, n.id) = COALESCE(r.origin_id, r.id) AND n.version > r.version)`
)

// Errors returned, wrapped, by [RecipeRepository.Create] and
// [RecipeRepository.Update] when no catalog entry has the slug of the
// recipe's style, fermentable, hop or yeast.
var (
	ErrUnknownStyle       = errors.New("unknown style")
	ErrUnknownFermentable = errors.New("unknown fermentable")
	ErrUnknownHop         = errors.New("unknown hop")
	ErrUnknownYeast       = errors.New("unknown yeast")
)

type (
	// RecipeRepository stores recipes in the recipe, recipe_fermentable,
	// recipe_hop, recipe_misc and recipe_yeast tables.
	RecipeRepository struct {
		db *sqlx.DB
	}
)

// NewRecipeRepository returns the repository on db.
func NewRecipeRepository(db *sqlx.DB) *RecipeRepository {
	return &RecipeRepository{db: db}
}

// Create stores the recipe as version 1 and its ingredients in one
// transaction, ignoring its ID, and returns the new ID. The style,
// fermentables, hops and yeast are looked up by their slug (an error wrapping
// [ErrUnknownStyle], [ErrUnknownFermentable], [ErrUnknownHop] or
// [ErrUnknownYeast] if missing);
// an empty slug stores none. Equipment.ID, when not zero, is the profile the
// recipe came from.
func (r *RecipeRepository) Create(ctx context.Context, rec recipe.Recipe) (id int64, err error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if id, err = insertRecipe(ctx, tx, rec, sql.NullInt64{}, 1); err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return id, nil
}

// CreateVersion stores the recipe and its ingredients in one transaction as
// the next version of the recipe with the ID of rec, and returns the new ID
// and version, or an error wrapping [usecase.ErrNotFound]. Slugs are looked
// up as in [RecipeRepository.Create]. Two versions of the same recipe
// created at once may compute the same number: the unique (origin, version)
// key then rejects the second.
func (r *RecipeRepository) CreateVersion(ctx context.Context, rec recipe.Recipe) (id int64, version int, err error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("begin: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var next struct {
		Origin  int64 `db:"origin_id"`
		Version int   `db:"version"`
	}

	if err = tx.GetContext(ctx, &next, `
		SELECT o.origin_id, MAX(v.version) + 1 AS version
		FROM (SELECT COALESCE(origin_id, id) AS origin_id FROM recipe WHERE id = $1) o
		JOIN recipe v ON COALESCE(v.origin_id, v.id) = o.origin_id
		GROUP BY o.origin_id`, rec.ID); err != nil {
		return 0, 0, fmt.Errorf("select version: %w", notFound(err))
	}

	origin := sql.NullInt64{Int64: next.Origin, Valid: true}
	if id, err = insertRecipe(ctx, tx, rec, origin, next.Version); err != nil {
		return 0, 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("commit: %w", err)
	}

	return id, next.Version, nil
}

// Update replaces the recipe with the ID of rec and its ingredients in one
// transaction, or returns an error wrapping [usecase.ErrNotFound], or
// [usecase.ErrInUse] when it has batches. Slugs are looked up as in
// [RecipeRepository.Create]. The recipe row stays locked until the end, so
// no batch of it is created in between.
func (r *RecipeRepository) Update(ctx context.Context, rec recipe.Recipe) (err error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var used bool
	if err = tx.GetContext(ctx, &used, `
		SELECT EXISTS (SELECT 1 FROM batch WHERE recipe_id = r.id)
		FROM recipe r WHERE r.id = $1 FOR UPDATE`, rec.ID); err != nil {
		return fmt.Errorf("select recipe: %w", notFound(err))
	}

	if used {
		return fmt.Errorf("update recipe: %w", usecase.ErrInUse)
	}

	styleID, err := lookupStyleID(ctx, tx, rec.Style.Slug)
	if err != nil {
		return err
	}

	row := newRecipeRow(rec, styleID)

	row.ID = rec.ID

	result, err := tx.NamedExecContext(ctx, `
		UPDATE recipe
		SET name = :name, style_id = :style_id, equipment_profile_id = :equipment_profile_id,
		    batch_size_l = :batch_size_l, pre_boil_volume_l = :pre_boil_volume_l,
		    post_boil_volume_l = :post_boil_volume_l, efficiency = :efficiency,
		    boil_time_min = :boil_time_min, bitterness_method = :bitterness_method,
		    elevation_m = :elevation_m, notes = :notes, updated_at = now()
		WHERE id = :id`, row)
	if err != nil {
		return fmt.Errorf("update recipe: %w", err)
	}

	if err = affected(result); err != nil {
		return fmt.Errorf("update recipe: %w", err)
	}

	for _, table := range []string{"recipe_fermentable", "recipe_hop", "recipe_misc", "recipe_yeast"} {
		if _, err = tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE recipe_id = $1", rec.ID); err != nil {
			return fmt.Errorf("delete %s: %w", table, err)
		}
	}

	if err = insertIngredients(ctx, tx, rec.ID, rec); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// Delete removes the recipe with the ID and, by cascade, its ingredients, or
// returns an error wrapping [usecase.ErrNotFound], or [usecase.ErrInUse] when
// it has batches or, as a first version, later versions.
func (r *RecipeRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM recipe WHERE id = $1", id)
	if isForeignKeyViolation(err) {
		return fmt.Errorf("delete recipe: %w", usecase.ErrInUse)
	}

	if err != nil {
		return fmt.Errorf("delete recipe: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete recipe: %w", err)
	}

	return nil
}

// Get returns the recipe with the ID, with its style's ranges, or an error
// wrapping [usecase.ErrNotFound].
func (r *RecipeRepository) Get(ctx context.Context, id int64) (recipe.Recipe, error) {
	var row recipeRow
	if err := r.db.GetContext(ctx, &row, selectRecipe+" WHERE r.id = $1", id); err != nil {
		return recipe.Recipe{}, fmt.Errorf("select recipe: %w", notFound(err))
	}

	recipes, err := r.load(ctx, []recipeRow{row})
	if err != nil {
		return recipe.Recipe{}, err
	}

	return recipes[0], nil
}

// List returns the latest version of every recipe that matches the filter,
// ordered by origin. The search matches part of the recipe's name, of its
// style's name, of the name of a fermentable, hop, misc or yeast or of the yeast's
// product code, or the whole BJCP code, ignoring case; the style is matched
// by slug. Only the latest version is matched: a recipe is not listed for
// what an older version had.
func (r *RecipeRepository) List(ctx context.Context, filter recipe.Filter) ([]recipe.Recipe, error) {
	var rows []recipeRow
	if err := r.db.SelectContext(ctx, &rows, selectRecipe+" WHERE "+latestVersion+`
  AND ($1 = '' OR r.name ILIKE $2 OR s.name ILIKE $2 OR s.bjcp_id = upper($1)
       OR EXISTS (SELECT 1 FROM recipe_fermentable rf WHERE rf.recipe_id = r.id AND rf.name ILIKE $2)
       OR EXISTS (SELECT 1 FROM recipe_hop rh WHERE rh.recipe_id = r.id AND rh.name ILIKE $2)
       OR EXISTS (SELECT 1 FROM recipe_misc rm WHERE rm.recipe_id = r.id AND rm.name ILIKE $2)
       OR EXISTS (SELECT 1 FROM recipe_yeast ry WHERE ry.recipe_id = r.id
                  AND (ry.name ILIKE $2 OR ry.product ILIKE $2)))
  AND ($3 = '' OR s.slug = $3)
ORDER BY COALESCE(r.origin_id, r.id)`,
		filter.Search, likePattern(filter.Search), filter.Style); err != nil {
		return nil, fmt.Errorf("select recipes: %w", err)
	}

	return r.load(ctx, rows)
}

// ListVersions returns every version of the recipe with the ID, ordered by
// version, or an error wrapping [usecase.ErrNotFound].
func (r *RecipeRepository) ListVersions(ctx context.Context, id int64) ([]recipe.Recipe, error) {
	var rows []recipeRow
	if err := r.db.SelectContext(ctx, &rows, selectRecipe+`
		WHERE COALESCE(r.origin_id, r.id) = (SELECT COALESCE(origin_id, id) FROM recipe WHERE id = $1)
		ORDER BY r.version`, id); err != nil {
		return nil, fmt.Errorf("select versions: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("select versions: %w", usecase.ErrNotFound)
	}

	return r.load(ctx, rows)
}

// load builds the recipes of rows, reading their ingredients.
func (r *RecipeRepository) load(ctx context.Context, rows []recipeRow) ([]recipe.Recipe, error) {
	if len(rows) == 0 {
		return []recipe.Recipe{}, nil
	}

	recipes := make([]recipe.Recipe, len(rows))
	index := make(map[int64]*recipe.Recipe, len(rows))
	ids := make([]int64, len(rows))

	for i, row := range rows {
		recipes[i] = recipe.Recipe{
			ID:        row.ID,
			Origin:    row.OriginID.Int64,
			Version:   row.Version,
			Name:      row.Name,
			Style:     row.styleRow.toDomain(),
			Equipment: row.equipmentRow.toDomain(row.ProfileID.Int64, row.ProfileName.String),
			Notes:     row.Notes,
		}
		index[row.ID] = &recipes[i]
		ids[i] = row.ID
	}

	var fermentables []fermentableRow
	if err := r.selectIn(ctx, &fermentables, `
		SELECT rf.recipe_id, rf.position, f.slug, rf.name, rf.category, rf.maltster, rf.country,
		       rf.quantity_g, rf.color, rf.ppg, rf.late_addition
		FROM recipe_fermentable rf
		LEFT JOIN fermentable f ON f.id = rf.fermentable_id
		WHERE rf.recipe_id IN (?) ORDER BY rf.recipe_id, rf.position`, ids); err != nil {
		return nil, fmt.Errorf("select fermentables: %w", err)
	}

	for _, f := range fermentables {
		rec := index[f.RecipeID]
		rec.Fermentables = append(rec.Fermentables, f.toDomain())
	}

	var hops []hopRow
	if err := r.selectIn(ctx, &hops, `
		SELECT rh.recipe_id, rh.position, h.slug, rh.name, rh.country, rh.quantity_g, rh.alpha_acids,
		       rh.form, rh.application, rh.duration
		FROM recipe_hop rh
		LEFT JOIN hop h ON h.id = rh.hop_id
		WHERE rh.recipe_id IN (?) ORDER BY rh.recipe_id, rh.position`, ids); err != nil {
		return nil, fmt.Errorf("select hops: %w", err)
	}

	for _, h := range hops {
		rec := index[h.RecipeID]
		rec.Hops = append(rec.Hops, h.toDomain())
	}

	var misc []miscRow
	if err := r.selectIn(ctx, &misc, `
		SELECT recipe_id, position, name, type, use, amount, unit, duration, notes
		FROM recipe_misc
		WHERE recipe_id IN (?) ORDER BY recipe_id, position`, ids); err != nil {
		return nil, fmt.Errorf("select misc: %w", err)
	}

	for _, m := range misc {
		rec := index[m.RecipeID]
		rec.Misc = append(rec.Misc, m.toDomain())
	}

	var yeasts []yeastRow
	if err := r.selectIn(ctx, &yeasts, `
		SELECT ry.recipe_id, y.slug, ry.name, ry.laboratory, ry.product, ry.quantity_g,
		       ry.starter_volume_l, ry.form, ry.attenuation_min, ry.attenuation_max,
		       ry.temperature_min_c, ry.temperature_max_c, ry.flocculation
		FROM recipe_yeast ry
		LEFT JOIN yeast y ON y.id = ry.yeast_id
		WHERE ry.recipe_id IN (?)`, ids); err != nil {
		return nil, fmt.Errorf("select yeasts: %w", err)
	}

	for _, y := range yeasts {
		index[y.RecipeID].Yeast = y.toDomain()
	}

	return recipes, nil
}

// selectIn runs a query with one "IN (?)" over ids.
func (r *RecipeRepository) selectIn(ctx context.Context, dest any, query string, ids []int64) error {
	query, args, err := sqlx.In(query, ids)
	if err != nil {
		return err
	}

	return r.db.SelectContext(ctx, dest, r.db.Rebind(query), args...)
}

// catalogIDs returns the IDs of the slugs in table, or an error wrapping
// unknown naming the first slug not found. Empty slugs are skipped.
func catalogIDs(ctx context.Context, tx *sqlx.Tx, table string, slugs []string, unknown error) (map[string]int64, error) {
	var wanted []string

	for _, s := range slugs {
		if s != "" {
			wanted = append(wanted, s)
		}
	}

	ids := make(map[string]int64, len(wanted))
	if len(wanted) == 0 {
		return ids, nil
	}

	query, args, err := sqlx.In("SELECT slug, id FROM "+table+" WHERE slug IN (?)", wanted)
	if err != nil {
		return nil, err
	}

	var rows []struct {
		Slug string `db:"slug"`
		ID   int64  `db:"id"`
	}

	if err := tx.SelectContext(ctx, &rows, tx.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("select %s: %w", table, err)
	}

	for _, row := range rows {
		ids[row.Slug] = row.ID
	}

	for _, s := range wanted {
		if _, ok := ids[s]; !ok {
			return nil, fmt.Errorf("%w: %q", unknown, s)
		}
	}

	return ids, nil
}

// catalogID returns the catalog ID of slug in ids, NULL for an empty slug.
func catalogID(ids map[string]int64, slug string) sql.NullInt64 {
	id, ok := ids[slug]

	return sql.NullInt64{Int64: id, Valid: ok}
}

// insertRecipe inserts the recipe and its ingredients as the version of
// origin (NULL for version 1), and returns the new ID.
func insertRecipe(ctx context.Context, tx *sqlx.Tx, rec recipe.Recipe, origin sql.NullInt64, version int) (int64, error) {
	styleID, err := lookupStyleID(ctx, tx, rec.Style.Slug)
	if err != nil {
		return 0, err
	}

	row := newRecipeRow(rec, styleID)
	row.OriginID, row.Version = origin, version

	query, args, err := tx.BindNamed(`
		INSERT INTO recipe (origin_id, version, name, style_id, equipment_profile_id, batch_size_l,
		                    pre_boil_volume_l, post_boil_volume_l, efficiency, boil_time_min,
		                    bitterness_method, elevation_m, notes)
		VALUES (:origin_id, :version, :name, :style_id, :equipment_profile_id, :batch_size_l,
		        :pre_boil_volume_l, :post_boil_volume_l, :efficiency, :boil_time_min,
		        :bitterness_method, :elevation_m, :notes)
		RETURNING id`, row)
	if err != nil {
		return 0, fmt.Errorf("bind recipe: %w", err)
	}

	var id int64
	if err = tx.GetContext(ctx, &id, query, args...); err != nil {
		return 0, fmt.Errorf("insert recipe: %w", err)
	}

	if err = insertIngredients(ctx, tx, id, rec); err != nil {
		return 0, err
	}

	return id, nil
}

func insertIngredients(ctx context.Context, tx *sqlx.Tx, id int64, rec recipe.Recipe) error {
	if len(rec.Fermentables) > 0 {
		slugs := make([]string, len(rec.Fermentables))
		for i, f := range rec.Fermentables {
			slugs[i] = f.Slug
		}

		catalog, err := catalogIDs(ctx, tx, "fermentable", slugs, ErrUnknownFermentable)
		if err != nil {
			return err
		}

		rows := make([]fermentableRow, len(rec.Fermentables))
		for i, f := range rec.Fermentables {
			rows[i] = fermentableRow{
				RecipeID:      id,
				Position:      i + 1,
				FermentableID: catalogID(catalog, f.Slug),
				Name:          f.Name,
				Category:      string(f.Category),
				Maltster:      nullString(f.Maltster),
				Country:       nullString(f.Country),
				Quantity:      f.Quantity.InGrams(),
				Color:         f.Color.InLovibond(),
				PPG:           f.PPG,
				LateAddition:  f.LateAddition,
			}
		}

		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO recipe_fermentable (recipe_id, position, fermentable_id, name, category, maltster,
			                                country, quantity_g, color, ppg, late_addition)
			VALUES (:recipe_id, :position, :fermentable_id, :name, :category, :maltster,
			        :country, :quantity_g, :color, :ppg, :late_addition)`, rows); err != nil {
			return fmt.Errorf("insert fermentables: %w", err)
		}
	}

	if len(rec.Hops) > 0 {
		slugs := make([]string, len(rec.Hops))
		for i, h := range rec.Hops {
			slugs[i] = h.Slug
		}

		catalog, err := catalogIDs(ctx, tx, "hop", slugs, ErrUnknownHop)
		if err != nil {
			return err
		}

		rows := make([]hopRow, len(rec.Hops))
		for i, h := range rec.Hops {
			rows[i] = hopRow{
				RecipeID:    id,
				Position:    i + 1,
				HopID:       catalogID(catalog, h.Slug),
				Name:        h.Name,
				Country:     nullString(h.Country),
				Quantity:    h.Quantity.InGrams(),
				AlphaAcids:  h.AlphaAcids,
				Form:        string(h.Form),
				Application: string(h.Application.Type),
				Duration:    h.Application.Duration,
			}
		}

		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO recipe_hop (recipe_id, position, hop_id, name, country, quantity_g,
			                        alpha_acids, form, application, duration)
			VALUES (:recipe_id, :position, :hop_id, :name, :country, :quantity_g,
			        :alpha_acids, :form, :application, :duration)`, rows); err != nil {
			return fmt.Errorf("insert hops: %w", err)
		}
	}

	if err := insertMisc(ctx, tx, id, rec.Misc); err != nil {
		return err
	}

	y := rec.Yeast

	yeasts, err := catalogIDs(ctx, tx, "yeast", []string{y.Slug}, ErrUnknownYeast)
	if err != nil {
		return err
	}

	if _, err := tx.NamedExecContext(ctx, `
		INSERT INTO recipe_yeast (recipe_id, yeast_id, name, laboratory, product, quantity_g,
		                          starter_volume_l, form, attenuation_min, attenuation_max,
		                          temperature_min_c, temperature_max_c, flocculation)
		VALUES (:recipe_id, :yeast_id, :name, :laboratory, :product, :quantity_g,
		        :starter_volume_l, :form, :attenuation_min, :attenuation_max,
		        :temperature_min_c, :temperature_max_c, :flocculation)`, yeastRow{
		RecipeID:       id,
		YeastID:        catalogID(yeasts, y.Slug),
		Name:           y.Name,
		Laboratory:     y.Laboratory,
		Product:        y.Product,
		Quantity:       nullPositive(y.Quantity.InGrams()),
		Starter:        nullPositive(y.Starter.InLiters()),
		Form:           string(y.Form),
		AttenuationMin: y.Attenuation.Min,
		AttenuationMax: y.Attenuation.Max,
		TemperatureMin: y.Temperature.Min.InCelsius(),
		TemperatureMax: y.Temperature.Max.InCelsius(),
		Flocculation:   string(y.Flocculation),
	}); err != nil {
		return fmt.Errorf("insert yeast: %w", err)
	}

	return nil
}

// insertMisc stores the misc ingredients of the recipe with the ID, in
// order.
func insertMisc(ctx context.Context, tx *sqlx.Tx, id int64, misc []recipe.Misc) error {
	if len(misc) == 0 {
		return nil
	}

	rows := make([]miscRow, len(misc))
	for i, m := range misc {
		rows[i] = newMiscRow(id, i+1, m)
	}

	if _, err := tx.NamedExecContext(ctx, `
		INSERT INTO recipe_misc (recipe_id, position, name, type, use, amount, unit, duration, notes)
		VALUES (:recipe_id, :position, :name, :type, :use, :amount, :unit, :duration, :notes)`, rows); err != nil {
		return fmt.Errorf("insert misc: %w", err)
	}

	return nil
}

// lookupStyleID returns the ID of the style with the slug, invalid for an
// empty slug, or an error wrapping [ErrUnknownStyle] if there is none.
func lookupStyleID(ctx context.Context, tx *sqlx.Tx, slug string) (sql.NullInt64, error) {
	var id sql.NullInt64
	if slug == "" {
		return id, nil
	}

	err := tx.GetContext(ctx, &id, "SELECT id FROM style WHERE slug = $1", slug)
	if errors.Is(err, sql.ErrNoRows) {
		return sql.NullInt64{}, fmt.Errorf("%w: %q", ErrUnknownStyle, slug)
	}

	if err != nil {
		return sql.NullInt64{}, fmt.Errorf("select style: %w", err)
	}

	return id, nil
}
