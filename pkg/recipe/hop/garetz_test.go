package hop

import (
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/numeric"
)

func TestExpectedGaretzBitterness(t *testing.T) {
	t.Parallel()

	twoAdditions := Hops{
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
	}
	oneOunceAt := func(minutes int) Hops {
		return Hops{{
			Quantity:    mass.New(1, mass.Ounce),
			Form:        WholeHopForm,
			AlphaAcids:  0.1,
			Application: Application{Type: BoilApplication, Duration: minutes},
		}}
	}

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
					Hops:              twoAdditions,
					WortGravity:       density.NewInSG(1.050),
					WortVolume:        volume.NewInUSGallon(5),
					BatchSize:         volume.NewInUSGallon(6.5),
					ElevationInMeters: 762, // 2500 ft
				},
			},
			want: 18.6,
		},
		{
			name: "Should use no temperature factor at sea level",
			args: args{
				request: garetzRequest{
					Hops:        twoAdditions,
					WortGravity: density.NewInSG(1.050),
					WortVolume:  volume.NewInUSGallon(5),
					BatchSize:   volume.NewInUSGallon(6.5),
				},
			},
			want: 20.1,
		},
		{
			name: "Should not apply a gravity factor below 1.050",
			args: args{
				request: garetzRequest{
					Hops:              twoAdditions,
					WortGravity:       density.NewInSG(1.030),
					WortVolume:        volume.NewInUSGallon(5),
					BatchSize:         volume.NewInUSGallon(6.5),
					ElevationInMeters: 762,
				},
			},
			want: 18.6,
		},
		{
			name: "Should use the end-of-boil volume when wort is lost after the boil",
			args: args{
				request: garetzRequest{
					Hops:        twoAdditions,
					WortGravity: density.NewInSG(1.050),
					WortVolume:  volume.NewInUSGallon(6.5),
					BatchSize:   volume.NewInUSGallon(5),
				},
			},
			want: 20.5,
		},
		{
			name: "Should not yield negative bitterness for very short boils",
			args: args{
				request: garetzRequest{
					Hops:        oneOunceAt(0),
					WortGravity: density.NewInSG(1.050),
					WortVolume:  volume.NewInUSGallon(5),
					BatchSize:   volume.NewInUSGallon(5),
				},
			},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := expectedGaretzBitterness(tt.args.request)
			if !numeric.Compare(got, tt.want, 1) {
				t.Errorf("expectedGaretzBitterness() = %v, want %v", got, tt.want)
			}
		})
	}
}
