package fermentable

import (
	"testing"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func TestList_ExpectedGravity(t *testing.T) {
	t.Parallel()

	type args struct {
		efficiency  float64
		attenuation float64
		batchSize   volume.Volume
	}
	tests := []struct {
		name   string
		fl     List
		args   args
		wantOG density.Density
		wantFG density.Density
	}{
		{
			name: "Should calculate expected gravity properly",
			fl: List{
				{
					PPG:      37,
					Quantity: mass.NewInKilogram(7),
					Mashed:   true,
				},
				{
					PPG:      33,
					Quantity: mass.NewInGram(700),
					Mashed:   true,
				},
				{
					PPG:      38,
					Quantity: mass.NewInKilogram(6),
					Mashed:   true,
				},
			},
			args: args{
				efficiency:  0.75,
				attenuation: 0.72,
				batchSize:   volume.NewInLiter(40),
			},
			wantOG: density.NewInSG(1.0798186051975123),
			wantFG: density.NewInSG(1.0223492094553035),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotOG, gotFG := tt.fl.ExpectedGravity(tt.args.efficiency, tt.args.attenuation, tt.args.batchSize)
			if gotOG != tt.wantOG {
				t.Errorf("ExpectedGravity() gotOG = %v, want %v", gotOG, tt.wantOG)
			}
			if gotFG != tt.wantFG {
				t.Errorf("ExpectedGravity() gotFG = %v, want %v", gotFG, tt.wantFG)
			}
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
					PPG:      37,
					Quantity: mass.NewInKilogram(7),
					Mashed:   true,
				},
				{
					PPG:      33,
					Quantity: mass.NewInGram(700),
					Mashed:   true,
				},
				{
					PPG:      38,
					Quantity: mass.NewInKilogram(6),
					Mashed:   true,
				},
			},
			args: args{
				efficiency:    0.75,
				wortCollected: volume.NewInLiter(64),
			},
			want: density.NewInSG(1.0498866282484451),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.fl.ExpectedPreBoilGravity(tt.args.efficiency, tt.args.wortCollected); got != tt.want {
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
