package fermentable

import (
	"math"
	"testing"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func TestList_ExpectedGravity(t *testing.T) {
	t.Parallel()

	// 10 lb at 35 PPG, mashed at 76%: 266 points.
	points266 := List{{Category: GrainCategory, PPG: 35, Quantity: mass.NewInPound(10)}}

	tests := []struct {
		name string
		fl   List
		r    GravityRequest
		want Gravity
	}{
		{
			name: "Should calculate expected gravity properly",
			fl: List{
				{
					Category: GrainCategory,
					PPG:      37,
					Quantity: mass.NewInKilogram(7),
				},
				{
					Category: GrainCategory,
					PPG:      33,
					Quantity: mass.NewInGram(700),
				},
				{
					Category: GrainCategory,
					PPG:      38,
					Quantity: mass.NewInKilogram(6),
				},
			},
			r: GravityRequest{
				Efficiency:  0.75,
				Attenuation: 0.72,
				BatchSize:   volume.NewInLiter(40),
			},
			want: Gravity{
				PostBoil: density.NewInSG(1.0798186051975123),
				Original: density.NewInSG(1.0798186051975123),
				Final:    density.NewInSG(1.0223492094553035),
			},
		},
		{
			// The roadmap's example: wort left in the kettle does not
			// concentrate the wort in the fermenter.
			name: "Should keep the kettle gravity when wort is lost after the boil",
			fl:   points266,
			r: GravityRequest{
				Efficiency:     0.76,
				Attenuation:    0.75,
				PostBoilVolume: volume.NewInUSGallon(5.5),
				BatchSize:      volume.NewInUSGallon(5),
			},
			want: Gravity{
				PostBoil: density.NewInSG(1.0483636),
				Original: density.NewInSG(1.0483636),
				Final:    density.NewInSG(1.0120909),
			},
		},
		{
			name: "Should dilute the kettle gravity when water is added after the boil",
			fl:   points266,
			r: GravityRequest{
				Efficiency:     0.76,
				Attenuation:    0.75,
				PostBoilVolume: volume.NewInUSGallon(3),
				BatchSize:      volume.NewInUSGallon(5),
			},
			want: Gravity{
				PostBoil: density.NewInSG(1.0886667),
				Original: density.NewInSG(1.0532),
				Final:    density.NewInSG(1.0133),
			},
		},
		{
			name: "Should count late additions after the boil",
			fl: append(List{
				{Category: SugarCategory, PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
			}, points266...),
			r: GravityRequest{
				Efficiency: 0.76,
				BatchSize:  volume.NewInUSGallon(5),
			},
			want: Gravity{
				PostBoil: density.NewInSG(1.0624),
				Original: density.NewInSG(1.0624),
				Final:    density.NewInSG(1.0624),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.fl.ExpectedGravity(tt.r)
			assertDensity(t, "PostBoil", got.PostBoil, tt.want.PostBoil)
			assertDensity(t, "Original", got.Original, tt.want.Original)
			assertDensity(t, "Final", got.Final, tt.want.Final)
		})
	}
}

func TestList_ExpectedPreBoilGravity(t *testing.T) {
	t.Parallel()

	type args struct {
		efficiency    float64
		wortCollected volume.Volume
	}
	tests := []struct {
		name string
		fl   List
		args args
		want density.Density
	}{
		{
			name: "Should calculate expected pre boil gravity properly",
			fl: List{
				{
					Category: GrainCategory,
					PPG:      37,
					Quantity: mass.NewInKilogram(7),
				},
				{
					Category: GrainCategory,
					PPG:      33,
					Quantity: mass.NewInGram(700),
				},
				{
					Category: GrainCategory,
					PPG:      38,
					Quantity: mass.NewInKilogram(6),
				},
			},
			args: args{
				efficiency:    0.75,
				wortCollected: volume.NewInLiter(64),
			},
			want: density.NewInSG(1.0498866282484451),
		},
		{
			name: "Should leave late additions out of the pre-boil gravity",
			fl: List{
				{Category: GrainCategory, PPG: 35, Quantity: mass.NewInPound(10)},
				{Category: SugarCategory, PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
			},
			args: args{
				efficiency:    0.76,
				wortCollected: volume.NewInUSGallon(7),
			},
			want: density.NewInSG(1.038),
		},
		{
			name: "Should count boil sugars that are not late additions",
			fl: List{
				{Category: GrainCategory, PPG: 35, Quantity: mass.NewInPound(10)},
				{Category: SugarCategory, PPG: 46, Quantity: mass.NewInPound(1)},
			},
			args: args{
				efficiency:    0.76,
				wortCollected: volume.NewInUSGallon(7),
			},
			want: density.NewInSG(1.0445714285714285),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.fl.ExpectedPreBoilGravity(tt.args.efficiency, tt.args.wortCollected); !numeric.Compare(got.InSG(), tt.want.InSG(), 9) {
				t.Errorf("ExpectedPreBoilGravity() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestList_ExpectedColor(t *testing.T) {
	t.Parallel()

	type args struct {
		batchSize volume.Volume
	}
	tests := []struct {
		name string
		fl   List
		args args
		want color.Color
	}{
		{
			name: "Should calculate expected color properly",
			fl: List{
				{
					Quantity: mass.NewInKilogram(4),
					Color:    color.NewInSRM(3),
				},
				{
					Quantity: mass.NewInKilogram(4),
					Color:    color.NewInSRM(5),
				},
				{
					Quantity: mass.NewInKilogram(2),
					Color:    color.NewInSRM(5),
				},
			},
			args: args{
				batchSize: volume.NewInLiter(40),
			},
			// Malt ratings in SRM are used as °L (Daniels): MCU =
			// (8.818 lb × 3 + 8.818 lb × 5 + 4.409 lb × 5) / 10.567 gal = 8.762,
			// SRM = 1.4922 × 8.762^0.6859 = 6.613.
			want: color.NewInSRM(6.61274297371994),
		},
		{
			// Daniels' MCU example ("Designing Great Beers", chapter 7): 5 gal
			// with 8 lb of 2.5 °L pale malt and 2 lb of 40 °L crystal gives
			// MCU 4 + 16 = 20, so SRM = 1.4922 × 20^0.6859 = 11.65.
			name: "Should use the book's MCU example",
			fl: List{
				{Quantity: mass.NewInPound(8), Color: color.NewInLovibond(2.5)},
				{Quantity: mass.NewInPound(2), Color: color.NewInLovibond(40)},
			},
			args: args{
				batchSize: volume.NewInUSGallon(5),
			},
			want: color.NewInSRM(11.6467),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.fl.ExpectedColor(tt.args.batchSize); !numeric.Compare(got.InSRM(), tt.want.InSRM(), 4) {
				t.Errorf("ExpectedColor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestList_Contributions(t *testing.T) {
	t.Parallel()

	fl := List{
		{Category: GrainCategory, PPG: 37, Quantity: mass.NewInPound(8)},
		{Category: GrainCategory, PPG: 34, Quantity: mass.NewInPound(1)},
		{Category: SugarCategory, PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
	}

	got := fl.Contributions(0.75)
	if len(got) != len(fl) {
		t.Fatalf("Contributions() len = %d, want %d", len(got), len(fl))
	}

	// 8 × 37 × 0.75 = 222, 1 × 34 × 0.75 = 25.5, 1 × 46 = 46; total 293.5.
	want := []Contribution{
		{Points: 222, WeightShare: 0.8, PointsShare: 222 / 293.5},
		{Points: 25.5, WeightShare: 0.1, PointsShare: 25.5 / 293.5},
		{Points: 46, WeightShare: 0.1, PointsShare: 46 / 293.5},
	}

	var weightSum, pointsSum float64

	for i, c := range got {
		if !numeric.Compare(c.Points, want[i].Points, 9) ||
			!numeric.Compare(c.WeightShare, want[i].WeightShare, 9) ||
			!numeric.Compare(c.PointsShare, want[i].PointsShare, 9) {
			t.Errorf("Contributions()[%d] = %+v, want %+v", i, c, want[i])
		}

		weightSum += c.WeightShare
		pointsSum += c.PointsShare
	}

	if !numeric.Compare(weightSum, 1, 9) || !numeric.Compare(pointsSum, 1, 9) {
		t.Errorf("Contributions() shares sum to %v (weight) and %v (points), want 1", weightSum, pointsSum)
	}

	// 222 points in 5 gal: 44.4 GU.
	if gu := got[0].GravityUnits(volume.NewInUSGallon(5)); !numeric.Compare(gu, 44.4, 9) {
		t.Errorf("GravityUnits() = %v, want 44.4", gu)
	}
}

func TestList_Contributions_Empty(t *testing.T) {
	t.Parallel()

	got := List{{Category: GrainCategory, PPG: 37}}.Contributions(0.75)
	if got[0] != (Contribution{}) {
		t.Errorf("Contributions() = %+v, want zero shares", got[0])
	}
}

func TestList_Efficiency(t *testing.T) {
	t.Parallel()

	fl := List{
		{Category: GrainCategory, PPG: 37, Quantity: mass.NewInPound(8)},
		{Category: GrainCategory, PPG: 34, Quantity: mass.NewInPound(1)},
		{Category: SugarCategory, PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
		{Category: SugarCategory, PPG: 40, Quantity: mass.NewInPound(0.5)},
	}

	const efficiency = 0.72

	t.Run("Should round-trip ExpectedGravity", func(t *testing.T) {
		t.Parallel()

		postBoil := volume.NewInLiter(21)
		g := fl.ExpectedGravity(GravityRequest{
			Efficiency:     efficiency,
			PostBoilVolume: postBoil,
			BatchSize:      volume.NewInLiter(19),
		})

		if got := fl.Efficiency(g.PostBoil, postBoil); !numeric.Compare(got, efficiency, 9) {
			t.Errorf("Efficiency() = %v, want %v", got, efficiency)
		}
	})

	t.Run("Should round-trip ExpectedPreBoilGravity", func(t *testing.T) {
		t.Parallel()

		collected := volume.NewInUSGallon(6.5)
		g := fl.ExpectedPreBoilGravity(efficiency, collected)

		if got := fl.PreBoilEfficiency(g, collected); !numeric.Compare(got, efficiency, 9) {
			t.Errorf("PreBoilEfficiency() = %v, want %v", got, efficiency)
		}
	})

	t.Run("Should give the roadmap's efficiency", func(t *testing.T) {
		t.Parallel()

		// 1.048 at 5.5 gal is 264 points of the 350 the malt can give.
		got := List{{Category: GrainCategory, PPG: 35, Quantity: mass.NewInPound(10)}}.
			Efficiency(density.NewInSG(1.048), volume.NewInUSGallon(5.5))
		if !numeric.Compare(got, 264.0/350, 9) {
			t.Errorf("Efficiency() = %v, want %v", got, 264.0/350)
		}
	})

	t.Run("Should be NaN with no mashed ingredients", func(t *testing.T) {
		t.Parallel()

		got := List{{PPG: 46, Quantity: mass.NewInPound(1)}}.
			Efficiency(density.NewInSG(1.010), volume.NewInUSGallon(5))
		if !math.IsNaN(got) {
			t.Errorf("Efficiency() = %v, want NaN", got)
		}
	})
}

func TestFermentable_Mashed(t *testing.T) {
	t.Parallel()

	for category, want := range map[Category]bool{
		GrainCategory:         true,
		AdjunctCategory:       true,
		DryExtractCategory:    false,
		LiquidExtractCategory: false,
		FruitCategory:         false,
		SugarCategory:         false,
		"":                    false,
	} {
		if got := (Fermentable{Category: category}).Mashed(); got != want {
			t.Errorf("Fermentable{Category: %q}.Mashed() = %v, want %v", category, got, want)
		}
	}
}

func assertDensity(t *testing.T, field string, got, want density.Density) {
	t.Helper()

	if !numeric.Compare(got.InSG(), want.InSG(), 6) {
		t.Errorf("ExpectedGravity() %s = %v, want %v", field, got.InSG(), want.InSG())
	}
}
