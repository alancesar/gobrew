package color

import (
	"math"
	"testing"

	"gobrew/pkg/numeric"
)

func TestNewInSRM(t *testing.T) {
	t.Parallel()

	type args struct {
		amount float64
	}
	tests := []struct {
		name string
		args args
		want Color
	}{
		{
			name: "Should create in SRM",
			args: args{
				amount: 1,
			},
			want: Color{
				unit:   SRM,
				amount: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInSRM(tt.args.amount); got != tt.want {
				t.Errorf("NewInSRM() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInEBC(t *testing.T) {
	t.Parallel()

	type args struct {
		v float64
	}
	tests := []struct {
		name string
		args args
		want Color
	}{
		{
			name: "Should create in EBC",
			args: args{
				v: 1,
			},
			want: Color{
				unit:   EBC,
				amount: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInEBC(tt.args.v); got != tt.want {
				t.Errorf("NewInEBC() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInLovibond(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Color
	}{
		{
			name: "Should create in Lovibond",
			args: args{
				value: 1,
			},
			want: Color{
				unit:   Lovibond,
				amount: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInLovibond(tt.args.value); got != tt.want {
				t.Errorf("NewInLovibond() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_String(t *testing.T) {
	t.Parallel()

	type fields struct {
		amount float64
		unit   Unit
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "Should print 10 SRM",
			fields: fields{
				amount: 10,
				unit:   SRM,
			},
			want: "10 SRM",
		},
		{
			name: "Should print 8 EBC",
			fields: fields{
				amount: 8,
				unit:   EBC,
			},
			want: "8 EBC",
		},
		{
			name: "Should print 9°L",
			fields: fields{
				amount: 9,
				unit:   Lovibond,
			},
			want: "9°L",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := Color{
				unit:   tt.fields.unit,
				amount: tt.fields.amount,
			}
			if got := c.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_RGBA(t *testing.T) {
	t.Parallel()

	type fields struct {
		amount float64
		unit   Unit
	}
	tests := []struct {
		name   string
		fields fields
		wantR  uint32
		wantG  uint32
		wantB  uint32
		wantA  uint32
	}{
		{
			name: "Should convert SRM value to RGBA",
			fields: fields{
				amount: 24,
				unit:   SRM,
			},
			wantR: 33410, // 130 * 0x101
			wantG: 7710,  // 30 * 0x101
			wantB: 0,
			wantA: 0xffff,
		},
		{
			name: "Should convert SRM lower than 1 to RGBA",
			fields: fields{
				amount: 0,
				unit:   SRM,
			},
			wantR: 65535, // 255 * 0x101
			wantG: 59110, // 230 * 0x101
			wantB: 39321, // 153 * 0x101
			wantA: 0xffff,
		},
		{
			name: "Should convert SRM grater than 40 to RGBA",
			fields: fields{
				amount: 41,
				unit:   SRM,
			},
			wantR: 13878, // 54 * 0x101
			wantG: 2056,  // 8 * 0x101
			wantB: 2570,  // 10 * 0x101
			wantA: 0xffff,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Color{
				amount: tt.fields.amount,
				unit:   tt.fields.unit,
			}
			gotR, gotG, gotB, gotA := c.RGBA()
			if gotR != tt.wantR {
				t.Errorf("RGBA() gotR = %v, want %v", gotR, tt.wantR)
			}
			if gotG != tt.wantG {
				t.Errorf("RGBA() gotG = %v, want %v", gotG, tt.wantG)
			}
			if gotB != tt.wantB {
				t.Errorf("RGBA() gotB = %v, want %v", gotB, tt.wantB)
			}
			if gotA != tt.wantA {
				t.Errorf("RGBA() gotA = %v, want %v", gotA, tt.wantA)
			}
		})
	}
}

func TestColor_InSRM(t *testing.T) {
	t.Parallel()

	type fields struct {
		amount float64
		unit   Unit
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return float value in SRM properly from SRM",
			fields: fields{
				amount: 10,
				unit:   SRM,
			},
			want: 10,
		},
		{
			name: "Should return float value in SRM properly from EBC",
			fields: fields{
				amount: 10,
				unit:   EBC,
			},
			// 10 / 1.97 = 5.0761421...
			want: 5.076142131979695,
		},
		{
			name: "Should return float value in SRM properly from Lovibond",
			fields: fields{
				amount: 10,
				unit:   Lovibond,
			},
			want: 12.786,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Color{
				amount: tt.fields.amount,
				unit:   tt.fields.unit,
			}
			if got := c.InSRM(); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("InSRM() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_InEBC(t *testing.T) {
	t.Parallel()

	type fields struct {
		amount float64
		unit   Unit
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return float value in EBC properly from SRM",
			fields: fields{
				amount: 10,
				unit:   SRM,
			},
			want: 19.7,
		},
		{
			name: "Should return float value in EBC properly from EBC",
			fields: fields{
				amount: 10,
				unit:   EBC,
			},
			want: 10,
		},
		{
			name: "Should return float value in EBC properly from Lovibond",
			fields: fields{
				amount: 10,
				unit:   Lovibond,
			},
			want: 25.188419999999997,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Color{
				amount: tt.fields.amount,
				unit:   tt.fields.unit,
			}
			if got := c.InEBC(); got != tt.want {
				t.Errorf("InEBC() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_InLovibond(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		color Color
		want  float64
	}{
		{
			name:  "Should return float value in Lovibond properly from SRM",
			color: NewInSRM(10),
			want:  7.94,
		},
		{
			name:  "Should return float value in Lovibond properly from EBC",
			color: NewInEBC(20),
			want:  8.06,
		},
		{
			name:  "Should return float value in Lovibond properly from Lovibond",
			color: NewInLovibond(10),
			want:  10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.color.InLovibond(); !numeric.Compare(got, tt.want, 2) {
				t.Errorf("InLovibond() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestColor_InLovibond_RoundTrip(t *testing.T) {
	t.Parallel()

	// EBC -> Lovibond must match EBC -> SRM -> Lovibond
	ebc := NewInEBC(30)
	viaSRM := NewInSRM(ebc.InSRM()).InLovibond()
	if got := ebc.InLovibond(); !numeric.Compare(got, viaSRM, 6) {
		t.Errorf("InLovibond() = %v, want %v", got, viaSRM)
	}
}

func TestColor_MaltRating(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		color Color
		want  float64
	}{
		// Daniels treats SRM and °L as the same scale for malt ratings.
		{name: "Should keep a rating in °L", color: NewInLovibond(40), want: 40},
		{name: "Should use a rating in SRM as °L", color: NewInSRM(40), want: 40},
		{name: "Should convert a rating in EBC with ÷ 1.97", color: NewInEBC(78.8), want: 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.color.MaltRating(); !numeric.Compare(got, tt.want, 9) {
				t.Errorf("MaltRating() = %v, want %v", got, tt.want)
			}
		})
	}
}
