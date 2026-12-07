package recipe_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/alcohol"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

func TestRecipe_Stats(t *testing.T) {
	t.Parallel()

	r := paleDoQuintal()

	got, err := r.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	fl := fermentable.List{}
	for _, f := range r.Fermentables {
		fl = append(fl, f.Fermentable)
	}

	hops := hop.Hops{}
	for _, h := range r.Hops {
		hops = append(hops, h.Hop)
	}

	eq := r.Equipment
	gravity := fl.ExpectedGravity(fermentable.GravityRequest{
		Efficiency: eq.Efficiency, Attenuation: 0.80, BatchSize: eq.BatchSize,
	})

	bitterness, err := hops.ExpectedBitterness(hop.BitternessRequest{
		WortGravity: gravity.PostBoil, WortVolume: eq.BatchSize, BatchSize: eq.BatchSize, Method: hop.TinsethMethod,
	})
	if err != nil {
		t.Fatalf("ExpectedBitterness() error = %v", err)
	}

	strength := alcohol.CalculateStrength(gravity.Original, gravity.Final)
	beerColor := fl.ExpectedColor(eq.BatchSize)

	want := recipe.Stats{
		Gravity:        gravity,
		PreBoilGravity: fl.ExpectedPreBoilGravity(eq.Efficiency, eq.PreBoilVolume),
		Strength:       strength,
		Bitterness:     bitterness,
		Color:          beerColor,
		BUGU:           hop.BUGU(bitterness.Total(), gravity.Original),
		Contributions:  fl.Contributions(eq.Efficiency),
		Style: r.Style.Check(style.Stats{
			OG: gravity.Original, FG: gravity.Final, Bitterness: bitterness.Total(),
			Color: beerColor, AlcoholByVolume: strength.AlcoholByVolume,
		}),
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Stats() = %+v, want %+v", got, want)
	}

	if og := got.Gravity.Original.InSG(); math.Abs(og-1.049) > 0.005 {
		t.Errorf("OG = %.3f, want about 1.049", og)
	}

	if dry := got.Bitterness.Additions[3]; dry != 0 {
		t.Errorf("dry hop bitterness = %v, want 0", dry)
	}

	if got.Style.OG != style.Within {
		t.Errorf("Style.OG = %v, want within", got.Style.OG)
	}
}

func TestRecipe_Stats_noStyle(t *testing.T) {
	t.Parallel()

	r := paleDoQuintal()
	r.Style = style.Style{}

	got, err := r.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if want := (style.Result{}); got.Style != want {
		t.Errorf("Style = %+v, want every verdict unknown", got.Style)
	}
}

// TestRecipe_Stats_garetz checks that a recipe without a post-boil volume
// gives finite Garetz values: the end-of-boil volume falls back to the batch
// size.
func TestRecipe_Stats_garetz(t *testing.T) {
	t.Parallel()

	r := paleDoQuintal()
	r.Equipment.BitternessMethod = hop.GaretzMethod
	r.Equipment.ElevationInMeters = 760

	got, err := r.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if ibu := got.Bitterness.Total(); math.IsNaN(ibu) || math.IsInf(ibu, 0) || ibu <= 0 {
		t.Errorf("Garetz IBU = %v, want a positive finite value", ibu)
	}
}

func TestRecipe_Stats_postBoilVolume(t *testing.T) {
	t.Parallel()

	r := paleDoQuintal()
	r.Equipment.PostBoilVolume = volume.NewInLiter(25)

	got, err := r.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	// 25 l at the end of the boil, 23 l in the fermenter: the 2 l lost after
	// the boil leave the gravity unchanged.
	if pb, og := got.Gravity.PostBoil.InSG(), got.Gravity.Original.InSG(); pb != og {
		t.Errorf("PostBoil = %v, OG = %v, want equal", pb, og)
	}

	base, err := paleDoQuintal().Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if got.Gravity.Original.InSG() >= base.Gravity.Original.InSG() {
		t.Errorf("OG with 25 l post-boil = %v, want below the 23 l one, %v",
			got.Gravity.Original, base.Gravity.Original)
	}
}

