package volume

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestVolume_To(t *testing.T) {
	t.Parallel()

	got := NewInLiter(20).To(USGallon)
	if got.Unit() != "gal" || !numeric.Compare(got.Amount(), 5.283, 3) {
		t.Errorf("To(USGallon) = %v, want 5.283gal", got)
	}
	if back := got.To(Liter).Amount(); !numeric.Compare(back, 20, 9) {
		t.Errorf("round trip = %v, want 20", back)
	}
}
