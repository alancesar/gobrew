package presenter

import (
	"gobrew/pkg/measure/volume"
	"reflect"
	"testing"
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.ToDomain(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}