func TestRecipe_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		edit    func(*recipe.Recipe)
		wantErr error
	}{
		{name: "valid", edit: func(*recipe.Recipe) {}},
		{
			name:    "no name",
			edit:    func(r *recipe.Recipe) { r.Name = "" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "no fermentables",
			edit:    func(r *recipe.Recipe) { r.Fermentables = nil },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown fermentable category",
			edit:    func(r *recipe.Recipe) { r.Fermentables[0].Category = "Spice" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "zero fermentable quantity",
			edit:    func(r *recipe.Recipe) { r.Fermentables[0].Quantity = mass.Mass{} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "negative PPG",
			edit:    func(r *recipe.Recipe) { r.Fermentables[0].PPG = -1 },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "empty country",
			edit: func(r *recipe.Recipe) { r.Fermentables[0].Country = "" },
		},
		{
			name:    "two-letter fermentable country",
			edit:    func(r *recipe.Recipe) { r.Fermentables[0].Country = "GB" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "lower-case hop country",
			edit:    func(r *recipe.Recipe) { r.Hops[0].Country = "deu" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "alpha acids as a percentage",
			edit:    func(r *recipe.Recipe) { r.Hops[0].AlphaAcids = 12 },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "boil addition longer than the boil",
			edit:    func(r *recipe.Recipe) { r.Hops[0].Application.Duration = 90 },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "dry hop longer than the boil",
			edit:    func(r *recipe.Recipe) { r.Hops[3].Application.Duration = 90 },
			wantErr: nil,
		},
		{
			name:    "unknown hop form",
			edit:    func(r *recipe.Recipe) { r.Hops[0].Form = "cryo" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown application",
			edit:    func(r *recipe.Recipe) { r.Hops[0].Application.Type = "whirlpool" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "attenuation as a percentage",
			edit:    func(r *recipe.Recipe) { r.Yeast.Attenuation = yeast.AttenuationRange{Min: 78, Max: 82} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "attenuation range reversed",
			edit:    func(r *recipe.Recipe) { r.Yeast.Attenuation = yeast.AttenuationRange{Min: 0.82, Max: 0.78} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "temperature range reversed",
			edit: func(r *recipe.Recipe) {
				r.Yeast.Temperature = yeast.TemperatureRange{Min: temperature.NewInCelsius(22), Max: temperature.NewInCelsius(18)}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown yeast form",
			edit:    func(r *recipe.Recipe) { r.Yeast.Form = "" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown flocculation",
			edit:    func(r *recipe.Recipe) { r.Yeast.Flocculation = "medium-high" },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "invalid equipment",
			edit:    func(r *recipe.Recipe) { r.Equipment.Efficiency = 0 },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name: "misc of every use",
			edit: func(r *recipe.Recipe) {
				r.Misc = []recipe.Misc{
					misc(recipe.WaterAgentMisc, recipe.MashMisc, recipe.GramMisc, 60),
					misc(recipe.FiningMisc, recipe.BoilMisc, recipe.ItemMisc, 15),
					misc(recipe.OtherMisc, recipe.PrimaryMisc, recipe.GramMisc, 3),
					misc(recipe.FlavorMisc, recipe.SecondaryMisc, recipe.GramMisc, 7),
					misc(recipe.SpiceMisc, recipe.BottlingMisc, recipe.MilliliterMisc, 0),
				}
			},
		},
		{
			name: "misc without a name",
			edit: func(r *recipe.Recipe) {
				r.Misc = []recipe.Misc{{Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc}}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown misc type",
			edit:    func(r *recipe.Recipe) { r.Misc = []recipe.Misc{misc("salt", recipe.MashMisc, recipe.GramMisc, 60)} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown misc use",
			edit:    func(r *recipe.Recipe) { r.Misc = []recipe.Misc{misc(recipe.FiningMisc, "kettle", recipe.ItemMisc, 15)} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name:    "unknown misc unit",
			edit:    func(r *recipe.Recipe) { r.Misc = []recipe.Misc{misc(recipe.FiningMisc, recipe.BoilMisc, "tsp", 15)} },
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "zero misc amount",
			edit: func(r *recipe.Recipe) {
				m := misc(recipe.FiningMisc, recipe.BoilMisc, recipe.ItemMisc, 15)
				m.Amount = 0
				r.Misc = []recipe.Misc{m}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "negative misc time",
			edit: func(r *recipe.Recipe) {
				r.Misc = []recipe.Misc{misc(recipe.OtherMisc, recipe.PrimaryMisc, recipe.GramMisc, -1)}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "misc boiled longer than the boil",
			edit: func(r *recipe.Recipe) {
				r.Misc = []recipe.Misc{misc(recipe.FiningMisc, recipe.BoilMisc, recipe.ItemMisc, 90)}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
		{
			name: "bottling misc with a time",
			edit: func(r *recipe.Recipe) {
				r.Misc = []recipe.Misc{misc(recipe.SpiceMisc, recipe.BottlingMisc, recipe.GramMisc, 2)}
			},
			wantErr: recipe.ErrInvalidRecipe,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := paleDoQuintal()
			tt.edit(&r)

			err := r.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}

				return
			}

			if !errors.Is(err, tt.wantErr) || !errors.Is(err, recipe.ErrInvalidRecipe) {
				t.Errorf("Validate() error = %v, want %v and %v", err, tt.wantErr, recipe.ErrInvalidRecipe)
			}

			if _, statsErr := r.Stats(); !errors.Is(statsErr, recipe.ErrInvalidRecipe) {
				t.Errorf("Stats() error = %v, want %v", statsErr, recipe.ErrInvalidRecipe)
			}
		})
	}
}

// misc returns one unit of a misc ingredient.
func misc(kind recipe.MiscType, use recipe.MiscUse, unit recipe.MiscUnit, duration int) recipe.Misc {
	return recipe.Misc{Name: string(kind), Type: kind, Use: use, Amount: 1, Unit: unit, Time: duration}
}

func malt(name, maltster, country string, kg, lovibond, ppg float64) recipe.Fermentable {
	return recipe.Fermentable{
		Name:     name,
		Maltster: maltster,
		Country:  country,
		Category: fermentable.GrainCategory,
		Quantity: mass.NewInKilogram(kg),
		Color:    color.NewInLovibond(lovibond),
		PPG:      ppg,
	}
}

func hopAddition(name, country string, grams, alpha float64, app hop.ApplicationType, duration int) recipe.Hop {
	return recipe.Hop{
		Name:        name,
		Country:     country,
		Quantity:    mass.NewInGram(grams),
		AlphaAcids:  alpha,
		Form:        hop.PelletHopForm,
		Application: hop.Application{Type: app, Duration: duration},
	}
}

// paleDoQuintal is the American Pale Ale of the recipe dashboard wireframe.
func paleDoQuintal() recipe.Recipe {
	return recipe.Recipe{
		Name: "Pale do Quintal",
		Style: style.Style{
			ID:              "18B",
			Name:            "American Pale Ale",
			OG:              &style.Range[density.Density]{Min: density.NewInSG(1.045), Max: density.NewInSG(1.060)},
			FG:              &style.Range[density.Density]{Min: density.NewInSG(1.010), Max: density.NewInSG(1.015)},
			Bitterness:      &style.Range[float64]{Min: 30, Max: 50},
			Color:           &style.Range[color.Color]{Min: color.NewInSRM(5), Max: color.NewInSRM(10)},
			AlcoholByVolume: &style.Range[float64]{Min: 0.045, Max: 0.062},
		},
		Equipment: equipment.Profile{
			Name:             "Panela única 40 L · BIAB",
			BatchSize:        volume.NewInLiter(23),
			PreBoilVolume:    volume.NewInLiter(28),
			Efficiency:       0.72,
			BoilTime:         60,
			BitternessMethod: hop.TinsethMethod,
		},
		Fermentables: []recipe.Fermentable{
			malt("Pale Ale", "Crisp", "GBR", 4.5, 3, 37),
			malt("Crystal 40", "Briess", "USA", 0.4, 40, 34),
			malt("Carahell", "Weyermann", "DEU", 0.25, 10, 35),
		},
		Hops: []recipe.Hop{
			hopAddition("Magnum", "DEU", 20, 0.12, hop.BoilApplication, 60),
			hopAddition("Cascade", "USA", 25, 0.055, hop.BoilApplication, 15),
			hopAddition("Cascade", "USA", 30, 0.055, hop.BoilApplication, 5),
			hopAddition("Cascade", "USA", 50, 0.055, hop.DryHoppingApplication, 4),
		},
		Yeast: recipe.Yeast{
			Name:         "SafAle American Ale",
			Laboratory:   "Fermentis",
			Product:      "US-05",
			Quantity:     mass.NewInGram(23),
			Form:         yeast.DryForm,
			Attenuation:  yeast.AttenuationRange{Min: 0.78, Max: 0.82},
			Temperature:  yeast.TemperatureRange{Min: temperature.NewInCelsius(18), Max: temperature.NewInCelsius(22)},
			Flocculation: yeast.MediumFlocculation,
		},
	}
}

// TestRecipe_Stats checks that Stats feeds the recipe to the subpackages: it
// must equal the direct calls on the same inputs.
