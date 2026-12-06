package batch_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"gobrew/pkg/batch"
)

func TestBatch_Status(t *testing.T) {
	t.Parallel()

	brewed := day(2026, time.November, 28)
	packaged := day(2026, time.December, 12)
	completed := day(2027, time.January, 2)

	tests := []struct {
		name  string
		batch batch.Batch
		today time.Time
		want  batch.Status
	}{
		{"no dates", batch.Batch{}, brewed, batch.PlannedStatus},
		{"planned only", batch.Batch{PlannedOn: day(2026, time.December, 14)}, brewed, batch.PlannedStatus},
		{"brewed today", batch.Batch{BrewedOn: brewed}, brewed.Add(21 * time.Hour), batch.BrewDayStatus},
		{
			"brewed today, other time zone",
			batch.Batch{BrewedOn: brewed},
			time.Date(2026, time.November, 28, 23, 0, 0, 0, time.FixedZone("BRT", -3*60*60)),
			batch.BrewDayStatus,
		},
		{"day after brewing", batch.Batch{BrewedOn: brewed}, brewed.AddDate(0, 0, 1), batch.FermentingStatus},
		{"packaged", batch.Batch{BrewedOn: brewed, PackagedOn: packaged}, packaged, batch.ConditioningStatus},
		{
			"completed",
			batch.Batch{BrewedOn: brewed, PackagedOn: packaged, CompletedOn: completed},
			completed,
			batch.CompletedStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.batch.Status(tt.today); got != tt.want {
				t.Errorf("Status(%v) = %q, want %q", tt.today, got, tt.want)
			}
		})
	}
}

func TestBatch_Day(t *testing.T) {
	t.Parallel()

	b := batch.Batch{BrewedOn: day(2026, time.November, 28)}

	tests := []struct {
		today time.Time
		want  int
	}{
		{time.Date(2026, time.November, 28, 22, 0, 0, 0, time.UTC), 0},
		{day(2026, time.November, 29), 1},
		{time.Date(2026, time.December, 3, 8, 30, 0, 0, time.UTC), 5},
		{day(2027, time.January, 2), 35},
	}

	for _, tt := range tests {
		if got, ok := b.Day(tt.today); !ok || got != tt.want {
			t.Errorf("Day(%v) = %d, %v; want %d, true", tt.today, got, ok, tt.want)
		}
	}

	if _, ok := (batch.Batch{}).Day(day(2026, time.December, 3)); ok {
		t.Error("Day() of a batch not brewed = true, want false")
	}
}

func TestBatch_Validate(t *testing.T) {
	t.Parallel()

	brewed := day(2026, time.November, 28)
	packaged := day(2026, time.December, 12)

	tests := []struct {
		name  string
		batch batch.Batch
		want  string
	}{
		{"valid", batch.Batch{RecipeID: 1, BrewedOn: brewed, PackagedOn: packaged, CompletedOn: packaged}, ""},
		{"planned only", batch.Batch{RecipeID: 1}, ""},
		{"no recipe", batch.Batch{}, "recipe ID"},
		{"time of day", batch.Batch{RecipeID: 1, BrewedOn: brewed.Add(time.Hour)}, "brew date must be a day"},
		{"packaged, not brewed", batch.Batch{RecipeID: 1, PackagedOn: packaged}, "needs a brew date"},
		{
			"packaged before brewing",
			batch.Batch{RecipeID: 1, BrewedOn: packaged, PackagedOn: brewed},
			"before the brew date",
		},
		{
			"completed, not packaged",
			batch.Batch{RecipeID: 1, BrewedOn: brewed, CompletedOn: packaged},
			"needs a packaging date",
		},
		{
			"completed before packaging",
			batch.Batch{RecipeID: 1, BrewedOn: brewed, PackagedOn: packaged, CompletedOn: brewed},
			"before the packaging date",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.batch.Validate()
			if tt.want == "" {
				if err != nil {
					t.Errorf("Validate() error = %v, want nil", err)
				}

				return
			}

			if !errors.Is(err, batch.ErrInvalidBatch) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() error = %v, want %v with %q", err, batch.ErrInvalidBatch, tt.want)
			}
		})
	}
}

func TestDate(t *testing.T) {
	t.Parallel()

	in := time.Date(2026, time.November, 28, 23, 30, 0, 0, time.FixedZone("BRT", -3*60*60))
	if got, want := batch.Date(in), day(2026, time.November, 28); !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("Date(%v) = %v, want %v", in, got, want)
	}
}

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}
