package density

import (
	"math"
	"testing"

	"gobrew/pkg/numeric"
)

func TestRefractometerCorrection(t *testing.T) {
	t.Parallel()

	type args struct {
		og         Density
		fg         Density
		correction float64
	}
	tests := []struct {
		name      string
		args      args
		want      float64
		precision int
	}{
		{
			name: "Should calculate refractometer correction",
			args: args{
				og:         NewInSG(1.053),
				fg:         NewInBrix(8),
				correction: 1,
			},
			want:      1.017,
			precision: 3,
		},
		{
			name: "Should divide Brix readings by the wort correction factor",
			args: args{
				og:         NewInBrix(12),
				fg:         NewInBrix(8),
				correction: 1.04,
			},
			want:      1.01775,
			precision: 4,
		},
		{
			name: "Should not apply the wort correction factor to an OG given in SG",
			args: args{
				og:         NewInSG(1.053),
				fg:         NewInBrix(8),
				correction: 1.04,
			},
			want:      1.016,
			precision: 3,
		},
		{
			name: "Should treat an invalid wort correction factor as 1",
			args: args{
				og:         NewInSG(1.053),
				fg:         NewInBrix(8),
				correction: 0,
			},
			want:      1.017,
			precision: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RefractometerCorrection(tt.args.og, tt.args.fg, tt.args.correction)
			if got.Unit() != SG.Symbol() {
				t.Errorf("RefractometerCorrection() unit = %v, want %v", got.Unit(), SG.Symbol())
			}
			if !numeric.Compare(got.InSG(), tt.want, tt.precision) {
				t.Errorf("RefractometerCorrection() = %v, want %v", got.InSG(), tt.want)
			}
		})
	}
}

func TestRefractometerCorrectionIsNotRounded(t *testing.T) {
	t.Parallel()

	got := RefractometerCorrection(NewInBrix(12), NewInBrix(8), 1.04).InSG()
	if got == numeric.Round(got, 3) {
		t.Errorf("RefractometerCorrection() = %v, should not be rounded", got)
	}
}

func TestFromRefractometer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		brix float64
		wcf  float64
		want float64
	}{
		{name: "divides by the WCF", brix: 12.48, wcf: 1.04, want: 12},
		{name: "WCF of 1 keeps the reading", brix: 12, wcf: 1, want: 12},
		{name: "zero WCF is ignored", brix: 12, wcf: 0, want: 12},
		{name: "negative WCF is ignored", brix: 12, wcf: -1.04, want: 12},
		{name: "NaN WCF is ignored", brix: 12, wcf: math.NaN(), want: 12},
		{name: "Inf WCF is ignored", brix: 12, wcf: math.Inf(1), want: 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := FromRefractometer(tt.brix, tt.wcf)
			if got.Unit() != Brix.Symbol() {
				t.Errorf("unit = %q, want Brix", got.Unit())
			}
			if math.Abs(got.Amount()-tt.want) > 1e-9 {
				t.Errorf("FromRefractometer(%v, %v) = %v, want %v", tt.brix, tt.wcf, got.Amount(), tt.want)
			}
		})
	}
}
