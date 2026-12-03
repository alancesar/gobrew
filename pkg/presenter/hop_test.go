package presenter

import (
	"reflect"
	"testing"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/recipe/hop"
)

func TestHop_ToDomain(t *testing.T) {
	type fields struct {
		Quantity    Mass
		AlphaAcids  float64
		Form        string
		Application HopApplication
	}
	tests := []struct {
		name   string
		fields fields
		want   hop.Hop
	}{
		{
			name: "Should parse presenter to domain properly",
			fields: fields{
				Quantity: Mass{
					Unit:   "g",
					Amount: 40,
				},
				AlphaAcids: 0.125,
				Form:       "pellet",
				Application: HopApplication{
					Type:     "boil",
					Duration: 45,
				},
			},
			want: hop.Hop{
				Quantity:   mass.NewInGram(40),
				AlphaAcids: 0.125,
				Form:       hop.PelletHopForm,
				Application: hop.Application{
					Type:     hop.BoilApplication,
					Duration: 45,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Hop{
				Quantity:    tt.fields.Quantity,
				AlphaAcids:  tt.fields.AlphaAcids,
				Form:        tt.fields.Form,
				Application: tt.fields.Application,
			}
			if got := h.ToDomain(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}
