package temperature

import (
	"testing"
)

func TestTemperature_In(t1 *testing.T) {
	t1.Parallel()

	type fields struct {
		v float64
		u Unit
	}
	type args struct {
		unit Unit
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   float64
	}{
		{
			name: "Should return 50°C in °F",
			fields: fields{
				v: 50,
				u: Celsius,
			},
			args: args{
				unit: Fahrenheit,
			},
			want: 122,
		},
		{
			name: "Should return 122°F in °C",
			fields: fields{
				v: 122,
				u: Fahrenheit,
			},
			args: args{
				unit: Celsius,
			},
			want: 50,
		},
		{
			name: "Should return 50°C in °C",
			fields: fields{
				v: 50,
				u: Celsius,
			},
			args: args{
				unit: Celsius,
			},
			want: 50,
		},
		{
			name: "Should return 50°F in °F",
			fields: fields{
				v: 50,
				u: Fahrenheit,
			},
			args: args{
				unit: Fahrenheit,
			},
			want: 50,
		},
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			t1.Parallel()

			t := Temperature{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := t.In(tt.args.unit); got != tt.want {
				t1.Errorf("In() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTemperature_String(t1 *testing.T) {
	t1.Parallel()

	type fields struct {
		Value float64
		Unit  Unit
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "Should return string value properly for Celsius",
			fields: fields{
				Value: 20,
				Unit:  Celsius,
			},
			want: "20°C",
		},
		{
			name: "Should return string value properly for Fahrenheit",
			fields: fields{
				Value: 20,
				Unit:  Fahrenheit,
			},
			want: "20°F",
		},
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			t1.Parallel()

			t := Temperature{
				amount: tt.fields.Value,
				unit:   tt.fields.Unit,
			}
			if got := t.String(); got != tt.want {
				t1.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInCelsius(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Temperature
	}{
		{
			name: "Should create new from Celsius",
			args: args{
				value: 25,
			},
			want: Temperature{
				amount: 25,
				unit:   Celsius,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInCelsius(tt.args.value); got != tt.want {
				t.Errorf("NewInCelsius() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewInFahrenheit(t *testing.T) {
	t.Parallel()

	type args struct {
		value float64
	}
	tests := []struct {
		name string
		args args
		want Temperature
	}{
		{
			name: "Should create new from Fahrenheit",
			args: args{
				value: 70,
			},
			want: Temperature{
				amount: 70,
				unit:   Fahrenheit,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NewInFahrenheit(tt.args.value); got != tt.want {
				t.Errorf("NewInFahrenheit() = %v, want %v", got, tt.want)
			}
		})
	}
}
