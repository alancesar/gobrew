package hop

import (
	"reflect"
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
)

func TestExpectedGaretzBitterness(t *testing.T) {
	type args struct {
		request garetzRequest
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "Should calculate bitterness using Garetz's formula",
			args: args{
				request: garetzRequest{
					Hops: []Hop{
						{
							Quantity:   mass.New(1.5, mass.Ounce),
							Form:       WholeHopForm,
							AlphaAcids: 0.064,
							Application: Application{
								Type:     BoilApplication,
								Duration: 45,
							},
						},
						{
							Quantity:   mass.New(1, mass.Ounce),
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
			got := expectedGaretzBitterness(tt.args.request)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CalculateGaretz() = %v, want %v", got, tt.want)
			}
		})
	}
}
