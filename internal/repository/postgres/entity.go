package postgres

import (
	"database/sql"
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
)
