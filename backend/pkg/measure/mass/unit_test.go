package mass

import "testing"

func TestUnit_Symbol(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		u    Unit
		want string
	}{
		{
			name: "Should return g symbol",
			u:    Gram,
			want: "g",
		},
		{
			name: "Should return kg symbol",
			u:    Kilogram,
			want: "kg",
		},
		{
			name: "Should return mg symbol",
			u:    Milligram,
			want: "mg",
		},
		{
			name: "Should return lb symbol",
			u:    Pound,
			want: "lb",
		},
		{
			name: "Should return oz symbol",
			u:    Ounce,
			want: "oz",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.u.Symbol(); got != tt.want {
				t.Errorf("Symbol() = %v, want %v", got, tt.want)
			}
		})
	}
}
