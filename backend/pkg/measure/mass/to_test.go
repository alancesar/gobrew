package mass

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestMass_To(t *testing.T) {
	t.Parallel()

	got := NewInGram(28.349).To(Ounce)
	if got.Unit() != "oz" || !numeric.Compare(got.Amount(), 1, 3) {
		t.Errorf("To(Ounce) = %v, want 1oz", got)
	}
	if got := NewInPound(1).To(Kilogram).String(); got != "0.453592kg" {
		t.Errorf("To(Kilogram) = %q, want %q", got, "0.453592kg")
	}
}
