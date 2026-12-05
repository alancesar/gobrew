package hop

import (
	"math"
	"testing"

	"gobrew/pkg/measure/density"
)

func TestBUGU(t *testing.T) {
	t.Parallel()

	if got := BUGU(40, density.NewInSG(1.050)); math.Abs(got-0.8) > 1e-9 {
		t.Errorf("BUGU(40, 1.050) = %v, want 0.8", got)
	}

	if got := BUGU(25, density.NewInSG(1.050)); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("BUGU(25, 1.050) = %v, want 0.5", got)
	}

	if got := BUGU(30, density.NewInSG(1)); !math.IsInf(got, 1) {
		t.Errorf("BUGU(30, 1.000) = %v, want +Inf", got)
	}

	if got := BUGU(0, density.NewInSG(1)); !math.IsNaN(got) {
		t.Errorf("BUGU(0, 1.000) = %v, want NaN", got)
	}
}
