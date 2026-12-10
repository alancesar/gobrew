package presenter_test

import (
	"testing"

	"gobrew/internal/presenter"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

func TestSlice(t *testing.T) {
	t.Parallel()

	t.Run("nil becomes empty non-nil slice", func(t *testing.T) {
		t.Parallel()

		got := presenter.Slice[int, int](nil, func(v int) int { return v })
		if got == nil || len(got) != 0 {
			t.Errorf("got %#v, want []int{}", got)
		}
	})

	t.Run("maps each element in order", func(t *testing.T) {
		t.Parallel()

		got := presenter.Slice([]int{1, 2, 3}, func(v int) int { return v * 2 })
		if len(got) != 3 || got[0] != 2 || got[1] != 4 || got[2] != 6 {
			t.Errorf("got %v, want [2 4 6]", got)
		}
	})
}

func TestNewColor(t *testing.T) {
	t.Parallel()

	got := presenter.NewColor(color.NewInSRM(8))
	if got.SRM != 8 || got.Hex != "#EA8F00" || got.EBC <= 15 {
		t.Errorf("NewColor(8 SRM) = %+v, want SRM=8 EBC≈15.76 Hex=#EA8F00", got)
	}
}

func TestNewStyle(t *testing.T) {
	t.Parallel()

	got := presenter.NewStyle(style.Style{
		ID:              "18B",
		Slug:            "american-pale-ale",
		Name:            "American Pale Ale",
		Category:        "Pale American Ale",
		OG:              &style.Range[density.Density]{Min: density.NewInSG(1.045), Max: density.NewInSG(1.060)},
		Color:           &style.Range[color.Color]{Min: color.NewInSRM(5), Max: color.NewInSRM(10)},
		AlcoholByVolume: &style.Range[float64]{Min: 0.045, Max: 0.062},
	})

	if got.ID != "18B" || got.OG == nil || got.OG.Min != 1.045 || got.Color == nil || got.Color.Min.Hex != "#FBB123" {
		t.Errorf("NewStyle() = %+v", got)
	}

	if got.FG != nil || got.Bitterness != nil || got.Carbonation != nil {
		t.Errorf("unset ranges should stay nil: %+v", got)
	}
}

func TestNewCatalogStyle(t *testing.T) {
	t.Parallel()

	got := presenter.NewCatalogStyle(catalog.Style{
		ID:        "18B",
		Slug:      "american-pale-ale",
		Glassware: &catalog.Glassware{Slug: "pint", Name: "Pint"},
	})
	if got.Glassware == nil || got.Glassware.Slug != "pint" || got.Tags == nil || got.CommercialExamples == nil {
		t.Errorf("NewCatalogStyle() = %+v", got)
	}
}

func TestNewCatalogHop(t *testing.T) {
	t.Parallel()

	got := presenter.NewCatalogHop(catalog.Hop{
		Slug:    "cascade",
		Name:    "Cascade",
		Flavors: []catalog.Flavor{{Name: "Grapefruit", Category: "Citrus"}},
	})

	if got.AltNames == nil || got.Purposes == nil || got.Substitutes == nil || got.Pairings == nil || len(got.Flavors) != 1 {
		t.Errorf("NewCatalogHop() = %+v", got)
	}
}

func TestNewCatalogFermentable(t *testing.T) {
	t.Parallel()

	got := presenter.NewCatalogFermentable(catalog.Fermentable{
		Slug:     "crystal-40",
		Category: fermentable.GrainCategory,
		Color:    color.NewInLovibond(40),
		PPG:      34,
	})

	if got.ColorLovibond != 40 || got.PPG != 34 {
		t.Errorf("NewCatalogFermentable() = %+v", got)
	}
}

func TestNewCatalogYeast(t *testing.T) {
	t.Parallel()

	got := presenter.NewCatalogYeast(catalog.Yeast{
		Slug:        "us-05",
		Temperature: &yeast.TemperatureRange{Min: temperature.NewInFahrenheit(59), Max: temperature.NewInFahrenheit(77)},
		Attenuation: &yeast.AttenuationRange{Min: 0.78, Max: 0.82},
	})

	if got.TemperatureC == nil || got.TemperatureC.Min != 15 || got.TemperatureC.Max != 25 || got.AltNames == nil {
		t.Errorf("NewCatalogYeast() = %+v", got)
	}
}
