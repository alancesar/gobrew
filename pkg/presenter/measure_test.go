package presenter

import (
	"reflect"
	"testing"

	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
)

func TestNewMeasure(t *testing.T) {
	type args struct {
		measurable Measurable
	}
	tests := []struct {
		name string
		args args
		want Measure
	}{
		{
			name: "Should create from mass",
			args: args{
				measurable: mass.New(100, mass.Gram),
			},
			want: Measure{
				Unit:   "g",
				Amount: 100,
				Pretty: "100g",
			},
		},
		{
			name: "Should create from volume",
			args: args{
				measurable: volume.New(50, volume.Liter),
			},
			want: Measure{
				Unit:   "l",
				Amount: 50,
				Pretty: "50l",
			},
		},
		{
			name: "Should create from temperature",
			args: args{
				measurable: temperature.New(60, temperature.Celsius),
			},
			want: Measure{
				Unit:   "°C",
				Amount: 60,
				Pretty: "60°C",
			},
		},
		{
			name: "Should create from color",
			args: args{
				measurable: color.New(8, color.Lovibond),
			},
			want: Measure{
				Unit:   "°L",
				Amount: 8,
				Pretty: "8°L",
			},
		},
		{
			name: "Should create from density",
			args: args{
				measurable: density.New(1.04, density.SG),
			},
			want: Measure{
				Unit:   "SG",
				Amount: 1.04,
				Pretty: "1.040 SG",
			},
		},
		{
			name: "Should create from pressure",
			args: args{
				measurable: pressure.New(3, pressure.Kgfcm2),
			},
			want: Measure{
				Unit:   "kgf/cm²",
				Amount: 3,
				Pretty: "3kgf/cm²",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewMeasure(tt.args.measurable); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewMeasureResponse() = %v, want %v", got, tt.want)
			}
		})
	}
}
