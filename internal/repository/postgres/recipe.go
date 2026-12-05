package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

const (
	selectRecipe = `
SELECT r.id, r.name, r.notes, r.style_id, r.equipment_profile_id,
       ep.name AS equipment_profile_name,
       r.batch_size_l, r.pre_boil_volume_l, r.post_boil_volume_l, r.efficiency,
       r.boil_time_min, r.bitterness_method, r.elevation_m,
       s.slug AS style_slug, s.bjcp_id AS style_bjcp_id, s.name AS style_name,
       sc.name AS style_category,
       s.og_min, s.og_max, s.fg_min, s.fg_max, s.bitterness_min, s.bitterness_max,
       s.color_min, s.color_max, s.alcohol_by_volume_min, s.alcohol_by_volume_max
FROM recipe r
LEFT JOIN equipment_profile ep ON ep.id = r.equipment_profile_id
LEFT JOIN style s ON s.id = r.style_id
LEFT JOIN style_category sc ON sc.id = s.category_id`
)

// Errors returned, wrapped, by [RecipeRepository.Create] and
// [RecipeRepository.Update] when no catalog entry has the slug of the
// recipe's style, fermentable or hop.
var (
	ErrUnknownStyle       = errors.New("unknown style")
	ErrUnknownFermentable = errors.New("unknown fermentable")
	ErrUnknownHop         = errors.New("unknown hop")
)

type (
	recipeRow struct {
		ID          int64          `db:"id"`
		Name        string         `db:"name"`
		Notes       string         `db:"notes"`
		StyleID     sql.NullInt64  `db:"style_id"`
		ProfileID   sql.NullInt64  `db:"equipment_profile_id"`
		ProfileName sql.NullString `db:"equipment_profile_name"`
		equipmentRow
		styleRow
	}

	styleRow struct {
		Slug          sql.NullString  `db:"style_slug"`
		BJCPID        sql.NullString  `db:"style_bjcp_id"`
		Name          sql.NullString  `db:"style_name"`
		Category      sql.NullString  `db:"style_category"`
		OGMin         sql.NullFloat64 `db:"og_min"`
		OGMax         sql.NullFloat64 `db:"og_max"`
		FGMin         sql.NullFloat64 `db:"fg_min"`
		FGMax         sql.NullFloat64 `db:"fg_max"`
		BitternessMin sql.NullFloat64 `db:"bitterness_min"`
		BitternessMax sql.NullFloat64 `db:"bitterness_max"`
		ColorMin      sql.NullFloat64 `db:"color_min"`
		ColorMax      sql.NullFloat64 `db:"color_max"`
		ABVMin        sql.NullFloat64 `db:"alcohol_by_volume_min"`
		ABVMax        sql.NullFloat64 `db:"alcohol_by_volume_max"`
	}

	fermentableRow struct {
		RecipeID      int64          `db:"recipe_id"`
		Position      int            `db:"position"`
		FermentableID sql.NullInt64  `db:"fermentable_id"`
		Slug          sql.NullString `db:"slug"`
		Name          string         `db:"name"`
		Maltster      sql.NullString `db:"maltster"`
		Country       sql.NullString `db:"country"`
		Quantity      float64        `db:"quantity_g"`
		Color         float64        `db:"color"`
		PPG           float64        `db:"ppg"`
		Mashed        bool           `db:"mashed"`
		LateAddition  bool           `db:"late_addition"`
	}

	hopRow struct {
		RecipeID    int64          `db:"recipe_id"`
		Position    int            `db:"position"`
		HopID       sql.NullInt64  `db:"hop_id"`
		Slug        sql.NullString `db:"slug"`
		Name        string         `db:"name"`
		Country     sql.NullString `db:"country"`
		Quantity    float64        `db:"quantity_g"`
		AlphaAcids  float64        `db:"alpha_acids"`
		Form        string         `db:"form"`
		Application string         `db:"application"`
		Duration    int            `db:"duration"`
	}

	yeastRow struct {
		RecipeID       int64           `db:"recipe_id"`
		Name           string          `db:"name"`
		Laboratory     string          `db:"laboratory"`
		Product        string          `db:"product"`
		Quantity       sql.NullFloat64 `db:"quantity_g"`
		Starter        sql.NullFloat64 `db:"starter_volume_l"`
		Form           string          `db:"form"`
		AttenuationMin float64         `db:"attenuation_min"`
		AttenuationMax float64         `db:"attenuation_max"`
		TemperatureMin float64         `db:"temperature_min_c"`
		TemperatureMax float64         `db:"temperature_max_c"`
		Flocculation   string          `db:"flocculation"`
	}

	// RecipeRepository stores recipes in the recipe, recipe_fermentable,
	// recipe_hop and recipe_yeast tables.
	RecipeRepository struct {
		db *sqlx.DB
	}
)

