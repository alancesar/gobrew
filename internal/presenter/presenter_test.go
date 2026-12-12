package presenter_test

import (
	"testing"
	"time"

	"gobrew/internal/presenter"
	"gobrew/pkg/batch"
	"gobrew/pkg/catalog"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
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

func TestNewEquipmentProfile(t *testing.T) {
	t.Parallel()

	got := presenter.NewEquipmentProfile(equipment.Profile{
		ID:                3,
		Name:              "BIAB",
		BatchSize:         volume.NewInUSGallon(5),
		PreBoilVolume:     volume.NewInLiter(28),
		Efficiency:        0.72,
		BoilTime:          60,
		BitternessMethod:  hop.GaretzMethod,
		ElevationInMeters: 760,
	})

	if got.ID != 3 || got.BatchSizeL < 18.9 || got.BatchSizeL > 19 || got.PreBoilVolumeL != 28 ||
		got.PostBoilVolumeL != 0 || got.BitternessMethod != "garetz" || got.ElevationM != 760 {
		t.Errorf("NewEquipmentProfile() = %+v", got)
	}
}

func TestNewRecipe(t *testing.T) {
	t.Parallel()

	r := paleAle()
	r.ID, r.Origin, r.Version = 7, 7, 1
	r.Style = style.Style{
		ID:   "18B",
		Slug: "american-pale-ale",
		Name: "American Pale Ale",
		OG:   &style.Range[density.Density]{Min: density.NewInSG(1.045), Max: density.NewInSG(1.060)},
	}

	got := presenter.NewRecipe(r)

	if got.ID != 7 || got.OriginID != 7 || got.Version != 1 || got.Style == nil || got.Style.Slug != "american-pale-ale" {
		t.Fatalf("NewRecipe() = %+v", got)
	}

	if len(got.Fermentables) != 1 || got.Fermentables[0].QuantityG != 5000 || got.Fermentables[0].ColorLovibond != 3 {
		t.Errorf("fermentables = %+v, want 5000 g at 3 °L", got.Fermentables)
	}

	if got.Misc == nil || len(got.Misc) != 0 {
		t.Errorf("misc = %#v, want []", got.Misc)
	}

	if got.Yeast.AttenuationMin != 0.78 || got.Yeast.TemperatureMinC != 18 || got.Yeast.Form != "dry" {
		t.Errorf("yeast = %+v", got.Yeast)
	}

	if got.Stats == nil {
		t.Fatal("stats = nil, want the estimated statistics")
	}

	assertStats(t, *got.Stats)
}

func TestNewRecipe_WithoutStyle(t *testing.T) {
	t.Parallel()

	got := presenter.NewRecipe(paleAle())
	if got.Style != nil || got.Stats == nil || got.Stats.Style.OG != "unknown" {
		t.Errorf("NewRecipe() style = %+v, stats = %+v; want no style and unknown verdicts", got.Style, got.Stats)
	}

	invalid := paleAle()
	invalid.Name = ""

	if got := presenter.NewRecipe(invalid); got.Stats != nil {
		t.Errorf("NewRecipe(invalid) stats = %+v, want none", got.Stats)
	}
}

func TestNewBatch(t *testing.T) {
	t.Parallel()

	today := time.Date(2026, time.December, 17, 15, 0, 0, 0, time.UTC)
	b := batch.Batch{
		ID:            4,
		RecipeID:      7,
		Number:        2,
		PlannedOn:     time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC),
		BrewedOn:      time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC),
		EstimatedCost: 12000,
	}

	t.Run("derives status and day", func(t *testing.T) {
		t.Parallel()

		assertFermenting(t, presenter.NewBatch(b, today, nil))
	})

	t.Run("planned has no day", func(t *testing.T) {
		t.Parallel()

		got := presenter.NewBatch(batch.Batch{RecipeID: 7}, today, nil)
		if got.Status != "planned" || got.Day != nil {
			t.Errorf("status = %q, day = %v; want planned, none", got.Status, got.Day)
		}
	})

	t.Run("with checklist", func(t *testing.T) {
		t.Parallel()

		r := paleAle()
		r.Style = style.Style{Slug: "american-pale-ale", Name: "American Pale Ale"}

		assertChecklist(t, presenter.NewBatch(b, today, &r))
	})
}

