package length

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestLength_In(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		length Length
		unit   Unit
		want   float64
	}{
		{name: "Should return 1000m in m", length: NewInMeters(1000), unit: Meter, want: 1000},
		{name: "Should return 1000m in ft", length: NewInMeters(1000), unit: Foot, want: 3280.84},
		{name: "Should return 1ft in m", length: NewInFeet(1), unit: Meter, want: 0.3048},
		{name: "Should return 5280ft in m", length: NewInFeet(5280), unit: Meter, want: 1609.344},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.length.In(tt.unit); !numeric.Compare(got, tt.want, 2) {
				t.Errorf("In() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLength_Shortcuts(t *testing.T) {
	t.Parallel()

	l := NewInMeters(760)
	if got := l.InFeet(); !numeric.Compare(got, 2493.44, 2) {
		t.Errorf("InFeet() = %v, want 2493.44", got)
	}
	if got := l.To(Foot).InMeters(); !numeric.Compare(got, 760, 9) {
		t.Errorf("round trip = %v, want 760", got)
	}
}

func TestLength_To(t *testing.T) {
	t.Parallel()

	got := NewInFeet(1000).To(Meter)
	if got.Unit() != "m" || got.Amount() != 304.8 {
		t.Errorf("To(Meter) = %v, want 304.8m", got)
	}
}

func TestLength_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		length Length
		want   string
	}{
		{length: NewInMeters(760), want: "760m"},
		{length: NewInFeet(2500.5), want: "2500.5ft"},
		{length: New(1, Unit(99)), want: "1"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := tt.length.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
