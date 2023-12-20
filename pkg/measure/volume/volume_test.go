package volume

import "testing"

func TestVolume_In(t *testing.T) {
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
			name: "Should return 1000l in l",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Liter,
			},
			want: 1000,
		},
		{
			name: "Should return 1000l in ml",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Milliliter,
			},
			want: 1000000,
		},
		{
			name: "Should return 1000l in gal",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Gallon,
			},
			want: 219.96924829908778,
		},
		{
			name: "Should return 1000l in fl. oz",
			fields: fields{
				v: 1000,
				u: Liter,
			},
			args: args{
				unit: Ounce,
			},
			want: 35195.07972785404,
		},
		{
			name: "Should return 1gal in fl. oz",
			fields: fields{
				v: 1,
				u: Gallon,
			},
			args: args{
				unit: Ounce,
			},
			want: 160,
		},
		{
			name: "Should return 160fl. oz in gal",
			fields: fields{
				v: 160,
				u: Ounce,
			},
			args: args{
				unit: Gallon,
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Volume{
				amount: tt.fields.v,
				unit:   tt.fields.u,
			}
			if got := v.In(tt.args.unit); got != tt.want {
				t.Errorf("In() = %v, want %v ", got, tt.want)
			}
		})
	}
}
