package postgres

import (
	"database/sql"

	"gobrew/pkg/batch"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

type (
	// equipmentRow is the batch values of an equipment_profile or recipe row.
	equipmentRow struct {
		BatchSize        float64         `db:"batch_size_l"`
		PreBoilVolume    float64         `db:"pre_boil_volume_l"`
		PostBoilVolume   sql.NullFloat64 `db:"post_boil_volume_l"`
		Efficiency       float64         `db:"efficiency"`
		BoilTime         int             `db:"boil_time_min"`
		BitternessMethod string          `db:"bitterness_method"`
		Elevation        float64         `db:"elevation_m"`
	}

	profileRow struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
		equipmentRow
	}

	recipeRow struct {
		ID int64 `db:"id"`
		// OriginID is NULL in version 1 when inserted, and read as the
		// first version's ID.
		OriginID    sql.NullInt64  `db:"origin_id"`
		Version     int            `db:"version"`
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

	batchRow struct {
		ID          int64        `db:"id"`
		RecipeID    int64        `db:"recipe_id"`
		Number      int          `db:"number"`
		PlannedOn   sql.NullTime `db:"planned_on"`
		BrewedOn    sql.NullTime `db:"brewed_on"`
		PackagedOn  sql.NullTime `db:"packaged_on"`
		CompletedOn sql.NullTime `db:"completed_on"`
		Notes       string       `db:"notes"`

		IngredientsBought bool          `db:"ingredients_bought"`
		StarterReady      bool          `db:"starter_ready"`
		EstimatedCost     sql.NullInt64 `db:"estimated_cost_cents"`
	}

	// catalogStyleRow is a row of the style catalog, with its ranges in the
	// columns of styleRow.
	catalogStyleRow struct {
		styleRow
		SuggestedCategory sql.NullString `db:"suggested_category"`
		Country           sql.NullString `db:"country"`
		GlasswareSlug     sql.NullString `db:"glassware_slug"`
		GlasswareName     sql.NullString `db:"glassware_name"`
		Tags              textArray      `db:"tags"`
		Examples          textArray      `db:"commercial_examples"`

		VitalStatisticsNotes      sql.NullString `db:"vital_statistics_notes"`
		OverallImpression         string         `db:"overall_impression"`
		Aroma                     string         `db:"aroma"`
		Appearance                string         `db:"appearance"`
		Flavor                    string         `db:"flavor"`
		Mouthfeel                 string         `db:"mouthfeel"`
		Comments                  sql.NullString `db:"comments"`
		History                   sql.NullString `db:"history"`
		CharacteristicIngredients sql.NullString `db:"characteristic_ingredients"`
		StyleComparison           sql.NullString `db:"style_comparison"`
		Introduction              sql.NullString `db:"introduction"`
		EntryInstructions         sql.NullString `db:"entry_instructions"`
	}

	catalogHopRow struct {
		Slug            string          `db:"slug"`
		Name            string          `db:"name"`
		Country         sql.NullString  `db:"country"`
		AlphaAcidsMin   sql.NullFloat64 `db:"alpha_acids_min"`
		AlphaAcidsMax   sql.NullFloat64 `db:"alpha_acids_max"`
		BetaAcidsMin    sql.NullFloat64 `db:"beta_acids_min"`
		BetaAcidsMax    sql.NullFloat64 `db:"beta_acids_max"`
		Description     string          `db:"description"`
		Purposes        textArray       `db:"purposes"`
		Characteristics textArray       `db:"characteristics"`
		Substitutes     textArray       `db:"substitutes"`
	}

	catalogFermentableRow struct {
		Slug     string         `db:"slug"`
		Name     string         `db:"name"`
		Category string         `db:"category"`
		Type     string         `db:"type"`
		Country  sql.NullString `db:"country"`
		Color    float64        `db:"color"`
		PPG      float64        `db:"ppg"`
		Mashed   bool           `db:"mashed"`
	}

	glasswareRow struct {
		Slug string `db:"slug"`
		Name string `db:"name"`
	}
)

func newEquipmentRow(p equipment.Profile) equipmentRow {
	return equipmentRow{
		BatchSize:        p.BatchSize.InLiters(),
		PreBoilVolume:    p.PreBoilVolume.InLiters(),
		PostBoilVolume:   nullPositive(p.PostBoilVolume.InLiters()),
		Efficiency:       p.Efficiency,
		BoilTime:         p.BoilTime,
		BitternessMethod: string(p.BitternessMethod),
		Elevation:        p.ElevationInMeters,
	}
}

// newRecipeRow returns the recipe row of rec, with styleID as its style.
func newRecipeRow(rec recipe.Recipe, styleID sql.NullInt64) recipeRow {
	return recipeRow{
		Name:         rec.Name,
		Notes:        rec.Notes,
		StyleID:      styleID,
		ProfileID:    sql.NullInt64{Int64: rec.Equipment.ID, Valid: rec.Equipment.ID != 0},
		equipmentRow: newEquipmentRow(rec.Equipment),
	}
}

// newBatchRow returns the row of b; zero dates and cost are NULL.
func newBatchRow(b batch.Batch) batchRow {
	return batchRow{
		ID:          b.ID,
		RecipeID:    b.RecipeID,
		Number:      b.Number,
		PlannedOn:   nullDate(b.PlannedOn),
		BrewedOn:    nullDate(b.BrewedOn),
		PackagedOn:  nullDate(b.PackagedOn),
		CompletedOn: nullDate(b.CompletedOn),
		Notes:       b.Notes,

		IngredientsBought: b.IngredientsBought,
		StarterReady:      b.StarterReady,
		EstimatedCost:     nullPositiveInt(b.EstimatedCost),
	}
}

func (r equipmentRow) toDomain(id int64, name string) equipment.Profile {
	p := equipment.Profile{
		ID:                id,
		Name:              name,
		BatchSize:         volume.NewInLiter(r.BatchSize),
		PreBoilVolume:     volume.NewInLiter(r.PreBoilVolume),
		Efficiency:        r.Efficiency,
		BoilTime:          r.BoilTime,
		BitternessMethod:  hop.Method(r.BitternessMethod),
		ElevationInMeters: r.Elevation,
	}

	if r.PostBoilVolume.Valid {
		p.PostBoilVolume = volume.NewInLiter(r.PostBoilVolume.Float64)
	}

	return p
}

func (r styleRow) toDomain() style.Style {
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

func (r fermentableRow) toDomain() recipe.Fermentable {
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

func (r hopRow) toDomain() recipe.Hop {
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

func (r yeastRow) toDomain() recipe.Yeast {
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

func (r batchRow) toDomain() batch.Batch {
	return batch.Batch{
		ID:          r.ID,
		RecipeID:    r.RecipeID,
		Number:      r.Number,
		PlannedOn:   dateOf(r.PlannedOn),
		BrewedOn:    dateOf(r.BrewedOn),
		PackagedOn:  dateOf(r.PackagedOn),
		CompletedOn: dateOf(r.CompletedOn),
		Notes:       r.Notes,

		IngredientsBought: r.IngredientsBought,
		StarterReady:      r.StarterReady,
		EstimatedCost:     r.EstimatedCost.Int64,
	}
}

func (r catalogStyleRow) toDomain() catalog.Style {
	s := catalog.Style{
		Style:              r.styleRow.toDomain(),
		SuggestedCategory:  r.SuggestedCategory.String,
		Country:            r.Country.String,
		Tags:               r.Tags,
		CommercialExamples: r.Examples,

		VitalStatisticsNotes:      r.VitalStatisticsNotes.String,
		OverallImpression:         r.OverallImpression,
		Aroma:                     r.Aroma,
		Appearance:                r.Appearance,
		Flavor:                    r.Flavor,
		Mouthfeel:                 r.Mouthfeel,
		Comments:                  r.Comments.String,
		History:                   r.History.String,
		CharacteristicIngredients: r.CharacteristicIngredients.String,
		StyleComparison:           r.StyleComparison.String,
		Introduction:              r.Introduction.String,
		EntryInstructions:         r.EntryInstructions.String,
	}

	if r.GlasswareSlug.Valid {
		s.Glassware = &catalog.Glassware{Slug: r.GlasswareSlug.String, Name: r.GlasswareName.String}
	}

	return s
}

func (r catalogHopRow) toDomain() catalog.Hop {
	return catalog.Hop{
		Slug:            r.Slug,
		Name:            r.Name,
		Country:         r.Country.String,
		AlphaAcids:      rangeOf(r.AlphaAcidsMin, r.AlphaAcidsMax),
		BetaAcids:       rangeOf(r.BetaAcidsMin, r.BetaAcidsMax),
		Description:     r.Description,
		Purposes:        r.Purposes,
		Characteristics: r.Characteristics,
		Substitutes:     r.Substitutes,
	}
}

func (r catalogFermentableRow) toDomain() catalog.Fermentable {
	return catalog.Fermentable{
		Slug:     r.Slug,
		Name:     r.Name,
		Category: r.Category,
		Type:     r.Type,
		Country:  r.Country.String,
		Color:    color.NewInLovibond(r.Color),
		PPG:      r.PPG,
		Mashed:   r.Mashed,
	}
}

func (r glasswareRow) toDomain() catalog.Glassware {
	return catalog.Glassware{Slug: r.Slug, Name: r.Name}
}
