package handler_test

import (
	"errors"
	"strings"
	"testing"

	"gobrew/internal/handler"
)

func TestValidate(t *testing.T) {
	t.Parallel()

	type item struct {
		Quantity float64 `json:"quantity_g" validate:"gt=0"`
	}

	type body struct {
		Elevation float64 `json:"elevation_m" validate:"gte=0,lte=9000"`
		Kind      string  `json:"kind" validate:"oneof=a b"`
		Items     []item  `json:"items" validate:"min=1,dive"`
	}

	valid := body{Kind: "a", Items: []item{{Quantity: 1}}}

	tests := []struct {
		name string
		body body
		want string
	}{
		{"valid", valid, ""},
		{"range", body{Elevation: 9001, Kind: "a", Items: valid.Items}, "elevation_m must be at most 9000"},
		{"enum", body{Kind: "c", Items: valid.Items}, "kind must be one of: a, b"},
		{"empty", body{Kind: "a"}, "items must have at least 1 items"},
		{"nested", body{Kind: "a", Items: []item{{Quantity: 0}}}, "items[0].quantity_g must be greater than 0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := handler.Validate(tt.body)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}

				return
			}

			if !errors.Is(err, handler.ErrInvalidBody) {
				t.Fatalf("Validate() error = %v, want ErrInvalidBody", err)
			}

			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() error = %q, want it to contain %q", err, tt.want)
			}
		})
	}
}
