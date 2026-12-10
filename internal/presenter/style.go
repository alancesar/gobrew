package presenter

import (
	"gobrew/pkg/recipe/style"
)

type (
	// Style holds a beer style's BJCP identity and vital-statistics ranges,
	// shared by catalog entries and recipes.
	Style struct {
		ID              string          `json:"id"`
		Slug            string          `json:"slug"`
		Name            string          `json:"name"`
		Category        string          `json:"category"`
		OG              *Range[float64] `json:"og,omitempty"`
		FG              *Range[float64] `json:"fg,omitempty"`
		Bitterness      *Range[float64] `json:"bitterness,omitempty"`
		Color           *Range[Color]   `json:"color,omitempty"`
		AlcoholByVolume *Range[float64] `json:"alcohol_by_volume,omitempty"`
		Carbonation     *Range[float64] `json:"carbonation,omitempty"`
	}
)

// NewStyle returns the JSON representation of s.
func NewStyle(s style.Style) Style {
	return Style{
		ID:              s.ID,
		Slug:            s.Slug,
		Name:            s.Name,
		Category:        s.Category,
		OG:              densityRange(s.OG),
		FG:              densityRange(s.FG),
		Bitterness:      floatRange(s.Bitterness),
		Color:           colorRange(s.Color),
		AlcoholByVolume: floatRange(s.AlcoholByVolume),
		Carbonation:     floatRange(s.Carbonation),
	}
}