func TestNewReport_BrewDay(t *testing.T) {
	t.Parallel()

	preBoil := volume.NewInLiter(27)
	og := density.NewInSG(1.052)
	eff := 0.74

	got := presenter.NewReport(batch.Report{Brew: batch.BrewReport{
		Steps: []batch.StepState{{
			Stage:     batch.MashStage,
			StartedAt: time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC),
			Status:    batch.CurrentStep,
		}},
		Elapsed:         time.Hour,
		Boil:            []batch.BoilAddition{{Ingredient: batch.HopIngredient, Index: 1, Minute: 60}},
		PreBoilVolume:   batch.Comparison[volume.Volume]{Planned: volume.NewInLiter(28), Actual: &preBoil},
		OriginalGravity: batch.Comparison[density.Density]{Planned: density.NewInSG(1.050), Actual: &og},
		Efficiency:      &eff,
		Pending:         []batch.Point{batch.FermenterPoint},
	}})

	assertBrewSteps(t, got.Brew)
	assertBrewValues(t, got.Brew)
}

func TestNewReport_Empty(t *testing.T) {
	t.Parallel()

	got := presenter.NewReport(batch.Report{})
	if got.Brew.Steps == nil || got.Brew.Boil == nil || got.Brew.Pending == nil {
		t.Errorf("lists must render as [], got %+v", got.Brew)
	}

	if got.Brew.Efficiency != nil {
		t.Errorf("efficiency = %v, want nil", *got.Brew.Efficiency)
	}
}

func TestNewMeasurement(t *testing.T) {
	t.Parallel()

	temp := temperature.NewInFahrenheit(32)
	sg := density.NewInSG(1.012)

	got := presenter.NewMeasurement(batch.Measurement{
		ID: 3, Stage: batch.FermentationStage, TakenAt: time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC),
		Temperature: &temp, Gravity: &sg,
	})

	if got.TemperatureC == nil || *got.TemperatureC != 0 {
		t.Errorf("temperature = %v, want 0 °C", got.TemperatureC)
	}

	if got.Gravity == nil || *got.Gravity != 1.012 || got.GravityUnit != "sg" || got.VolumeL != nil {
		t.Errorf("measurement = %+v", got)
	}
}

func assertFermenting(t *testing.T, got presenter.Batch) {
	t.Helper()

	if got.Status != "fermenting" || got.Day == nil || *got.Day != 3 {
		t.Errorf("status = %q, day = %v; want fermenting, 3", got.Status, got.Day)
	}

	if got.BrewedOn != "2026-12-14" || got.PackagedOn != "" || got.Checklist != nil {
		t.Errorf("NewBatch() = %+v, want dates as days, no packaging date and no checklist", got)
	}
}

func assertChecklist(t *testing.T, got presenter.Batch) {
	t.Helper()

	if got.Checklist == nil || got.Checklist.Total != 4 || got.Checklist.Done != 3 || len(got.Checklist.Items) != 4 {
		t.Fatalf("checklist = %+v, want 3 of 4 done", got.Checklist)
	}

	if starter := got.Checklist.Items[2]; starter.Item != "starter" || !starter.Done || !starter.NotNeeded {
		t.Errorf("starter = %+v, want done and not needed for a dry yeast", starter)
	}
}

