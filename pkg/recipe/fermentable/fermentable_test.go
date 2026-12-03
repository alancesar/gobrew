package fermentable

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"reflect"
	"testing"
)

func TestFermentableList_ExpectedGravity(t *testing.T) {
	type args struct {
		efficiency  float64
		attenuation float64
		batchSize   volume.Volume
	}
	tests := []struct {
		name   string
		fl     FermentableList
		args   args
		wantOG density.Density
		wantFG density.Density
	}{
		{
			name: "Should calculate expected gravity properly",
			fl: FermentableList{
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
			gotOG, gotFG := tt.fl.ExpectedGravity(tt.args.efficiency, tt.args.attenuation, tt.args.batchSize)
			if !reflect.DeepEqual(gotOG, tt.wantOG) {
				t.Errorf("ExpectedGravity() gotOG = %v, want %v", gotOG, tt.wantOG)
			}
			if !reflect.DeepEqual(gotFG, tt.wantFG) {
				t.Errorf("ExpectedGravity() gotFG = %v, want %v", gotFG, tt.wantFG)
			}
		})
	}
}

func TestFermentableList_ExpectedPreBoilGravity(t *testing.T) {
	type args struct {
		efficiency    float64
		wortCollected volume.Volume
	}
	tests := []struct {
		name string
		fl   FermentableList
		args args
		want density.Density
	}{
		{
			name: "Should calculate expected pre boil gravity properly",
			fl: FermentableList{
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
			if got := tt.fl.ExpectedPreBoilGravity(tt.args.efficiency, tt.args.wortCollected); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExpectedPreBoilGravity() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFermentableList_ExpectedColor(t *testing.T) {
	type args struct {
		batchSize volume.Volume
	}
	tests := []struct {
		name string
		fl   FermentableList
		args args
		want color.Color
	}{
		{
			name: "Should calculate expected color properly",
			fl: FermentableList{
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
			want: color.NewInSRM(6.018892996962753),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fl.ExpectedColor(tt.args.batchSize); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExpectedColor() = %v, want %v", got, tt.want)
			}
		})
	}
}
