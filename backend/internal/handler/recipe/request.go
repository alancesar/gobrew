package recipe

import (
	"gobrew/internal/handler/equipment"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

type (
	// request is the JSON body of a recipe. The style and the ingredients
	// that come from the catalog are referred to by slug; masses are in
	// grams, volumes in liters, temperatures in °C and fractions decimal.
	request struct {
		Name         string                   `json:"name"`
		StyleSlug    string                   `json:"style_slug"`
		Equipment    equipment.ProfileRequest `json:"equipment"`
		Fermentables []fermentableRequest     `json:"fermentables"`
		Hops         []hopRequest             `json:"hops"`
		Misc         []miscRequest            `json:"misc"`
		Yeast        yeastRequest             `json:"yeast"`
		Notes        string                   `json:"notes"`
	}

	fermentableRequest struct {
		Slug          string  `json:"slug"`
		Name          string  `json:"name"`
		Maltster      string  `json:"maltster"`
		Country       string  `json:"country"`
		Category      string  `json:"category"`
		QuantityG     float64 `json:"quantity_g"`
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
		LateAddition  bool    `json:"late_addition"`
	}

	hopRequest struct {
		Slug        string  `json:"slug"`
		Name        string  `json:"name"`
		Country     string  `json:"country"`
		QuantityG   float64 `json:"quantity_g"`
		AlphaAcids  float64 `json:"alpha_acids"`
		Form        string  `json:"form"`
		Application string  `json:"application"`
		Duration    int     `json:"duration"`
	}

	miscRequest struct {
		Name   string  `json:"name"`
		Type   string  `json:"type"`
		Use    string  `json:"use"`
		Amount float64 `json:"amount"`
		Unit   string  `json:"unit"`
		Time   int     `json:"time"`
		Notes  string  `json:"notes"`
	}

	yeastRequest struct {
		Slug            string  `json:"slug"`
		Name            string  `json:"name"`
		Laboratory      string  `json:"laboratory"`
		Product         string  `json:"product"`
		QuantityG       float64 `json:"quantity_g"`
		StarterVolumeL  float64 `json:"starter_volume_l"`
		Form            string  `json:"form"`
		AttenuationMin  float64 `json:"attenuation_min"`
		AttenuationMax  float64 `json:"attenuation_max"`
		TemperatureMinC float64 `json:"temperature_min_c"`
		TemperatureMaxC float64 `json:"temperature_max_c"`
		Flocculation    string  `json:"flocculation"`
	}
)

// toDomain returns the recipe the request describes. The style is only its
// slug: the repository finds it in the catalog.
func (q request) toDomain() recipe.Recipe {
	return recipe.Recipe{
		Name:         q.Name,
		Style:        style.Style{Slug: q.StyleSlug},
		Equipment:    q.Equipment.ToDomain(),
		Fermentables: convert(q.Fermentables, fermentableRequest.toDomain),
		Hops:         convert(q.Hops, hopRequest.toDomain),
		Misc:         convert(q.Misc, miscRequest.toDomain),
		Yeast:        q.Yeast.toDomain(),
		Notes:        q.Notes,
	}
}

func (f fermentableRequest) toDomain() recipe.Fermentable {
	return recipe.Fermentable{
		Slug:         f.Slug,
		Name:         f.Name,
		Maltster:     f.Maltster,
		Country:      f.Country,
		Category:     fermentable.Category(f.Category),
		Quantity:     mass.NewInGram(f.QuantityG),
		Color:        color.NewInLovibond(f.ColorLovibond),
		PPG:          f.PPG,
		LateAddition: f.LateAddition,
	}
}

func (h hopRequest) toDomain() recipe.Hop {
	return recipe.Hop{
		Slug:       h.Slug,
		Name:       h.Name,
		Country:    h.Country,
		Quantity:   mass.NewInGram(h.QuantityG),
		AlphaAcids: h.AlphaAcids,
		Form:       hop.Form(h.Form),
		Application: hop.Application{
			Type:     hop.ApplicationType(h.Application),
			Duration: h.Duration,
		},
	}
}

func (m miscRequest) toDomain() recipe.Misc {
	return recipe.Misc{
		Name:   m.Name,
		Type:   recipe.MiscType(m.Type),
		Use:    recipe.MiscUse(m.Use),
		Amount: m.Amount,
		Unit:   recipe.MiscUnit(m.Unit),
		Time:   m.Time,
		Notes:  m.Notes,
	}
}

func (y yeastRequest) toDomain() recipe.Yeast {
	return recipe.Yeast{
		Slug:       y.Slug,
		Name:       y.Name,
		Laboratory: y.Laboratory,
		Product:    y.Product,
		Quantity:   mass.NewInGram(y.QuantityG),
		Starter:    volume.NewInLiter(y.StarterVolumeL),
		Form:       yeast.Form(y.Form),
		Attenuation: yeast.AttenuationRange{
			Min: y.AttenuationMin,
			Max: y.AttenuationMax,
		},
		Temperature: yeast.TemperatureRange{
			Min: temperature.NewInCelsius(y.TemperatureMinC),
			Max: temperature.NewInCelsius(y.TemperatureMaxC),
		},
		Flocculation: yeast.Flocculation(y.Flocculation),
	}
}

// convert returns the conversion of every item, in order.
func convert[In, Out any](items []In, toDomain func(In) Out) []Out {
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = toDomain(item)
	}

	return out
}
