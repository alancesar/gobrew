package pressure

import (
	"testing"

	"gobrew/pkg/numeric"
)

func TestPressure_InPSI(t *testing.T) {
	t.Parallel()

	type fields struct {
		v float64
		u Unit
		p int
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return value in PSI properly from PSI",
			fields: fields{
				v: 1,
				u: PSI,
				p: 3,
			},
			want: 1,
		},
		{
			name: "Should return value in PSI properly from Kgf/cm²",
			fields: fields{
				v: 1,
				u: Kgfcm2,
				p: 3,
			},
			want: 14.223,
		},
		{
			name: "Should return value in PSI properly from Bar",
			fields: fields{
				v: 1,
				u: Bar,
				p: 3,
			},
			want: 14.504,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := &Pressure{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := p.InPSI(); !numeric.Compare(got, tt.want, tt.fields.p) {
				t.Errorf("InPSI() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPressure_InKgfcm2(t *testing.T) {
	t.Parallel()

	type fields struct {
		v float64
		u Unit
		p int
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return value in Kgf/cm² properly from PSI",
			fields: fields{
				v: 1,
				u: PSI,
				p: 3,
			},
			want: 0.0703,
		},
		{
			name: "Should return value in Kgf/cm² properly from Kgf/cm²",
			fields: fields{
				v: 1,
				u: Kgfcm2,
				p: 3,
			},
			want: 1,
		},
		{
			name: "Should return value in Kgf/cm² properly from Bar",
			fields: fields{
				v: 1,
				u: Bar,
				p: 3,
			},
			want: 1.0197,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := &Pressure{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := p.InKgfcm2(); !numeric.Compare(got, tt.want, tt.fields.p) {
				t.Errorf("InKgfcm2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPressure_InBar(t *testing.T) {
	t.Parallel()

	type fields struct {
		v float64
		u Unit
		p int
	}
	tests := []struct {
		name   string
		fields fields
		want   float64
	}{
		{
			name: "Should return value in Bar properly from PSI",
			fields: fields{
				v: 1,
				u: PSI,
				p: 3,
			},
			want: 0.0689,
		},
		{
			name: "Should return value in Bar properly from kgf/cm²",
			fields: fields{
				v: 1,
				u: Kgfcm2,
				p: 3,
			},
			want: 0.981,
		},
		{
			name: "Should return value in Bar properly from Bar",
			fields: fields{
				v: 1,
				u: Bar,
				p: 3,
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := &Pressure{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := p.InBar(); !numeric.Compare(got, tt.want, tt.fields.p) {
				t.Errorf("InBar() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInPSI(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Pressure
	}{
		{
			name: "Should create new from PSI",
			args: args{
				32,
			},
			want: Pressure{
				amount: 32,
				unit:   PSI,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInPSI(tt.args.value); got != tt.want {
				t.Errorf("NewInPSI() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInKgfcm2(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Pressure
	}{
		{
			name: "Should create new from Kgf/cm²",
			args: args{
				value: 5,
			},
			want: Pressure{
				amount: 5,
				unit:   Kgfcm2,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInKgfcm2(tt.args.value); got != tt.want {
				t.Errorf("NewInKgfcm2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInBar(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Pressure
	}{
		{
			name: "Should create new from Bar",
			args: args{
				value: 12,
			},
			want: Pressure{
				amount: 12,
				unit:   Bar,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInBar(tt.args.value); got != tt.want {
				t.Errorf("NewInBar() = %v, want %v", got, tt.want)
			}
		})
	}
}
