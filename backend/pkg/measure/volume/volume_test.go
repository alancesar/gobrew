package volume

import (
	"strings"
	"testing"

	"gobrew/pkg/numeric"
)

func TestVolume_In(t *testing.T) {
	t.Parallel()

	type fields struct {
		v float64
		u Unit
	}
	type args struct {
		unit Unit
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   float64
	}{
		{
			name: "Should return 1000l in l",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Liter,
			},
			want: 1000,
		},
		{
			name: "Should return 1000l in ml",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Milliliter,
			},
			want: 1000000,
		},
		{
			name: "Should return 1000l in gal",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Gallon,
			},
			want: 219.96924829908778,
		},
		{
			name: "Should return 1000l in fl. oz",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Ounce,
			},
			want: 35195.07972785404,
		},
		{
			name: "Should return 1gal in fl. oz",
			fields: fields{
				v: 1,
				u: Gallon,
			},
			args: args{
				unit: Ounce,
			},
			want: 160,
		},
		{
			name: "Should return 160fl. oz in gal",
			fields: fields{
				v: 160,
				u: Ounce,
			},
			args: args{
				unit: Gallon,
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := Volume{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := v.In(tt.args.unit); !numeric.Compare(got, tt.want, 9) {
				t.Errorf("In() = %v, want %v ", got, tt.want)
			}
		})
	}
}

func TestVolume_In_USUnits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		volume Volume
		unit   Unit
		want   float64
	}{
		{
			name:   "Should return 1 US gal in US qt",
			volume: New(1, USGallon),
			unit:   USQuart,
			want:   4,
		},
		{
			name:   "Should return 4 US qt in US gal",
			volume: New(4, USQuart),
			unit:   USGallon,
			want:   1,
		},
		{
			name:   "Should return 1 US qt in l",
			volume: New(1, USQuart),
			unit:   Liter,
			want:   0.94635,
		},
		{
			name:   "Should return 1 US gal in US pt",
			volume: New(1, USGallon),
			unit:   USPint,
			want:   8,
		},
		{
			name:   "Should return 1 US gal in US fl. oz",
			volume: New(1, USGallon),
			unit:   USOunce,
			want:   128,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.volume.In(tt.unit); !numeric.Compare(got, tt.want, 5) {
				t.Errorf("In() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnit_inLiters_AllUnitsDefined(t *testing.T) {
	t.Parallel()

	for unit := Milliliter; unit <= USPint; unit++ {
		if got := unit.inLiters(); got <= 0 {
			t.Errorf("unit %d inLiters() = %v, want > 0", unit, got)
		}
	}
}

func TestUnit_Symbol_NoSurroundingSpaces(t *testing.T) {
	t.Parallel()

	for unit := Milliliter; unit <= USPint; unit++ {
		symbol := unit.Symbol()
		if symbol == "" || strings.TrimSpace(symbol) != symbol {
			t.Errorf("unit %d Symbol() = %q, want non-empty without surrounding spaces", unit, symbol)
		}
	}
}

func TestVolume_InUSGallons(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		volume Volume
		want   float64
	}{
		{name: "Should return 5 US gal from 5 US gal", volume: NewInUSGallon(5), want: 5},
		{name: "Should return 1 US gal from 3.78541 l", volume: NewInLiter(3.78541), want: 1},
		{name: "Should return 1.20095 US gal from 1 imperial gal", volume: NewInGallon(1), want: 1.20095},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.volume.InUSGallons(); !numeric.Compare(got, tt.want, 5) {
				t.Errorf("InUSGallons() = %v, want %v", got, tt.want)
			}
		})
	}
}
