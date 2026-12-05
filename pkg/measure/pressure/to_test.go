package pressure

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestPressure_To(t *testing.T) {
	t.Parallel()

	got := NewInPSI(12).To(Bar)
	if got.Unit() != "Bar" || !numeric.Compare(got.Amount(), 0.827, 3) {
		t.Errorf("To(Bar) = %v, want 0.827Bar", got)
	}
	if back := got.To(PSI).Amount(); !numeric.Compare(back, 12, 9) {
		t.Errorf("round trip = %v, want 12", back)
	}
}
