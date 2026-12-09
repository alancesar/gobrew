package usecase_test

import (
	"errors"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/usecase"
)

func TestLogbook_Carbonation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	forced := batch.Carbonation{
		Method:      batch.ForcedCarbonation,
		Pressure:    new(pressure.NewInBar(0.83)),
		Temperature: new(temperature.NewInCelsius(4)),
		Elevation:   new(760.0),
		Days:        7,
	}
	if err := uc.SaveCarbonation(ctx, b.ID, forced); err != nil {
		t.Fatalf("SaveCarbonation(forced) error = %v", err)
	}

	rep, err := uc.Report(ctx, b.ID, brewDay(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Carbonation.Volumes == nil || *rep.Carbonation.Volumes < 2.39 || *rep.Carbonation.Volumes > 2.41 {
		t.Errorf("Report().Carbonation.Volumes = %v, want ~2.40", rep.Carbonation.Volumes)
	}

	priming := batch.Carbonation{
		Method:        batch.PrimingCarbonation,
		TargetVolumes: new(2.4),
		Sugar:         carbonation.Sucrose,
		Temperature:   new(temperature.NewInCelsius(20)),
		Days:          14,
	}
	if err := uc.SaveCarbonation(ctx, b.ID, priming); err != nil {
		t.Fatalf("SaveCarbonation(priming) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if log.Carbonation == nil || log.Carbonation.Method != batch.PrimingCarbonation || log.Carbonation.Sugar != carbonation.Sucrose {
		t.Errorf("Get().Carbonation = %+v, want priming with sucrose", log.Carbonation)
	}

	if err := uc.DeleteCarbonation(ctx, b.ID); err != nil {
		t.Errorf("DeleteCarbonation() error = %v", err)
	}
}

func TestLogbook_CarbonationErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	forced := batch.Carbonation{
		Method:      batch.ForcedCarbonation,
		Pressure:    new(pressure.NewInBar(0.83)),
		Temperature: new(temperature.NewInCelsius(4)),
	}

	if err := uc.SaveCarbonation(ctx, b.ID, batch.Carbonation{Method: batch.ForcedCarbonation}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveCarbonation(invalid) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	for name, err := range map[string]error{
		"save unknown batch":   uc.SaveCarbonation(ctx, -1, forced),
		"delete missing":       uc.DeleteCarbonation(ctx, b.ID),
		"delete unknown batch": uc.DeleteCarbonation(ctx, -1),
	} {
		if !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("%s: error = %v, want %v", name, err, usecase.ErrNotFound)
		}
	}
}

func TestLogbook_Packaging(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	pkg := batch.Packaging{
		KegVolume:   new(volume.NewInLiter(19)),
		BottleCount: 6,
		BottleSize:  new(volume.New(600, volume.Milliliter)),
		Losses:      new(volume.NewInLiter(0.9)),
		Label:       "PQ-07",
	}
	if err := uc.SavePackaging(ctx, b.ID, pkg); err != nil {
		t.Fatalf("SavePackaging() error = %v", err)
	}

	rep, err := uc.Report(ctx, b.ID, brewDay(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Packaging.TotalVolume == nil || rep.Packaging.TotalVolume.InLiters() < 22.59 ||
		rep.Packaging.TotalVolume.InLiters() > 22.61 {
		t.Errorf("Report().Packaging.TotalVolume = %v, want 22.6 L", rep.Packaging.TotalVolume)
	}

	updated := batch.Packaging{
		KegVolume: new(volume.NewInLiter(18.5)),
		Label:     "PQ-07B",
	}
	if err := uc.SavePackaging(ctx, b.ID, updated); err != nil {
		t.Fatalf("SavePackaging(replace) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if log.Packaging == nil || log.Packaging.Label != "PQ-07B" || log.Packaging.BottleCount != 0 {
		t.Errorf("Get().Packaging = %+v, want replaced keg-only packaging", log.Packaging)
	}

	if err := uc.DeletePackaging(ctx, b.ID); err != nil {
		t.Errorf("DeletePackaging() error = %v", err)
	}
}

func TestLogbook_PackagingErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	valid := batch.Packaging{KegVolume: new(volume.NewInLiter(19))}

	if err := uc.SavePackaging(ctx, b.ID, batch.Packaging{}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SavePackaging(empty) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	for name, err := range map[string]error{
		"save unknown batch":   uc.SavePackaging(ctx, -1, valid),
		"delete missing":       uc.DeletePackaging(ctx, b.ID),
		"delete unknown batch": uc.DeletePackaging(ctx, -1),
	} {
		if !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("%s: error = %v, want %v", name, err, usecase.ErrNotFound)
		}
	}
}

func TestLogbook_Conditioning(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	ended := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
	cond := batch.Conditioning{
		Days:        7,
		Temperature: new(temperature.NewInCelsius(4)),
		EndedOn:     ended,
		Notes:       "Barril a 4 °C por 7 dias",
	}
	if err := uc.SaveConditioning(ctx, b.ID, cond); err != nil {
		t.Fatalf("SaveConditioning() error = %v", err)
	}

	rep, err := uc.Report(ctx, b.ID, brewDay(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Conditioning.Status != batch.DoneStep || rep.Conditioning.Days != 7 ||
		!rep.Conditioning.EndedOn.Equal(ended) {
		t.Errorf("Report().Conditioning = %+v, want done with 7 days ended %v", rep.Conditioning, ended)
	}

	updated := batch.Conditioning{
		Notes: "Garrafas: 2 a 3 semanas em temperatura ambiente.",
	}
	if err := uc.SaveConditioning(ctx, b.ID, updated); err != nil {
		t.Fatalf("SaveConditioning(replace) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if log.Conditioning == nil || log.Conditioning.Days != 0 || log.Conditioning.Temperature != nil ||
		!log.Conditioning.EndedOn.IsZero() || log.Conditioning.Notes != updated.Notes {
		t.Errorf("Get().Conditioning = %+v, want replaced notes-only conditioning", log.Conditioning)
	}

	if err := uc.DeleteConditioning(ctx, b.ID); err != nil {
		t.Errorf("DeleteConditioning() error = %v", err)
	}
}

func TestLogbook_ConditioningErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	valid := batch.Conditioning{Days: 7}

	if err := uc.SaveConditioning(ctx, b.ID, batch.Conditioning{}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveConditioning(empty) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	for name, err := range map[string]error{
		"save unknown batch":   uc.SaveConditioning(ctx, -1, valid),
		"delete missing":       uc.DeleteConditioning(ctx, b.ID),
		"delete unknown batch": uc.DeleteConditioning(ctx, -1),
	} {
		if !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("%s: error = %v, want %v", name, err, usecase.ErrNotFound)
		}
	}
}

func TestLogbook_Tasting(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	tasted := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))
	tasting := batch.Tasting{
		TastedOn:    tasted,
		Appearance:  new(5.0),
		Aroma:       new(4.0),
		Flavor:      new(4.5),
		Body:        new(4.0),
		Carbonation: new(4.0),
		Impressions: "Cítrico e floral do Cascade bem presente, final seco.",
		NextTime:    "Subir o dry hop para 70 g e reduzir o Crystal 40 para 300 g.",
	}
	if err := uc.SaveTasting(ctx, b.ID, tasting); err != nil {
		t.Fatalf("SaveTasting() error = %v", err)
	}

	rep, err := uc.Report(ctx, b.ID, brewDay(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if !rep.Tasting.TastedOn.Equal(tasted) {
		t.Errorf("Report().Tasting.TastedOn = %v, want %v", rep.Tasting.TastedOn, tasted)
	}

	assertFloatPtr(t, "Report().Tasting.Overall", rep.Tasting.Overall, 4.3)

	updated := batch.Tasting{
		Overall:  new(4.6),
		NextTime: "Keep the same hopping schedule.",
	}
	if err := uc.SaveTasting(ctx, b.ID, updated); err != nil {
		t.Fatalf("SaveTasting(replace) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if log.Tasting == nil {
		t.Fatal("Get().Tasting = nil, want replaced tasting")
	}

	if !log.Tasting.TastedOn.IsZero() || log.Tasting.Appearance != nil || log.Tasting.NextTime != updated.NextTime {
		t.Errorf("Get().Tasting = %+v, want cleared date/criteria and updated notes", *log.Tasting)
	}

	assertFloatPtr(t, "Get().Tasting.Overall", log.Tasting.Overall, 4.6)

	if err := uc.DeleteTasting(ctx, b.ID); err != nil {
		t.Errorf("DeleteTasting() error = %v", err)
	}
}

func TestLogbook_TastingErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	valid := batch.Tasting{Overall: new(4.3)}

	if err := uc.SaveTasting(ctx, b.ID, batch.Tasting{}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveTasting(empty) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	for name, err := range map[string]error{
		"save unknown batch":   uc.SaveTasting(ctx, -1, valid),
		"delete missing":       uc.DeleteTasting(ctx, b.ID),
		"delete unknown batch": uc.DeleteTasting(ctx, -1),
	} {
		if !errors.Is(err, usecase.ErrNotFound) {
			t.Errorf("%s: error = %v, want %v", name, err, usecase.ErrNotFound)
		}
	}
}

func assertFloatPtr(t *testing.T, name string, got *float64, want float64) {
	t.Helper()

	if got == nil || *got < want-1e-9 || *got > want+1e-9 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}
