package equipment_test

import (
	"errors"
	"testing"

	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/equipment"
	"gobrew/pkg/recipe/hop"
)

// biab is the single-vessel profile of the recipe dashboard wireframe.
func biab() equipment.Profile {
	return equipment.Profile{
		Name:             "Panela única 40 L · BIAB",
		BatchSize:        volume.NewInLiter(23),
		PreBoilVolume:    volume.NewInLiter(28),
		Efficiency:       0.72,
		BoilTime:         60,
		BitternessMethod: hop.TinsethMethod,
	}
}

func TestProfile_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		edit    func(*equipment.Profile)
		wantErr error
	}{
		{name: "valid", edit: func(*equipment.Profile) {}},
		{name: "post-boil volume", edit: func(p *equipment.Profile) { p.PostBoilVolume = volume.NewInLiter(24) }},
		{name: "efficiency of 1", edit: func(p *equipment.Profile) { p.Efficiency = 1 }},
		{
			name:    "zero batch size",
			edit:    func(p *equipment.Profile) { p.BatchSize = volume.Volume{} },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "zero pre-boil volume",
			edit:    func(p *equipment.Profile) { p.PreBoilVolume = volume.Volume{} },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "negative post-boil volume",
			edit:    func(p *equipment.Profile) { p.PostBoilVolume = volume.NewInLiter(-1) },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "zero efficiency",
			edit:    func(p *equipment.Profile) { p.Efficiency = 0 },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "efficiency as a percentage",
			edit:    func(p *equipment.Profile) { p.Efficiency = 72 },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "zero boil time",
			edit:    func(p *equipment.Profile) { p.BoilTime = 0 },
			wantErr: equipment.ErrInvalidProfile,
		},
		{
			name:    "unknown method",
			edit:    func(p *equipment.Profile) { p.BitternessMethod = "tinsen" },
			wantErr: hop.ErrUnknownMethod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := biab()
			tt.edit(&p)

			err := p.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}

				return
			}

			if !errors.Is(err, tt.wantErr) || !errors.Is(err, equipment.ErrInvalidProfile) {
				t.Errorf("Validate() error = %v, want %v and %v", err, tt.wantErr, equipment.ErrInvalidProfile)
			}
		})
	}
}

func TestProfile_Validate_joinsErrors(t *testing.T) {
	t.Parallel()

	err := equipment.Profile{}.Validate()

	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) || len(joined.Unwrap()) != 5 {
		t.Errorf("Validate() of the zero profile = %v, want 5 joined errors", err)
	}
}

func TestProfile_WortVolume(t *testing.T) {
	t.Parallel()

	p := biab()
	if got := p.WortVolume().InLiters(); got != 23 {
		t.Errorf("WortVolume() without post-boil volume = %v l, want the batch size, 23 l", got)
	}

	p.PostBoilVolume = volume.NewInLiter(25)
	if got := p.WortVolume().InLiters(); got != 25 {
		t.Errorf("WortVolume() = %v l, want 25 l", got)
	}
}
