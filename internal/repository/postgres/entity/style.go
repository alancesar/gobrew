package entity

import (
	"database/sql"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/style"
)

type (
	// Style holds the style identity and vital-statistics range columns joined
	// onto recipe and catalog style queries.
	Style struct {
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
)

func (s Style) toDomain() style.Style {
	if !s.Slug.Valid {
		return style.Style{}
	}

	d := style.Style{
		ID:       s.BJCPID.String,
		Slug:     s.Slug.String,
		Name:     s.Name.String,
		Category: s.Category.String,
	}

	if s.OGMin.Valid && s.OGMax.Valid {
		d.OG = &style.Range[density.Density]{Min: density.NewInSG(s.OGMin.Float64), Max: density.NewInSG(s.OGMax.Float64)}
	}

	if s.FGMin.Valid && s.FGMax.Valid {
		d.FG = &style.Range[density.Density]{Min: density.NewInSG(s.FGMin.Float64), Max: density.NewInSG(s.FGMax.Float64)}
	}

	if s.BitternessMin.Valid && s.BitternessMax.Valid {
		d.Bitterness = &style.Range[float64]{Min: s.BitternessMin.Float64, Max: s.BitternessMax.Float64}
	}

	if s.ColorMin.Valid && s.ColorMax.Valid {
		d.Color = &style.Range[color.Color]{Min: color.NewInSRM(s.ColorMin.Float64), Max: color.NewInSRM(s.ColorMax.Float64)}
	}

	if s.ABVMin.Valid && s.ABVMax.Valid {
		d.AlcoholByVolume = &style.Range[float64]{Min: s.ABVMin.Float64, Max: s.ABVMax.Float64}
	}

	if s.CarbonationMin.Valid && s.CarbonationMax.Valid {
		d.Carbonation = &style.Range[float64]{Min: s.CarbonationMin.Float64, Max: s.CarbonationMax.Float64}
	}

	return d
}
