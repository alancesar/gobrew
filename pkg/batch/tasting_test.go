package batch_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"gobrew/pkg/batch"
)

func TestTasting_Validate(t *testing.T) {
	t.Parallel()

	tasted := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))
	notMidnight := time.Date(2027, time.January, 2, 15, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		t    batch.Tasting
		ok   bool
	}{
		{"screen 05 complete", batch.Tasting{
			TastedOn:    tasted,
			Appearance:  new(5.0),
			Aroma:       new(4.0),
			Flavor:      new(4.5),
			Body:        new(4.0),
			Carbonation: new(4.0),
			Impressions: "Cítrico e floral do Cascade bem presente, final seco.",
			NextTime:    "Subir o dry hop para 70 g e reduzir o Crystal 40 para 300 g.",
		}, true},
		{"date only", batch.Tasting{TastedOn: tasted}, true},
		{"appearance zero explicit", batch.Tasting{Appearance: new(0.0)}, true},
		{"overall max score", batch.Tasting{Overall: new(5.0)}, true},
		{"overall decimal", batch.Tasting{Overall: new(4.2)}, true},
		{"impressions only", batch.Tasting{Impressions: "Clean finish."}, true},
		{"next time only", batch.Tasting{NextTime: "Add more Cascade."}, true},
		{"empty", batch.Tasting{}, false},
		{"whitespace notes only", batch.Tasting{Impressions: "   ", NextTime: "\t\n"}, false},
		{"date not midnight UTC", batch.Tasting{TastedOn: notMidnight}, false},
		{"appearance negative", batch.Tasting{Appearance: new(-0.5)}, false},
		{"appearance above max", batch.Tasting{Appearance: new(5.1)}, false},
		{"appearance NaN", batch.Tasting{Appearance: new(math.NaN())}, false},
		{"appearance +Inf", batch.Tasting{Appearance: new(math.Inf(1))}, false},
		{"aroma negative", batch.Tasting{Aroma: new(-1.0)}, false},
		{"aroma above max", batch.Tasting{Aroma: new(6.0)}, false},
		{"flavor negative", batch.Tasting{Flavor: new(-0.1)}, false},
		{"flavor above max", batch.Tasting{Flavor: new(5.5)}, false},
		{"body negative", batch.Tasting{Body: new(-0.5)}, false},
		{"body above max", batch.Tasting{Body: new(5.5)}, false},
		{"carbonation negative", batch.Tasting{Carbonation: new(-0.5)}, false},
		{"carbonation above max", batch.Tasting{Carbonation: new(5.5)}, false},
		{"overall negative", batch.Tasting{Overall: new(-0.5)}, false},
		{"overall above max", batch.Tasting{Overall: new(5.5)}, false},
		{"overall -Inf", batch.Tasting{Overall: new(math.Inf(-1))}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.t.Validate()
			if tt.ok && err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}

			if !tt.ok && !errors.Is(err, batch.ErrInvalidLog) {
				t.Errorf("Validate() error = %v, want %v", err, batch.ErrInvalidLog)
			}
		})
	}
}

func TestNewReport_TastingEmpty(t *testing.T) {
	t.Parallel()

	// Even a completed batch without a tasting record must leave TastingReport empty.
	b := batch.Batch{
		BrewedOn:    batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)),
		PackagedOn:  batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC)),
		CompletedOn: batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)),
	}

	got := report(t, b, paleAle(), batch.Log{}, at(12, 0)).Tasting

	if !got.TastedOn.IsZero() || got.Day != nil || got.DaysAfterPackaging != nil ||
		got.Tasting != nil || got.Overall != nil {
		t.Errorf("empty Tasting = %+v, want all zero/nil", got)
	}
}

func TestNewReport_TastingScreen05(t *testing.T) {
	t.Parallel()

	// Screen 05 wireframe ("4 · Degustação"): brewed 28 nov 2026, packaged
	// 12 dez 2026, tasted 2 jan 2027 (D35, 21 days = 3 weeks after packaging),
	// scores 5, 4, 4.5, 4, 4 -> mean 4.3 / 5.
	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	tasted := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))

	log := batch.Log{
		Tasting: &batch.Tasting{
			TastedOn:    tasted,
			Appearance:  new(5.0),
			Aroma:       new(4.0),
			Flavor:      new(4.5),
			Body:        new(4.0),
			Carbonation: new(4.0),
			Impressions: "Cítrico e floral do Cascade bem presente, final seco. Espuma firme, cor âmbar clara e límpida.",
			NextTime:    "Subir o dry hop para 70 g e reduzir o Crystal 40 para 300 g.",
		},
	}

	got := report(t, batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, paleAle(), log, at(12, 0)).Tasting

	if !got.TastedOn.Equal(tasted) {
		t.Errorf("TastedOn = %v, want %v", got.TastedOn, tasted)
	}

	if got.Day == nil || *got.Day != 35 {
		t.Errorf("Day = %v, want 35", got.Day)
	}

	if got.DaysAfterPackaging == nil || *got.DaysAfterPackaging != 21 {
		t.Errorf("DaysAfterPackaging = %v, want 21", got.DaysAfterPackaging)
	}

	assertScore(t, got.Overall, 4.3)

	if got.Tasting == nil || got.Tasting.Impressions != log.Tasting.Impressions ||
		got.Tasting.NextTime != log.Tasting.NextTime {
		t.Errorf("Tasting = %+v, want copy of recorded tasting", got.Tasting)
	}
}