// NewRecipeRepository returns the repository on db.
func NewRecipeRepository(db *sqlx.DB) *RecipeRepository {
	return &RecipeRepository{db: db}
}

// newRecipeRow returns the recipe row of rec, with the ID of its style.
func newRecipeRow(ctx context.Context, tx *sqlx.Tx, rec recipe.Recipe) (recipeRow, error) {
	row := recipeRow{
		Name:         rec.Name,
		Notes:        rec.Notes,
		ProfileID:    sql.NullInt64{Int64: rec.Equipment.ID, Valid: rec.Equipment.ID != 0},
		equipmentRow: newEquipmentRow(rec.Equipment),
	}

	if rec.Style.Slug == "" {
		return row, nil
	}

	err := tx.GetContext(ctx, &row.StyleID, "SELECT id FROM style WHERE slug = $1", rec.Style.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return recipeRow{}, fmt.Errorf("%w: %q", ErrUnknownStyle, rec.Style.Slug)
	}

	if err != nil {
		return recipeRow{}, fmt.Errorf("select style: %w", err)
	}

	return row, nil
}

// Create stores the recipe and its ingredients in one transaction, ignoring
// its ID, and returns the new ID. The style, fermentables and hops are
// looked up by their slug (an error wrapping [ErrUnknownStyle],
// [ErrUnknownFermentable] or [ErrUnknownHop] if missing); an empty slug
// stores none. Equipment.ID, when not zero, is the profile the recipe came
// from.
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

	row, err := newRecipeRow(ctx, tx, rec)
	if err != nil {
		return 0, err
	}

	query, args, err := tx.BindNamed(`
		INSERT INTO recipe (name, style_id, equipment_profile_id, batch_size_l, pre_boil_volume_l,
		                    post_boil_volume_l, efficiency, boil_time_min, bitterness_method,
		                    elevation_m, notes)
		VALUES (:name, :style_id, :equipment_profile_id, :batch_size_l, :pre_boil_volume_l,
		        :post_boil_volume_l, :efficiency, :boil_time_min, :bitterness_method,
		        :elevation_m, :notes)
		RETURNING id`, row)
	if err != nil {
		return 0, fmt.Errorf("bind recipe: %w", err)
	}

	if err = tx.GetContext(ctx, &id, query, args...); err != nil {
		return 0, fmt.Errorf("insert recipe: %w", err)
	}

	if err = insertIngredients(ctx, tx, id, rec); err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return id, nil
}

