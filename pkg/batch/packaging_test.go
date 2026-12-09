package batch_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/volume"
)

func TestPackaging_Validate(t *testing.T) {
	t.Parallel()

	keg := volume.NewInLiter(19)
	bottle := volume.New(600, volume.Milliliter)
	loss := volume.NewInLiter(0.9)
	zero := volume.NewInLiter(0)
	neg := volume.NewInLiter(-0.5)
	nan := volume.NewInLiter(math.NaN())
	inf := volume.NewInLiter(math.Inf(1))

	tests := []struct {
		name string
		p    batch.Packaging
		ok   bool
	}{
		{"screen 05 complete", batch.Packaging{
			KegVolume: &keg, BottleCount: 6, BottleSize: &bottle, Losses: &loss, Label: "PQ-07",
		}, true},
		{"keg only", batch.Packaging{KegVolume: &keg}, true},
		{"bottles only", batch.Packaging{BottleCount: 35, BottleSize: &bottle}, true},
		{"label only", batch.Packaging{Label: "PQ-07"}, true},
		{"zero losses explicit", batch.Packaging{KegVolume: &keg, Losses: &zero}, true},
		{"zero losses alone", batch.Packaging{Losses: &zero}, true},
		{"US units", batch.Packaging{
			KegVolume:   new(volume.NewInUSGallon(5)),
			BottleCount: 12,
			BottleSize:  new(volume.New(12, volume.USOunce)),
		}, true},
		{"empty", batch.Packaging{}, false},
		{"whitespace label only", batch.Packaging{Label: "   "}, false},
		{"zero keg volume", batch.Packaging{KegVolume: &zero}, false},
		{"negative keg volume", batch.Packaging{KegVolume: &neg}, false},
		{"NaN keg volume", batch.Packaging{KegVolume: &nan}, false},
		{"Inf keg volume", batch.Packaging{KegVolume: &inf}, false},
		{"negative bottle count", batch.Packaging{BottleCount: -1, BottleSize: &bottle}, false},
		{"bottles without size", batch.Packaging{BottleCount: 6}, false},
		{"bottle size without count", batch.Packaging{BottleSize: &bottle}, false},
		{"zero bottle size", batch.Packaging{BottleCount: 6, BottleSize: &zero}, false},
		{"negative bottle size", batch.Packaging{BottleCount: 6, BottleSize: &neg}, false},
		{"NaN bottle size", batch.Packaging{BottleCount: 6, BottleSize: &nan}, false},
		{"negative losses", batch.Packaging{KegVolume: &keg, Losses: &neg}, false},
		{"NaN losses", batch.Packaging{KegVolume: &keg, Losses: &nan}, false},
		{"Inf losses", batch.Packaging{KegVolume: &keg, Losses: &inf}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.p.Validate()
			if tt.ok && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}

			if !tt.ok && !errors.Is(err, batch.ErrInvalidLog) {
				t.Errorf("Validate() error = %v, want %v", err, batch.ErrInvalidLog)
			}
		})
	}
}

func TestNewReport_PackagingEmpty(t *testing.T) {
	t.Parallel()

	got := report(t, batch.Batch{}, paleAle(), batch.Log{}, at(12, 0)).Packaging

	if !got.PackagedOn.IsZero() || got.Day != nil {
		t.Errorf("PackagedOn = %v, Day = %v; want zero and nil", got.PackagedOn, got.Day)
	}

	if got.Packaging != nil || got.BottleVolume != nil || got.TotalVolume != nil || got.Losses != nil {
		t.Errorf("empty Packaging = %+v, want all nil", got)
	}
}

func TestNewReport_PackagingDateWithoutRecord(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))

	got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), batch.Log{}, at(12, 0)).Packaging

	if !got.PackagedOn.Equal(packaged) {
		t.Errorf("PackagedOn = %v, want %v", got.PackagedOn, packaged)
	}

	if got.Day == nil || *got.Day != 14 {
		t.Errorf("Day = %v, want 14", got.Day)
	}

	if got.Packaging != nil || got.TotalVolume != nil || got.Losses != nil {
		t.Errorf("Packaging without record = %+v, want nil details", got)
	}
}