func TestNewReport_TastingDateFallbackAndEdgeCases(t *testing.T) {
	t.Parallel()

	brewed := batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	packaged := batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	completed := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))
	explicit := batch.Date(time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC))
	beforePackaged := batch.Date(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC))

	tests := []struct {
		name      string
		batch     batch.Batch
		tasting   batch.Tasting
		wantDate  time.Time
		wantDay   *int
		wantAfter *int
	}{
		{
			name:      "falls back to CompletedOn",
			batch:     batch.Batch{BrewedOn: brewed, PackagedOn: packaged, CompletedOn: completed},
			tasting:   batch.Tasting{Impressions: "Great"},
			wantDate:  completed,
			wantDay:   new(35),
			wantAfter: new(21),
		},
		{
			name:      "explicit TastedOn beats CompletedOn",
			batch:     batch.Batch{BrewedOn: brewed, PackagedOn: packaged, CompletedOn: completed},
			tasting:   batch.Tasting{TastedOn: explicit},
			wantDate:  explicit,
			wantDay:   new(28),
			wantAfter: new(14),
		},
		{
			name:      "same day as packaging gives zero days after packaging",
			batch:     batch.Batch{BrewedOn: brewed, PackagedOn: packaged},
			tasting:   batch.Tasting{TastedOn: packaged},
			wantDate:  packaged,
			wantDay:   new(14),
			wantAfter: new(0),
		},
		{
			name:      "tasted before packaging leaves DaysAfterPackaging nil",
			batch:     batch.Batch{BrewedOn: brewed, PackagedOn: packaged},
			tasting:   batch.Tasting{TastedOn: beforePackaged},
			wantDate:  beforePackaged,
			wantDay:   new(12),
			wantAfter: nil,
		},
		{
			name:      "without brew or packaging dates",
			batch:     batch.Batch{},
			tasting:   batch.Tasting{Impressions: "Fresh"},
			wantDate:  time.Time{},
			wantDay:   nil,
			wantAfter: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := report(t, tt.batch, paleAle(), batch.Log{Tasting: &tt.tasting}, at(12, 0)).Tasting

			if !got.TastedOn.Equal(tt.wantDate) {
				t.Errorf("TastedOn = %v, want %v", got.TastedOn, tt.wantDate)
			}

			assertOptionalDay(t, "Day", got.Day, tt.wantDay)
			assertOptionalDay(t, "DaysAfterPackaging", got.DaysAfterPackaging, tt.wantAfter)
		})
	}
}

func TestNewReport_TastingOverall(t *testing.T) {
	t.Parallel()

	t.Run("explicit overall overrides criteria mean", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Tasting: &batch.Tasting{
				Appearance: new(5.0),
				Flavor:     new(2.0),
				Overall:    new(2.5),
			},
		}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		assertScore(t, got.Overall, 2.5)
	})

	t.Run("explicit zero overall overrides criteria mean", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Tasting: &batch.Tasting{
				Appearance: new(4.0),
				Overall:    new(0.0),
			},
		}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		if got.Overall == nil || *got.Overall != 0 {
			t.Errorf("Overall = %v, want 0", got.Overall)
		}
	})

	t.Run("partial criteria average", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Tasting: &batch.Tasting{
				Aroma:  new(4.0),
				Flavor: new(4.5),
				Body:   new(5.0),
			},
		}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		assertScore(t, got.Overall, 4.5)
	})

	t.Run("zero criterion counts in mean", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Tasting: &batch.Tasting{
				Appearance:  new(4.0),
				Carbonation: new(0.0),
			},
		}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		assertScore(t, got.Overall, 2.0)
	})

	t.Run("notes only leaves overall nil", func(t *testing.T) {
		t.Parallel()

		log := batch.Log{
			Tasting: &batch.Tasting{
				Impressions: "Crisp.",
				NextTime:    "More hops.",
			},
		}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		if got.Overall != nil {
			t.Errorf("Overall = %v, want nil", *got.Overall)
		}
	})

	t.Run("report isolates score pointers from log", func(t *testing.T) {
		t.Parallel()

		flavor := 4.5
		log := batch.Log{Tasting: &batch.Tasting{Flavor: &flavor}}
		got := report(t, batch.Batch{}, paleAle(), log, at(12, 0)).Tasting

		flavor = 1.0

		if got.Tasting == nil || got.Tasting.Flavor == nil || *got.Tasting.Flavor != 4.5 {
			t.Errorf("Tasting.Flavor mutated to %v, want 4.5", got.Tasting.Flavor)
		}
	})
}

func assertScore(t *testing.T, got *float64, want float64) {
	t.Helper()

	if got == nil {
		t.Errorf("Overall = nil, want %v", want)

		return
	}

	if math.Abs(*got-want) > 1e-9 {
		t.Errorf("Overall = %v, want %v", *got, want)
	}
}

func assertOptionalDay(t *testing.T, name string, got, want *int) {
	t.Helper()

	if want == nil {
		if got != nil {
			t.Errorf("%s = %d, want nil", name, *got)
		}

		return
	}

	if got == nil || *got != *want {
		t.Errorf("%s = %v, want %d", name, got, *want)
	}
}