func assertStats(t *testing.T, s presenter.RecipeStats) {
	t.Helper()

	if s.OG < 1.045 || s.OG > 1.052 || s.FG >= s.OG || s.ABV <= 0 {
		t.Errorf("stats = %+v, want OG about 1.048, FG below it and ABV above 0", s)
	}

	if len(s.IBUPerHop) != 2 || s.IBUPerHop[0] <= 0 || s.IBUPerHop[1] != 0 || s.IBU != s.IBUPerHop[0] {
		t.Errorf("IBU = %v, per hop = %v, want a boil addition and a dry hop of 0", s.IBU, s.IBUPerHop)
	}

	if len(s.Contributions) != 1 || s.Contributions[0].WeightShare != 1 || s.Contributions[0].GravityUnits < 45 {
		t.Errorf("contributions = %+v", s.Contributions)
	}

	if s.Style.OG != "within" || s.Style.FG != "unknown" || !s.Style.InStyle {
		t.Errorf("style verdict = %+v, want OG within, FG unknown", s.Style)
	}
}

// paleAle is a valid single-malt recipe with a boil hop and a dry hop.

func paleAle() recipe.Recipe {
	return recipe.Recipe{
		Name: "Pale Ale",
		Equipment: equipment.Profile{
			Name:             "BIAB",
			BatchSize:        volume.NewInLiter(23),
			PreBoilVolume:    volume.NewInLiter(28),
			Efficiency:       0.72,
			BoilTime:         60,
			BitternessMethod: hop.TinsethMethod,
		},
		Fermentables: []recipe.Fermentable{{
			Name:     "Pale Ale",
			Category: fermentable.GrainCategory,
			Quantity: mass.NewInKilogram(5),
			Color:    color.NewInLovibond(3),
			PPG:      37,
		}},
		Hops: []recipe.Hop{
			{Name: "Cascade",
				Quantity:    mass.NewInGram(30),
				AlphaAcids:  0.06,
				Form:        hop.PelletHopForm,
				Application: hop.Application{Type: hop.BoilApplication, Duration: 60}},
			{Name: "Cascade",
				Quantity:    mass.NewInGram(50),
				AlphaAcids:  0.06,
				Form:        hop.PelletHopForm,
				Application: hop.Application{Type: hop.DryHoppingApplication, Duration: 3}},
		},
		Yeast: recipe.Yeast{
			Name: "US-05",
			Yeast: yeast.Yeast{
				Form:         yeast.DryForm,
				Attenuation:  yeast.AttenuationRange{Min: 0.78, Max: 0.82},
				Temperature:  yeast.TemperatureRange{Min: temperature.NewInCelsius(18), Max: temperature.NewInCelsius(22)},
				Flocculation: yeast.MediumFlocculation,
			},
		},
	}
}

func assertBrewSteps(t *testing.T, brew presenter.BrewReport) {
	t.Helper()

	if len(brew.Steps) != 1 || brew.Steps[0].Status != "current" ||
		brew.Steps[0].StartedAt != "2026-12-14T09:00:00Z" || brew.Steps[0].CompletedAt != "" {
		t.Errorf("steps = %+v", brew.Steps)
	}

	if len(brew.Boil) != 1 || brew.Boil[0].Ingredient != "hop" || brew.Boil[0].AddedAt != "" {
		t.Errorf("boil = %+v", brew.Boil)
	}
}

func assertBrewValues(t *testing.T, brew presenter.BrewReport) {
	t.Helper()

	if brew.ElapsedSeconds != 3600 || brew.Efficiency == nil || *brew.Efficiency != 0.74 {
		t.Errorf("elapsed %d efficiency %v", brew.ElapsedSeconds, brew.Efficiency)
	}

	if brew.PreBoilVolume.Planned != 28 || brew.PreBoilVolume.Actual == nil || *brew.PreBoilVolume.Actual != 27 {
		t.Errorf("pre-boil volume = %+v", brew.PreBoilVolume)
	}

	if brew.PostBoilVolume.Actual != nil || brew.OG.Actual == nil || *brew.OG.Actual != 1.052 {
		t.Errorf("post-boil %+v og %+v", brew.PostBoilVolume, brew.OG)
	}

	if len(brew.Pending) != 1 || brew.Pending[0] != "fermenter" {
		t.Errorf("pending = %v", brew.Pending)
	}
}
