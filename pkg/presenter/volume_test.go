package presenter

import (
	"reflect"
	"testing"

	"github.com/go-playground/validator/v10"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func TestVolume_ToDomain(t *testing.T) {
	tests := []struct {
		name  string
		input Volume
		want  volume.Volume
	}{
		{
			name:  "Should map gal to US gallon",
			input: Volume{Unit: "gal", Amount: 5},
			want:  volume.NewInUSGallon(5),
		},
		{
			name:  "Should map imp_gal to imperial gallon",
			input: Volume{Unit: "imp_gal", Amount: 5},
			want:  volume.NewInGallon(5),
		},
		{
			name:  "Should map l to liter",
			input: Volume{Unit: "l", Amount: 20},
			want:  volume.NewInLiter(20),
		},
		{
			name:  "Should map fl_oz to US fluid ounce",
			input: Volume{Unit: "fl_oz", Amount: 2},
			want:  volume.New(2, volume.USOunce),
		},
		{
			name:  "Should map qt to US quart",
			input: Volume{Unit: "qt", Amount: 2},
			want:  volume.New(2, volume.USQuart),
		},
		{
			name:  "Should map pt to US pint",
			input: Volume{Unit: "pt", Amount: 2},
			want:  volume.New(2, volume.USPint),
		},
		{
			name:  "Should map imp_fl_oz to imperial fluid ounce",
			input: Volume{Unit: "imp_fl_oz", Amount: 2},
			want:  volume.New(2, volume.Ounce),
		},
		{
			name:  "Should map imp_qt to imperial quart",
			input: Volume{Unit: "imp_qt", Amount: 2},
			want:  volume.New(2, volume.Quart),
		},
		{
			name:  "Should map imp_pt to imperial pint",
			input: Volume{Unit: "imp_pt", Amount: 2},
			want:  volume.New(2, volume.Pint),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.ToDomain(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVolume_ToDomain_USUnitsAreConsistent(t *testing.T) {
	gallon := Volume{Unit: "gal", Amount: 1}.ToDomain().InLiters()
	for unit, perGallon := range map[string]float64{"qt": 4, "pt": 8, "fl_oz": 128} {
		got := Volume{Unit: unit, Amount: perGallon}.ToDomain().InLiters()
		if !numeric.Compare(got, gallon, 6) {
			t.Errorf("%v %s = %v l, want %v l (1 gal)", perGallon, unit, got, gallon)
		}
	}
}

func TestVolume_ToDomain_AllValidatedUnitsAreMapped(t *testing.T) {
	v := validator.New()
	for unit := range volumeUnit {
		if err := v.Struct(Volume{Unit: unit, Amount: 1}); err != nil {
			t.Errorf("unit %q is mapped but rejected by validation: %v", unit, err)
		}
	}
	for _, unit := range []string{"gal", "fl_oz", "qt", "pt", "imp_gal", "imp_fl_oz", "imp_qt", "imp_pt", "ml", "l"} {
		if _, ok := volumeUnit[unit]; !ok {
			t.Errorf("unit %q is accepted but not mapped", unit)
		}
	}
}
