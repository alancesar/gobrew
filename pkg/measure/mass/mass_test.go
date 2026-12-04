package mass

import (
	"testing"
)

func TestMass_In(t *testing.T) {
	t.Parallel()

	type fields struct {
		amount float64
		unit   Unit
	}
	type args struct {
		unity Unit
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   float64
	}{
		{
			name: "Should return 1000g in g",
			fields: fields{
				amount: 1000,
				unit:   Gram,
			},
			args: args{
				unity: Gram,
			},
			want: 1000,
		},
		{
			name: "Should return 1000g in kg",
			fields: fields{
				amount: 1000,
				unit:   Gram,
			},
			args: args{
				unity: Kilogram,
			},
			want: 1,
		},
		{
			name: "Should return 1000g in mg",
			fields: fields{
				amount: 1000,
				unit:   Gram,
			},
			args: args{
				unity: Milligram,
			},
			want: 1000000,
		},
		{
			name: "Should return 1000g in lbs",
			fields: fields{
				amount: 1000,
				unit:   Gram,
			},
			args: args{
				unity: Pound,
			},
			want: 2.2046244201837775,
		},
		{
			name: "Should return 1000g in oz",
			fields: fields{
				amount: 1000,
				unit:   Gram,
			},
			args: args{
				unity: Ounce,
			},
			want: 35.27399072294044,
		},
		{
			name: "Should return 1lbs in oz",
			fields: fields{
				amount: 1,
				unit:   Pound,
			},
			args: args{
				unity: Ounce,
			},
			want: 16,
		},
		{
			name: "Should return 16oz in lbs",
			fields: fields{
				amount: 16,
				unit:   Ounce,
			},
			args: args{
				unity: Pound,
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := Mass{
				amount: tt.fields.amount,
				unit:   tt.fields.unit,
			}
			if got := m.In(tt.args.unity); got != tt.want {
				t.Errorf("In() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInPound(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Mass
	}{
		{
			name: "Should create mass from pound",
			args: args{
				value: 12.5,
			},
			want: Mass{
				amount: 12.5,
				unit:   Pound,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInPound(tt.args.value); got != tt.want {
				t.Errorf("NewInPound() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInGram(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Mass
	}{
		{
			name: "Should create mass from gram",
			args: args{
				value: 1000,
			},
			want: Mass{
				amount: 1000,
				unit:   Gram,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInGram(tt.args.value); got != tt.want {
				t.Errorf("NewInGram() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInKilogram(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Mass
	}{
		{
			name: "Should create mass from kilogram",
			args: args{
				value: 1,
			},
			want: Mass{
				amount: 1,
				unit:   Kilogram,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInKilogram(tt.args.value); got != tt.want {
				t.Errorf("NewInGram() = %v, want %v", got, tt.want)
			}
		})
	}
}