func TestNewReport_PackagingScreen05(t *testing.T) {
	t.Parallel()

	// Screen 05 wireframe ("3 · Envasar"): 12 dez 2026 (D14 from 28 nov),
	// 19.0 L corny keg, 6 × 600 ml bottles (3.6 L), 0.9 L losses, label PQ-07.
	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))

	log := batch.Log{
		Packaging: &batch.Packaging{
			KegVolume:   new(volume.NewInLiter(19)),
			BottleCount: 6,
			BottleSize:  new(volume.New(600, volume.Milliliter)),
			Losses:      new(volume.NewInLiter(0.9)),
			Label:       "PQ-07",
		},
	}

	got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), log, at(12, 0)).Packaging

	if !got.PackagedOn.Equal(packaged) || got.Day == nil || *got.Day != 14 {
		t.Errorf("PackagedOn = %v, Day = %v; want %v and 14", got.PackagedOn, got.Day, packaged)
	}

	if got.Packaging == nil || got.Packaging.Label != "PQ-07" {
		t.Fatalf("Packaging = %+v, want label PQ-07", got.Packaging)
	}

	assertOptionalVolume(t, "BottleVolume", got.BottleVolume, 3.6)
	assertOptionalVolume(t, "TotalVolume", got.TotalVolume, 22.6)
	assertOptionalVolume(t, "Losses", got.Losses, 0.9)
}

func TestNewReport_PackagingDerivedLosses(t *testing.T) {
	t.Parallel()

	base := batch.Packaging{
		KegVolume:   new(volume.NewInLiter(19)),
		BottleCount: 6,
		BottleSize:  new(volume.New(600, volume.Milliliter)),
	}

	fermenter := func(liters float64) []batch.Measurement {
		return []batch.Measurement{{
			Stage:   batch.PitchingStage,
			TakenAt: at(13, 30),
			Point:   batch.FermenterPoint,
			Volume:  new(volume.NewInLiter(liters)),
		}}
	}

	t.Run("derived from fermenter measurement", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Measurements: fermenter(23.5), Packaging: &base}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		assertOptionalVolume(t, "Losses", got.Losses, 0.9)
	})

	t.Run("equal fermenter and packaged gives zero loss", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Measurements: fermenter(22.6), Packaging: &base}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		assertOptionalVolume(t, "Losses", got.Losses, 0)
	})

	t.Run("packaged exceeds fermenter leaves losses nil", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Measurements: fermenter(22.0), Packaging: &base}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		if got.Losses != nil {
			t.Errorf("Losses = %v, want nil when packaged exceeds fermenter", got.Losses)
		}
	})

	t.Run("no fermenter measurement leaves losses nil", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Packaging: &base}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		if got.Losses != nil {
			t.Errorf("Losses = %v, want nil without fermenter measurement", got.Losses)
		}
	})

	t.Run("explicit zero overrides fermenter fallback", func(t *testing.T) {
		t.Parallel()

		p := base
		p.Losses = new(volume.NewInLiter(0))
		log := batch.Log{Measurements: fermenter(23.5), Packaging: &p}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		assertOptionalVolume(t, "Losses", got.Losses, 0)
	})
}

func TestNewReport_PackagingVariants(t *testing.T) {
	t.Parallel()

	t.Run("keg only", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Packaging: &batch.Packaging{KegVolume: new(volume.NewInLiter(19))}}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		if got.BottleVolume != nil {
			t.Errorf("BottleVolume = %v, want nil", got.BottleVolume)
		}

		assertOptionalVolume(t, "TotalVolume", got.TotalVolume, 19)
	})

	t.Run("bottles only in US fl oz", func(t *testing.T) {
		t.Parallel()

		// 48 × 12 US fl oz = 576 US fl oz = 4.5 US gal.
		log := batch.Log{Packaging: &batch.Packaging{
			BottleCount: 48,
			BottleSize:  new(volume.New(12, volume.USOunce)),
		}}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		wantLiters := volume.NewInUSGallon(4.5).InLiters()
		assertOptionalVolume(t, "BottleVolume", got.BottleVolume, wantLiters)
		assertOptionalVolume(t, "TotalVolume", got.TotalVolume, wantLiters)
	})

	t.Run("label only", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{Packaging: &batch.Packaging{Label: "PQ-07"}}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Packaging

		if got.BottleVolume != nil || got.TotalVolume != nil || got.Losses != nil {
			t.Errorf("label-only Packaging = %+v, want nil volumes and losses", got)
		}
	})
}

func assertOptionalVolume(t *testing.T, name string, got *volume.Volume, liters float64) {
	t.Helper()

	if got == nil {
		t.Fatalf("%s = nil, want %v L", name, liters)
	}

	assertVolume(t, name, *got, liters)
}