// Update replaces the recipe with the ID of rec and its ingredients in one
// transaction, or returns an error wrapping [usecase.ErrNotFound]. Slugs are
// looked up as in [RecipeRepository.Create].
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

	row, err := newRecipeRow(ctx, tx, rec)
	if err != nil {
		return err
	}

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

	for _, table := range []string{"recipe_fermentable", "recipe_hop", "recipe_yeast"} {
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
// returns an error wrapping [usecase.ErrNotFound].
func (r *RecipeRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM recipe WHERE id = $1", id)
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

// List returns every recipe, ordered by ID.
func (r *RecipeRepository) List(ctx context.Context) ([]recipe.Recipe, error) {
	var rows []recipeRow
	if err := r.db.SelectContext(ctx, &rows, selectRecipe+" ORDER BY r.id"); err != nil {
		return nil, fmt.Errorf("select recipes: %w", err)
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
			Name:      row.Name,
			Style:     row.style(),
			Equipment: row.profile(row.ProfileID.Int64, row.ProfileName.String),
			Notes:     row.Notes,
		}
		index[row.ID] = &recipes[i]
		ids[i] = row.ID
	}

	var fermentables []fermentableRow
	if err := r.selectIn(ctx, &fermentables, `
		SELECT rf.recipe_id, rf.position, f.slug, rf.name, rf.maltster, rf.country, rf.quantity_g,
		       rf.color, rf.ppg, rf.mashed, rf.late_addition
		FROM recipe_fermentable rf
		LEFT JOIN fermentable f ON f.id = rf.fermentable_id
		WHERE rf.recipe_id IN (?) ORDER BY rf.recipe_id, rf.position`, ids); err != nil {
		return nil, fmt.Errorf("select fermentables: %w", err)
	}

	for _, f := range fermentables {
		rec := index[f.RecipeID]
		rec.Fermentables = append(rec.Fermentables, f.fermentable())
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
		rec.Hops = append(rec.Hops, h.hop())
	}

	var yeasts []yeastRow
	if err := r.selectIn(ctx, &yeasts, `
		SELECT recipe_id, name, laboratory, product, quantity_g, starter_volume_l, form,
		       attenuation_min, attenuation_max, temperature_min_c, temperature_max_c, flocculation
		FROM recipe_yeast WHERE recipe_id IN (?)`, ids); err != nil {
		return nil, fmt.Errorf("select yeasts: %w", err)
	}

	for _, y := range yeasts {
		index[y.RecipeID].Yeast = y.yeast()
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

func (r styleRow) style() style.Style {
	if !r.Slug.Valid {
		return style.Style{}
	}

	s := style.Style{
		ID:       r.BJCPID.String,
		Slug:     r.Slug.String,
		Name:     r.Name.String,
		Category: r.Category.String,
	}

	if r.OGMin.Valid && r.OGMax.Valid {
		s.OG = &style.Range[density.Density]{Min: density.NewInSG(r.OGMin.Float64), Max: density.NewInSG(r.OGMax.Float64)}
	}

	if r.FGMin.Valid && r.FGMax.Valid {
		s.FG = &style.Range[density.Density]{Min: density.NewInSG(r.FGMin.Float64), Max: density.NewInSG(r.FGMax.Float64)}
	}

	if r.BitternessMin.Valid && r.BitternessMax.Valid {
		s.Bitterness = &style.Range[float64]{Min: r.BitternessMin.Float64, Max: r.BitternessMax.Float64}
	}

	if r.ColorMin.Valid && r.ColorMax.Valid {
		s.Color = &style.Range[color.Color]{Min: color.NewInSRM(r.ColorMin.Float64), Max: color.NewInSRM(r.ColorMax.Float64)}
	}

	if r.ABVMin.Valid && r.ABVMax.Valid {
		s.AlcoholByVolume = &style.Range[float64]{Min: r.ABVMin.Float64, Max: r.ABVMax.Float64}
	}

	return s
}

func (r fermentableRow) fermentable() recipe.Fermentable {
	return recipe.Fermentable{
		Slug:         r.Slug.String,
		Name:         r.Name,
		Maltster:     r.Maltster.String,
		Country:      r.Country.String,
		Quantity:     mass.NewInGram(r.Quantity),
		Color:        color.NewInLovibond(r.Color),
		PPG:          r.PPG,
		Mashed:       r.Mashed,
		LateAddition: r.LateAddition,
	}
}

func (r hopRow) hop() recipe.Hop {
	return recipe.Hop{
		Slug:       r.Slug.String,
		Name:       r.Name,
		Country:    r.Country.String,
		Quantity:   mass.NewInGram(r.Quantity),
		AlphaAcids: r.AlphaAcids,
		Form:       hop.Form(r.Form),
		Application: hop.Application{
			Type:     hop.ApplicationType(r.Application),
			Duration: r.Duration,
		},
	}
}

func (r yeastRow) yeast() recipe.Yeast {
	y := recipe.Yeast{
		Name:        r.Name,
		Laboratory:  r.Laboratory,
		Product:     r.Product,
		Form:        yeast.Form(r.Form),
		Attenuation: yeast.AttenuationRange{Min: r.AttenuationMin, Max: r.AttenuationMax},
		Temperature: yeast.TemperatureRange{
			Min: temperature.NewInCelsius(r.TemperatureMin),
			Max: temperature.NewInCelsius(r.TemperatureMax),
		},
		Flocculation: yeast.Flocculation(r.Flocculation),
	}

	if r.Quantity.Valid {
		y.Quantity = mass.NewInGram(r.Quantity.Float64)
	}

	if r.Starter.Valid {
		y.Starter = volume.NewInLiter(r.Starter.Float64)
	}

	return y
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
				Maltster:      nullString(f.Maltster),
				Country:       nullString(f.Country),
				Quantity:      f.Quantity.InGrams(),
				Color:         f.Color.InLovibond(),
				PPG:           f.PPG,
				Mashed:        f.Mashed,
				LateAddition:  f.LateAddition,
			}
		}

		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO recipe_fermentable (recipe_id, position, fermentable_id, name, maltster, country,
			                                quantity_g, color, ppg, mashed, late_addition)
			VALUES (:recipe_id, :position, :fermentable_id, :name, :maltster, :country,
			        :quantity_g, :color, :ppg, :mashed, :late_addition)`, rows); err != nil {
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

	y := rec.Yeast
	if _, err := tx.NamedExecContext(ctx, `
		INSERT INTO recipe_yeast (recipe_id, name, laboratory, product, quantity_g, starter_volume_l,
		                          form, attenuation_min, attenuation_max,
		                          temperature_min_c, temperature_max_c, flocculation)
		VALUES (:recipe_id, :name, :laboratory, :product, :quantity_g, :starter_volume_l,
		        :form, :attenuation_min, :attenuation_max,
		        :temperature_min_c, :temperature_max_c, :flocculation)`, yeastRow{
		RecipeID:       id,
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
