package hop

import (
	"gobrew/pkg/measure/density"
	mass2 "gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"reflect"
	"testing"
)

func TestGaretzCalculator(t *testing.T) {
	type args struct {
		request calculateBitternessRequest
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "Should calculate bitterness using Garetz's formula",
			args: args{
				request: calculateBitternessRequest{
					Hops: []Hop{
						{
							Quantity:   mass2.New(1.5, mass2.Ounce),
							Form:       WholeHopForm,
							AlphaAcids: 0.064,
							Application: Application{
								Type:     BoilApplication,
								Duration: 45,
							},
						},
						{
							Quantity:   mass2.New(1, mass2.Ounce),
							Form:       WholeHopForm,
							AlphaAcids: 0.05,
							Application: Application{
								Type:     BoilApplication,
								Duration: 15,
							},
						},
					},
					WortGravity:   density.NewInSG(1.050),
					WortCollected: volume.NewInUSGallon(6.5),
					BatchSize:     volume.NewInUSGallon(5),
				},
			},
			want: 26,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GaretzBitternessCalculator(tt.args.request)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CalculateGaretz() = %v, want %v", got, tt.want)
			}
		})
	}
}
