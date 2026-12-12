package presenter_test

import (
	"testing"
	"time"

	"gobrew/internal/presenter"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/style"
)

func TestNewReport_PackagingSectionsEmpty(t *testing.T) {
	t.Parallel()

	got := presenter.NewReport(batch.Report{})

	if got.Carbonation.Carbonation != nil || got.Packaging.Packaging != nil || got.Conditioning.Conditioning != nil ||
		got.Tasting.Tasting != nil || got.Result.AlcoholByVolume.Actual != nil {
		t.Errorf("records must be null, got %+v", got)
	}

	if got.Carbonation.Verdict != "unknown" || got.Conditioning.Status != "" {
		t.Errorf("verdict = %q, status = %q", got.Carbonation.Verdict, got.Conditioning.Status)
	}
}

func TestNewLog_PackagingSteps(t *testing.T) {
	t.Parallel()

	bar := pressure.NewInBar(1.2)
	loss := volume.NewInLiter(0)
	score := 4.0

	got := presenter.NewLog(batch.Log{
		Carbonation: &batch.Carbonation{Method: batch.ForcedCarbonation, Pressure: &bar},
		Packaging:   &batch.Packaging{Losses: &loss, Label: "PQ-07"},
		Conditioning: &batch.Conditioning{
			Days: 14, EndedOn: time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC),
		},
		Tasting: &batch.Tasting{Appearance: &score},
	})

	if got.Carbonation == nil || got.Carbonation.PressureBar == nil || *got.Carbonation.PressureBar != 1.2 {
		t.Errorf("carbonation = %+v", got.Carbonation)
	}

	if got.Packaging == nil || got.Packaging.LossesL == nil || *got.Packaging.LossesL != 0 {
		t.Errorf("packaging = %+v, want losses 0 kept", got.Packaging)
	}

	if got.Conditioning == nil || got.Conditioning.EndedOn != "2027-01-20" {
		t.Errorf("conditioning = %+v", got.Conditioning)
	}

	if got.Tasting == nil || got.Tasting.Appearance == nil || *got.Tasting.Appearance != 4 || got.Tasting.Aroma != nil {
		t.Errorf("tasting = %+v", got.Tasting)
	}
}

func TestNewReport_CarbonationValues(t *testing.T) {
	t.Parallel()

	volumes, sugar := 2.4, mass.NewInGram(96)

	got := presenter.NewReport(batch.Report{
		Carbonation: batch.CarbonationReport{
			StyleTarget:  &style.Range[float64]{Min: 2, Max: 2.6},
			Carbonation:  &batch.Carbonation{Method: batch.PrimingCarbonation, Sugar: carbonation.Sucrose, TargetVolumes: &volumes},
			Volumes:      &volumes,
			Verdict:      style.Within,
			PrimingSugar: &sugar,
		},
	}).Carbonation

	if got.Verdict != "within" || got.StyleTarget == nil || got.StyleTarget.Max != 2.6 || got.PrimingSugar == nil ||
		*got.PrimingSugar != 96 || got.Carbonation == nil || got.Carbonation.Sugar != "sucrose" {
		t.Errorf("carbonation = %+v", got)
	}
}

func TestNewReport_ConditioningValues(t *testing.T) {
	t.Parallel()

	progress, days := 0.5, 7

	got := presenter.NewReport(batch.Report{
		Conditioning: batch.ConditioningReport{Status: batch.CurrentStep, ElapsedDays: &days, Progress: &progress},
	}).Conditioning

	if got.Status != "current" || got.Progress == nil || *got.Progress != 0.5 || got.ElapsedDays == nil || *got.ElapsedDays != 7 {
		t.Errorf("conditioning = %+v", got)
	}
}

func TestNewReport_ResultValues(t *testing.T) {
	t.Parallel()

	abv := 0.052
	og, fg := density.NewInSG(1.050), density.NewInSG(1.010)

	got := presenter.NewReport(batch.Report{
		Result: batch.ResultReport{
			OriginalGravity: batch.Comparison[density.Density]{Planned: og, Actual: &og},
			FinalGravity:    batch.Comparison[density.Density]{Planned: fg},
			AlcoholByVolume: batch.Comparison[float64]{Planned: 0.05, Actual: &abv},
		},
	}).Result

	if got.OG.Actual == nil || *got.OG.Actual != 1.05 || got.FG.Actual != nil || got.AlcoholByVolume.Actual == nil ||
		*got.AlcoholByVolume.Actual != 0.052 || got.AlcoholByVolume.Planned != 0.05 {
		t.Errorf("result = %+v", got)
	}
}
