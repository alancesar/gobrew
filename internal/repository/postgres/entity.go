package postgres

import (
	"database/sql"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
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
		Slug           sql.NullString  `db:"style_slug"`
		BJCPID         sql.NullString  `db:"style_bjcp_id"`
		Name           sql.NullString  `db:"style_name"`
		Category       sql.NullString  `db:"style_category"`
		OGMin          sql.NullFloat64 `db:"og_min"`
		OGMax          sql.NullFloat64 `db:"og_max"`
		FGMin          sql.NullFloat64 `db:"fg_min"`
		FGMax          sql.NullFloat64 `db:"fg_max"`
		BitternessMin  sql.NullFloat64 `db:"bitterness_min"`
		BitternessMax  sql.NullFloat64 `db:"bitterness_max"`
		ColorMin       sql.NullFloat64 `db:"color_min"`
		ColorMax       sql.NullFloat64 `db:"color_max"`
		ABVMin         sql.NullFloat64 `db:"alcohol_by_volume_min"`
		ABVMax         sql.NullFloat64 `db:"alcohol_by_volume_max"`
		CarbonationMin sql.NullFloat64 `db:"carbonation_min"`
		CarbonationMax sql.NullFloat64 `db:"carbonation_max"`
	}

	fermentableRow struct {
		RecipeID      int64          `db:"recipe_id"`
		Position      int            `db:"position"`
		FermentableID sql.NullInt64  `db:"fermentable_id"`
		Slug          sql.NullString `db:"slug"`
		Name          string         `db:"name"`
		Category      string         `db:"category"`
		Maltster      sql.NullString `db:"maltster"`
		Country       sql.NullString `db:"country"`
		Quantity      float64        `db:"quantity_g"`
		Color         float64        `db:"color"`
		PPG           float64        `db:"ppg"`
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

	// miscRow is a recipe_misc row.
	miscRow struct {
		RecipeID int64   `db:"recipe_id"`
		Position int     `db:"position"`
		Name     string  `db:"name"`
		Type     string  `db:"type"`
		Use      string  `db:"use"`
		Amount   float64 `db:"amount"`
		Unit     string  `db:"unit"`
		Duration int     `db:"duration"`
		Notes    string  `db:"notes"`
	}

	yeastRow struct {
		RecipeID       int64           `db:"recipe_id"`
		YeastID        sql.NullInt64   `db:"yeast_id"`
		Slug           sql.NullString  `db:"slug"`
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

		WortCorrection sql.NullFloat64 `db:"wort_correction"`
	}

	// stepRow is a batch_step row.
	stepRow struct {
		BatchID     int64        `db:"batch_id"`
		Stage       string       `db:"stage"`
		StartedAt   time.Time    `db:"started_at"`
		CompletedAt sql.NullTime `db:"completed_at"`
	}

	// hopAdditionRow is a batch_hop_addition row.
	hopAdditionRow struct {
		BatchID  int64     `db:"batch_id"`
		HopIndex int       `db:"hop_index"`
		AddedAt  time.Time `db:"added_at"`
	}

	// miscAdditionRow is a batch_misc_addition row.
	miscAdditionRow struct {
		BatchID   int64     `db:"batch_id"`
		MiscIndex int       `db:"misc_index"`
		AddedAt   time.Time `db:"added_at"`
	}

	// measurementRow is a batch_measurement row.
	measurementRow struct {
		ID          int64           `db:"id"`
		BatchID     int64           `db:"batch_id"`
		Stage       string          `db:"stage"`
		TakenAt     time.Time       `db:"taken_at"`
		Point       sql.NullString  `db:"point"`
		Description string          `db:"description"`
		Volume      sql.NullFloat64 `db:"volume_l"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		PH          sql.NullFloat64 `db:"ph"`
		Gravity     sql.NullFloat64 `db:"gravity"`
		GravityUnit sql.NullString  `db:"gravity_unit"`
	}

	// eventRow is a batch_event row.
	eventRow struct {
		ID          int64           `db:"id"`
		BatchID     int64           `db:"batch_id"`
		Kind        string          `db:"kind"`
		StartDay    int             `db:"start_day"`
		EndDay      int             `db:"end_day"`
		StartedAt   sql.NullTime    `db:"started_at"`
		EndedAt     sql.NullTime    `db:"ended_at"`
		Description string          `db:"description"`
		Temperature sql.NullFloat64 `db:"temperature_c"`
		HopIndex    sql.NullInt64   `db:"hop_index"`
		Yeast       sql.NullFloat64 `db:"yeast_g"`
		Generation  sql.NullInt64   `db:"generation"`
		Hydrated    bool            `db:"hydrated"`
	}

	// incidentRow is a batch_incident row.
	incidentRow struct {
		ID          int64     `db:"id"`
		BatchID     int64     `db:"batch_id"`
		Stage       string    `db:"stage"`
		OccurredAt  time.Time `db:"occurred_at"`
		Title       string    `db:"title"`
		Description string    `db:"description"`
		Severity    string    `db:"severity"`
	}

	// photoRow is a batch_incident_photo row.
	photoRow struct {
		ID          int64     `db:"id"`
		BatchID     int64     `db:"batch_id"`
		IncidentID  int64     `db:"incident_id"`
		Key         string    `db:"object_key"`
		ContentType string    `db:"content_type"`
		UploadedAt  time.Time `db:"uploaded_at"`
	}

	// carbonationRow is a batch_carbonation row.
	carbonationRow struct {
		BatchID       int64           `db:"batch_id"`
		Method        string          `db:"method"`
		Pressure      sql.NullFloat64 `db:"pressure_bar"`
		Temperature   sql.NullFloat64 `db:"temperature_c"`
		Elevation     sql.NullFloat64 `db:"elevation_m"`
		TargetVolumes sql.NullFloat64 `db:"target_volumes"`
		Sugar         sql.NullString  `db:"sugar"`
		Volume        sql.NullFloat64 `db:"volume_l"`
		Days          sql.NullInt64   `db:"days"`
	}

	// catalogStyleRow is a row of the style catalog, with its ranges in the
	// columns of styleRow.
	catalogStyleRow struct {
		styleRow
		SuggestedCategory sql.NullString `db:"suggested_category"`
		Country           sql.NullString `db:"country"`
		GlasswareSlug     sql.NullString `db:"glassware_slug"`
		GlasswareName     sql.NullString `db:"glassware_name"`
		GlasswareDefault  sql.NullBool   `db:"glassware_default"`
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
		Slug             string          `db:"slug"`
		Name             string          `db:"name"`
		Country          sql.NullString  `db:"country"`
		AltNames         textArray       `db:"alt_names"`
		AlphaLevel       sql.NullString  `db:"alpha_level"`
		AlphaAcidsMin    sql.NullFloat64 `db:"alpha_acids_min"`
		AlphaAcidsMax    sql.NullFloat64 `db:"alpha_acids_max"`
		BetaAcidsMin     sql.NullFloat64 `db:"beta_acids_min"`
		BetaAcidsMax     sql.NullFloat64 `db:"beta_acids_max"`
		Description      sql.NullString  `db:"description"`
		Purposes         textArray       `db:"purposes"`
		Flavors          textArray       `db:"flavors"`
		FlavorCategories textArray       `db:"flavor_categories"`
		Substitutes      textArray       `db:"substitutes"`
		Pairings         textArray       `db:"pairings"`
	}

	catalogFermentableRow struct {
		Slug     string         `db:"slug"`
		Name     string         `db:"name"`
		Category string         `db:"category"`
		Type     string         `db:"type"`
		Country  sql.NullString `db:"country"`
		Color    float64        `db:"color"`
		PPG      float64        `db:"ppg"`
	}

	catalogYeastRow struct {
		Slug           string          `db:"slug"`
		Name           string          `db:"name"`
		Laboratory     string          `db:"laboratory"`
		Product        sql.NullString  `db:"product"`
		Type           string          `db:"type"`
		Form           string          `db:"form"`
		TemperatureMin sql.NullFloat64 `db:"temperature_min_c"`
		TemperatureMax sql.NullFloat64 `db:"temperature_max_c"`
		AttenuationMin sql.NullFloat64 `db:"attenuation_min"`
		AttenuationMax sql.NullFloat64 `db:"attenuation_max"`
		Flocculation   sql.NullString  `db:"flocculation"`
		Tolerance      sql.NullString  `db:"alcohol_tolerance"`
		ToleranceABV   sql.NullFloat64 `db:"alcohol_tolerance_abv"`
		AltNames       textArray       `db:"alt_names"`
		Description    sql.NullString  `db:"description"`
	}

	glasswareRow struct {
		Slug    string `db:"slug"`
		Name    string `db:"name"`
		Default bool   `db:"is_default"`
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

// newMiscRow returns the row of the misc ingredient at position (from 1) of
// the recipe.
func newMiscRow(recipeID int64, position int, m recipe.Misc) miscRow {
	return miscRow{
		RecipeID: recipeID,
		Position: position,
		Name:     m.Name,
		Type:     string(m.Type),
		Use:      string(m.Use),
		Amount:   m.Amount,
		Unit:     string(m.Unit),
		Duration: m.Time,
		Notes:    m.Notes,
	}
}

// newBatchRow returns the row of b; zero dates, cost and wort correction
// factor are NULL.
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

		WortCorrection: nullPositive(b.WortCorrection),
	}
}

// newStepRow returns the row of the step of the batch; a zero completion
// time is NULL.
func newStepRow(batchID int64, s batch.StepLog) stepRow {
	return stepRow{
		BatchID:     batchID,
		Stage:       string(s.Stage),
		StartedAt:   s.StartedAt,
		CompletedAt: sql.NullTime{Time: s.CompletedAt, Valid: !s.CompletedAt.IsZero()},
	}
}

// newHopAdditionRow returns the row of the addition of the batch.
func newHopAdditionRow(batchID int64, a batch.HopAddition) hopAdditionRow {
	return hopAdditionRow{BatchID: batchID, HopIndex: a.Hop, AddedAt: a.AddedAt}
}

// newMiscAdditionRow returns the row of the addition of the batch.
func newMiscAdditionRow(batchID int64, a batch.MiscAddition) miscAdditionRow {
	return miscAdditionRow{BatchID: batchID, MiscIndex: a.Misc, AddedAt: a.AddedAt}
}

// newMeasurementRow returns the row of the measurement of the batch, in
// liters and °C; values not measured are NULL.
func newMeasurementRow(batchID int64, m batch.Measurement) measurementRow {
	row := measurementRow{
		ID:          m.ID,
		BatchID:     batchID,
		Stage:       string(m.Stage),
		TakenAt:     m.TakenAt,
		Point:       nullString(string(m.Point)),
		Description: m.Description,
	}

	if m.Volume != nil {
		row.Volume = nullFloat(m.Volume.InLiters())
	}

	if m.Temperature != nil {
		row.Temperature = nullFloat(m.Temperature.InCelsius())
	}

	if m.PH != nil {
		row.PH = nullFloat(*m.PH)
	}

	if m.Gravity != nil {
		row.Gravity = nullFloat(m.Gravity.Amount())
		row.GravityUnit = nullString(gravityUnits[m.Gravity.Unit()])
	}

	return row
}

// newEventRow returns the row of the event of the batch, in °C and grams;
// zero times and values not given are NULL.
func newEventRow(batchID int64, e batch.Event) eventRow {
	row := eventRow{
		ID:          e.ID,
		BatchID:     batchID,
		Kind:        string(e.Kind),
		StartDay:    e.StartDay,
		EndDay:      e.EndDay,
		StartedAt:   sql.NullTime{Time: e.StartedAt, Valid: !e.StartedAt.IsZero()},
		EndedAt:     sql.NullTime{Time: e.EndedAt, Valid: !e.EndedAt.IsZero()},
		Description: e.Description,
		Yeast:       nullPositive(e.Quantity.InGrams()),
		Generation:  nullPositiveInt(int64(e.Generation)),
		Hydrated:    e.Hydrated,
	}

	if e.Temperature != nil {
		row.Temperature = nullFloat(e.Temperature.InCelsius())
	}

	if e.Hop != nil {
		row.HopIndex = sql.NullInt64{Int64: int64(*e.Hop), Valid: true}
	}

	return row
}

// newIncidentRow returns the row of the incident of the batch, without its
// photos.
func newIncidentRow(batchID int64, i batch.Incident) incidentRow {
	return incidentRow{
		ID:          i.ID,
		BatchID:     batchID,
		Stage:       string(i.Stage),
		OccurredAt:  i.OccurredAt,
		Title:       i.Title,
		Description: i.Description,
		Severity:    string(i.Severity),
	}
}

// newPhotoRow returns the row of the photo of the incident of the batch.
func newPhotoRow(batchID, incidentID int64, p batch.Photo) photoRow {
	return photoRow{
		ID:          p.ID,
		BatchID:     batchID,
		IncidentID:  incidentID,
		Key:         p.Key,
		ContentType: p.ContentType,
		UploadedAt:  p.UploadedAt,
	}
}

// newCarbonationRow returns the row of the carbonation of the batch, in bar,
// °C, meters and liters; omitted values and zero days are NULL.
func newCarbonationRow(batchID int64, c batch.Carbonation) carbonationRow {
	row := carbonationRow{
		BatchID: batchID,
		Method:  string(c.Method),
		Sugar:   nullString(c.Sugar.String()),
		Days:    nullPositiveInt(int64(c.Days)),
	}

	if c.Pressure != nil {
		row.Pressure = nullFloat(c.Pressure.InBar())
	}

	if c.Temperature != nil {
		row.Temperature = nullFloat(c.Temperature.InCelsius())
	}

	if c.Elevation != nil {
		row.Elevation = nullFloat(*c.Elevation)
	}

	if c.TargetVolumes != nil {
		row.TargetVolumes = nullFloat(*c.TargetVolumes)
	}

	if c.Volume != nil {
		row.Volume = nullFloat(c.Volume.InLiters())
	}

	return row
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

	if r.CarbonationMin.Valid && r.CarbonationMax.Valid {
		s.Carbonation = &style.Range[float64]{Min: r.CarbonationMin.Float64, Max: r.CarbonationMax.Float64}
	}

	return s
}

func (r fermentableRow) toDomain() recipe.Fermentable {
	return recipe.Fermentable{
		Slug:         r.Slug.String,
		Name:         r.Name,
		Maltster:     r.Maltster.String,
		Country:      r.Country.String,
		Category:     fermentable.Category(r.Category),
		Quantity:     mass.NewInGram(r.Quantity),
		Color:        color.NewInLovibond(r.Color),
		PPG:          r.PPG,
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

func (r miscRow) toDomain() recipe.Misc {
	return recipe.Misc{
		Name:   r.Name,
		Type:   recipe.MiscType(r.Type),
		Use:    recipe.MiscUse(r.Use),
		Amount: r.Amount,
		Unit:   recipe.MiscUnit(r.Unit),
		Time:   r.Duration,
		Notes:  r.Notes,
	}
}

func (r yeastRow) toDomain() recipe.Yeast {
	y := recipe.Yeast{
		Slug:        r.Slug.String,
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

		WortCorrection: r.WortCorrection.Float64,
	}
}

func (r stepRow) toDomain() batch.StepLog {
	s := batch.StepLog{Stage: batch.Stage(r.Stage), StartedAt: r.StartedAt}
	if r.CompletedAt.Valid {
		s.CompletedAt = r.CompletedAt.Time
	}

	return s
}

func (r hopAdditionRow) toDomain() batch.HopAddition {
	return batch.HopAddition{Hop: r.HopIndex, AddedAt: r.AddedAt}
}

func (r miscAdditionRow) toDomain() batch.MiscAddition {
	return batch.MiscAddition{Misc: r.MiscIndex, AddedAt: r.AddedAt}
}

func (r measurementRow) toDomain() batch.Measurement {
	m := batch.Measurement{
		ID:          r.ID,
		Stage:       batch.Stage(r.Stage),
		TakenAt:     r.TakenAt,
		Point:       batch.Point(r.Point.String),
		Description: r.Description,
	}

	if r.Volume.Valid {
		v := volume.NewInLiter(r.Volume.Float64)
		m.Volume = &v
	}

	if r.Temperature.Valid {
		t := temperature.NewInCelsius(r.Temperature.Float64)
		m.Temperature = &t
	}

	if r.PH.Valid {
		m.PH = &r.PH.Float64
	}

	if r.Gravity.Valid {
		unit := density.SG
		if r.GravityUnit.String == brixUnit {
			unit = density.Brix
		}

		g := density.New(r.Gravity.Float64, unit)
		m.Gravity = &g
	}

	return m
}

func (r eventRow) toDomain() batch.Event {
	e := batch.Event{
		ID:          r.ID,
		Kind:        batch.EventKind(r.Kind),
		StartDay:    r.StartDay,
		EndDay:      r.EndDay,
		StartedAt:   r.StartedAt.Time,
		EndedAt:     r.EndedAt.Time,
		Description: r.Description,
		Generation:  int(r.Generation.Int64),
		Hydrated:    r.Hydrated,
	}

	if r.Temperature.Valid {
		t := temperature.NewInCelsius(r.Temperature.Float64)
		e.Temperature = &t
	}

	if r.HopIndex.Valid {
		i := int(r.HopIndex.Int64)
		e.Hop = &i
	}

	if r.Yeast.Valid {
		e.Quantity = mass.NewInGram(r.Yeast.Float64)
	}

	return e
}

func (r incidentRow) toDomain() batch.Incident {
	return batch.Incident{
		ID:          r.ID,
		Stage:       batch.Stage(r.Stage),
		OccurredAt:  r.OccurredAt,
		Title:       r.Title,
		Description: r.Description,
		Severity:    batch.Severity(r.Severity),
	}
}

func (r photoRow) toDomain() batch.Photo {
	return batch.Photo{ID: r.ID, Key: r.Key, ContentType: r.ContentType, UploadedAt: r.UploadedAt}
}

func (r carbonationRow) toDomain() batch.Carbonation {
	c := batch.Carbonation{
		Method: batch.CarbonationMethod(r.Method),
		Days:   int(r.Days.Int64),
	}

	if r.Pressure.Valid {
		p := pressure.NewInBar(r.Pressure.Float64)
		c.Pressure = &p
	}

	if r.Temperature.Valid {
		t := temperature.NewInCelsius(r.Temperature.Float64)
		c.Temperature = &t
	}

	if r.Elevation.Valid {
		c.Elevation = &r.Elevation.Float64
	}

	if r.TargetVolumes.Valid {
		c.TargetVolumes = &r.TargetVolumes.Float64
	}

	if r.Sugar.Valid {
		if s, err := carbonation.ParseSugar(r.Sugar.String); err == nil {
			c.Sugar = s
		}
	}

	if r.Volume.Valid {
		v := volume.NewInLiter(r.Volume.Float64)
		c.Volume = &v
	}

	return c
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
		s.Glassware = &catalog.Glassware{
			Slug:    r.GlasswareSlug.String,
			Name:    r.GlasswareName.String,
			Default: r.GlasswareDefault.Bool,
		}
	}

	return s
}

func (r catalogHopRow) toDomain() catalog.Hop {
	flavors := make([]catalog.Flavor, len(r.Flavors))
	for i, name := range r.Flavors {
		flavors[i] = catalog.Flavor{Name: name, Category: r.FlavorCategories[i]}
	}

	return catalog.Hop{
		Slug:        r.Slug,
		Name:        r.Name,
		Country:     r.Country.String,
		AltNames:    r.AltNames,
		AlphaLevel:  r.AlphaLevel.String,
		AlphaAcids:  rangeOf(r.AlphaAcidsMin, r.AlphaAcidsMax),
		BetaAcids:   rangeOf(r.BetaAcidsMin, r.BetaAcidsMax),
		Description: r.Description.String,
		Purposes:    r.Purposes,
		Flavors:     flavors,
		Substitutes: r.Substitutes,
		Pairings:    r.Pairings,
	}
}

func (r catalogFermentableRow) toDomain() catalog.Fermentable {
	return catalog.Fermentable{
		Slug:     r.Slug,
		Name:     r.Name,
		Category: fermentable.Category(r.Category),
		Type:     r.Type,
		Country:  r.Country.String,
		Color:    color.NewInLovibond(r.Color),
		PPG:      r.PPG,
	}
}

func (r catalogYeastRow) toDomain() catalog.Yeast {
	y := catalog.Yeast{
		Slug:             r.Slug,
		Name:             r.Name,
		Laboratory:       r.Laboratory,
		Product:          r.Product.String,
		Type:             r.Type,
		Form:             yeast.Form(r.Form),
		Flocculation:     yeast.Flocculation(r.Flocculation.String),
		AlcoholTolerance: r.Tolerance.String,
		AltNames:         r.AltNames,
		Description:      r.Description.String,
	}

	if r.ToleranceABV.Valid {
		y.AlcoholToleranceABV = &r.ToleranceABV.Float64
	}

	if r.TemperatureMin.Valid && r.TemperatureMax.Valid {
		y.Temperature = &yeast.TemperatureRange{
			Min: temperature.NewInCelsius(r.TemperatureMin.Float64),
			Max: temperature.NewInCelsius(r.TemperatureMax.Float64),
		}
	}

	if r.AttenuationMin.Valid && r.AttenuationMax.Valid {
		y.Attenuation = &yeast.AttenuationRange{Min: r.AttenuationMin.Float64, Max: r.AttenuationMax.Float64}
	}

	return y
}

func (r glasswareRow) toDomain() catalog.Glassware {
	return catalog.Glassware{Slug: r.Slug, Name: r.Name, Default: r.Default}
}
