package presenter

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestUnitValidationMatchesMapping guards against a unit being accepted by
// validation but missing from the mapping (it would silently map to the zero
// domain unit), or mapped but rejected by validation.
func TestUnitValidationMatchesMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		model  any
		mapped []string
	}{
		{name: "color", model: Color{}, mapped: slices.Collect(maps.Keys(colorUnit))},
		{name: "density", model: Density{}, mapped: slices.Collect(maps.Keys(densityUnit))},
		{name: "mass", model: Mass{}, mapped: slices.Collect(maps.Keys(massUnit))},
		{name: "volume", model: Volume{}, mapped: slices.Collect(maps.Keys(volumeUnit))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			accepted := oneOfValues(t, tt.model, "Unit")
			slices.Sort(accepted)
			slices.Sort(tt.mapped)

			if !slices.Equal(accepted, tt.mapped) {
				t.Errorf("validated units %v, mapped units %v", accepted, tt.mapped)
			}
		})
	}
}

// oneOfValues returns the values of the oneof rule in the validate tag of the
// given struct field.
func oneOfValues(t *testing.T, model any, field string) []string {
	t.Helper()

	f, ok := reflect.TypeOf(model).FieldByName(field)
	if !ok {
		t.Fatalf("%T has no field %s", model, field)
	}

	for rule := range strings.SplitSeq(f.Tag.Get("validate"), ",") {
		if values, found := strings.CutPrefix(rule, "oneof="); found {
			return strings.Fields(values)
		}
	}

	t.Fatalf("%T.%s has no oneof rule", model, field)

	return nil
}
