package density

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestNewInSG(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Density
	}{
		{
			name: "Should create in SG",
			args: args{
				value: 1.092,
			},
			want: Density{
				unit:   SG,
				amount: 1.092,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInSG(tt.args.value); got != tt.want {
				t.Errorf("NewInSG() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInBrix(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Density
	}{
		{
			name: "Should create in from Brix",
			args: args{
				value: 22,
			},
			want: Density{
				unit:   Brix,
				amount: 22.0,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInBrix(tt.args.value); got != tt.want {
				t.Errorf("NewInBrix() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDensity_InSG(t *testing.T) {
	t.Parallel()

	type fields struct {
		u Unit
		v float64
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return float value in SG properly from SG",
			fields: fields{
				u: SG,
				v: 1.1,
			},
			want: 1.1,
		},
		{
			name: "Should return float value in SG properly from Brix",
			fields: fields{
				u: Brix,
				v: 24,
			},
			want: 1.1010565537053743,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := New(tt.fields.v, tt.fields.u)
			if got := d.InSG(); got != tt.want {
				t.Errorf("InSG() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDensity_InBrix(t *testing.T) {
	t.Parallel()

	type fields struct {
		u Unit
		v float64
		p int
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return float value in Brix properly from SG",
			fields: fields{
				u: SG,
				v: 1.1,
				p: 2,
			},
			want: 23.77,
		},
		{
			name: "Should return float value in Brix properly from Brix",
			fields: fields{
				u: Brix,
				v: 24,
				p: 2,
			},
			want: 24,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := New(tt.fields.v, tt.fields.u)
			if got := d.InBrix(); !numeric.Compare(got, tt.want, tt.fields.p) {
				t.Errorf("Brix() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDensity_String(t *testing.T) {
	t.Parallel()

	type fields struct {
		u Unit
		v float64
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "Should print 1.010 SG",
			fields: fields{
				u: SG,
				v: 1.01,
			},
			want: "1.010 SG",
		},
		{
			name: "Should print 23.0 Brix",
			fields: fields{
				u: Brix,
				v: 23.0,
			},
			want: "23.0 Brix",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := Density{
				unit:   tt.fields.u,
				amount: tt.fields.v,
			}
			if got := d.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}
