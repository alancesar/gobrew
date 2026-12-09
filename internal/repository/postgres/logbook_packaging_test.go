package postgres_test

import (
	"errors"
	"testing"
	"time"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/usecase"
)

func TestLogbookRepository_Carbonation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, _, b := logbookOf(t)

	forced := batch.Carbonation{
		Method:      batch.ForcedCarbonation,
		Pressure:    new(pressure.NewInBar(0.83)),
		Temperature: new(temperature.NewInCelsius(4)),
		Elevation:   new(760.0),
		Days:        7,
	}
	saveCarbonation(t, uc, b.ID, forced)
	assertCarbonation(t, getLog(t, uc, b.ID).Carbonation, forced)

	rep, err := uc.Report(ctx, b.ID, brewTime(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Carbonation.StyleTarget == nil || rep.Carbonation.StyleTarget.Min != 2.2 ||
		rep.Carbonation.StyleTarget.Max != 2.7 || rep.Carbonation.Verdict != style.Within {
		t.Errorf("Report().Carbonation = %+v, want target 2.2–2.7 and within", rep.Carbonation)
	}

	// Replace forced carbonation with bottle priming, then add optional fields.
	priming := batch.Carbonation{
		Method:        batch.PrimingCarbonation,
		TargetVolumes: new(2.4),
		Sugar:         carbonation.Dextrose,
	}
	saveCarbonation(t, uc, b.ID, priming)
	assertCarbonation(t, getLog(t, uc, b.ID).Carbonation, priming)

	priming.Temperature = new(temperature.NewInCelsius(20))
	priming.Volume = new(volume.NewInLiter(18.5))
	priming.Days = 14
	saveCarbonation(t, uc, b.ID, priming)
	assertCarbonation(t, getLog(t, uc, b.ID).Carbonation, priming)

	if err := uc.DeleteCarbonation(ctx, b.ID); err != nil {
		t.Fatalf("DeleteCarbonation() error = %v", err)
	}

	if err := uc.DeleteCarbonation(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteCarbonation(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.SaveCarbonation(ctx, -1, forced); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveCarbonation(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got := getLog(t, uc, b.ID).Carbonation; got != nil {
		t.Errorf("Get().Carbonation = %+v, want nil after delete", got)
	}
}

func TestLogbookRepository_Packaging(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	screen05 := batch.Packaging{
		KegVolume:   new(volume.NewInLiter(19)),
		BottleCount: 6,
		BottleSize:  new(volume.New(600, volume.Milliliter)),
		Losses:      new(volume.NewInLiter(0.9)),
		Label:       "PQ-07",
	}
	savePackaging(t, uc, b.ID, screen05)
	assertPackaging(t, getLog(t, uc, b.ID).Packaging, screen05)

	rep, err := uc.Report(ctx, b.ID, brewTime(12, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Packaging.TotalVolume == nil || !same(rep.Packaging.TotalVolume.InLiters(), 22.6) ||
		rep.Packaging.Losses == nil || !same(rep.Packaging.Losses.InLiters(), 0.9) {
		t.Errorf("Report().Packaging = %+v, want 22.6 L total and 0.9 L losses", rep.Packaging)
	}

	// Replace with explicit 0 L losses and no bottles: 0 L must not read back as NULL.
	kegOnly := batch.Packaging{
		KegVolume: new(volume.NewInLiter(18.5)),
		Losses:    new(volume.NewInLiter(0)),
		Label:     "PQ-07B",
	}
	savePackaging(t, uc, b.ID, kegOnly)
	assertPackaging(t, getLog(t, uc, b.ID).Packaging, kegOnly)

	// Omit losses and derive them from a fermenter measurement in the report.
	if _, err := uc.AddMeasurement(ctx, b.ID, batch.Measurement{
		Stage:   batch.PitchingStage,
		TakenAt: brewTime(13, 30),
		Point:   batch.FermenterPoint,
		Volume:  new(volume.NewInLiter(23.5)),
	}); err != nil {
		t.Fatalf("AddMeasurement(fermenter) error = %v", err)
	}

	derived := batch.Packaging{
		KegVolume:   new(volume.NewInLiter(19)),
		BottleCount: 6,
		BottleSize:  new(volume.New(600, volume.Milliliter)),
	}
	savePackaging(t, uc, b.ID, derived)
	assertPackaging(t, getLog(t, uc, b.ID).Packaging, derived)

	rep, err = uc.Report(ctx, b.ID, brewTime(12, 0))
	if err != nil {
		t.Fatalf("Report(derived losses) error = %v", err)
	}

	if rep.Packaging.Losses == nil || !same(rep.Packaging.Losses.InLiters(), 0.9) {
		t.Errorf("Report().Packaging.Losses = %v, want 0.9 L", rep.Packaging.Losses)
	}

	if err := uc.DeletePackaging(ctx, b.ID); err != nil {
		t.Fatalf("DeletePackaging() error = %v", err)
	}

	if err := uc.DeletePackaging(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeletePackaging(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.SavePackaging(ctx, -1, screen05); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SavePackaging(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got := getLog(t, uc, b.ID).Packaging; got != nil {
		t.Errorf("Get().Packaging = %+v, want nil after delete", got)
	}

	// Re-save and verify ON DELETE CASCADE when the batch is deleted.
	savePackaging(t, uc, b.ID, screen05)

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with packaging) error = %v", err)
	}
}

func TestLogbookRepository_Conditioning(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	// Zero celsius must round-trip as 0 °C, not NULL.
	ended := batch.Date(time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC))
	full := batch.Conditioning{
		Days:        7,
		Temperature: new(temperature.NewInCelsius(0)),
		EndedOn:     ended,
		Notes:       "Barril a 0 °C por 7 dias",
	}
	saveConditioning(t, uc, b.ID, full)
	assertConditioning(t, getLog(t, uc, b.ID).Conditioning, full)

	// Upsert with notes only clears days, temperature and ended_on back to NULL.
	notesOnly := batch.Conditioning{
		Notes: "Garrafas: 2 a 3 semanas em temperatura ambiente.",
	}
	saveConditioning(t, uc, b.ID, notesOnly)
	assertConditioning(t, getLog(t, uc, b.ID).Conditioning, notesOnly)

	// Set batch dates and forced carbonation to verify report integration.
	batchUC := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})
	b.BrewedOn = batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	b.PackagedOn = batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	if _, err := batchUC.Update(ctx, b); err != nil {
		t.Fatalf("Batch.Update() error = %v", err)
	}

	saveCarbonation(t, uc, b.ID, batch.Carbonation{
		Method:      batch.ForcedCarbonation,
		Pressure:    new(pressure.NewInBar(0.83)),
		Temperature: new(temperature.NewInCelsius(4)),
		Days:        7,
	})

	rep, err := uc.Report(ctx, b.ID, time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if rep.Conditioning.Status != batch.DoneStep || rep.Conditioning.Days != 7 ||
		rep.Conditioning.Temperature == nil || !same(rep.Conditioning.Temperature.InCelsius(), 4) ||
		!rep.Conditioning.ReadyOn.Equal(ended) {
		t.Errorf("Report().Conditioning = %+v, want done, 7 days, 4 °C, ready %v", rep.Conditioning, ended)
	}

	if err := uc.DeleteConditioning(ctx, b.ID); err != nil {
		t.Fatalf("DeleteConditioning() error = %v", err)
	}

	if err := uc.DeleteConditioning(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteConditioning(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got := getLog(t, uc, b.ID).Conditioning; got != nil {
		t.Errorf("Get().Conditioning = %+v, want nil after delete", got)
	}

	// Re-save and verify ON DELETE CASCADE when the batch is deleted.
	saveConditioning(t, uc, b.ID, full)

	if err := batchUC.Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with conditioning) error = %v", err)
	}
}

func TestLogbookRepository_Tasting(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	batchUC := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{})
	b.BrewedOn = batch.Date(time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC))
	b.PackagedOn = batch.Date(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	if _, err := batchUC.Update(ctx, b); err != nil {
		t.Fatalf("Batch.Update() error = %v", err)
	}

	tasted := batch.Date(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC))
	screen05 := batch.Tasting{
		TastedOn:    tasted,
		Appearance:  new(5.0),
		Aroma:       new(4.0),
		Flavor:      new(4.5),
		Body:        new(4.0),
		Carbonation: new(4.0),
		Impressions: "Cítrico e floral do Cascade bem presente, final seco. Espuma firme, cor âmbar clara e límpida.",
		NextTime:    "Subir o dry hop para 70 g e reduzir o Crystal 40 para 300 g.",
	}
	saveTasting(t, uc, b.ID, screen05)
	assertTasting(t, getLog(t, uc, b.ID).Tasting, screen05)

	rep, err := uc.Report(ctx, b.ID, time.Date(2027, time.January, 2, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if !rep.Tasting.TastedOn.Equal(tasted) || rep.Tasting.Day == nil || *rep.Tasting.Day != 35 ||
		rep.Tasting.DaysAfterPackaging == nil || *rep.Tasting.DaysAfterPackaging != 21 ||
		rep.Tasting.Overall == nil || !same(*rep.Tasting.Overall, 4.3) {
		t.Errorf("Report().Tasting = %+v, want tasted %v, D35, 21 days after packaging, overall 4.3", rep.Tasting, tasted)
	}

	// Explicit 0 score and explicit overall must round-trip as 0 / value, not NULL.
	zeroScore := batch.Tasting{
		Carbonation: new(0.0),
		Overall:     new(1.5),
	}
	saveTasting(t, uc, b.ID, zeroScore)
	assertTasting(t, getLog(t, uc, b.ID).Tasting, zeroScore)

	// Upsert with notes only clears date and all scores back to NULL.
	notesOnly := batch.Tasting{
		NextTime: "Drop fermentation temp by 1 °C.",
	}
	saveTasting(t, uc, b.ID, notesOnly)
	assertTasting(t, getLog(t, uc, b.ID).Tasting, notesOnly)

	if err := uc.DeleteTasting(ctx, b.ID); err != nil {
		t.Fatalf("DeleteTasting() error = %v", err)
	}

	if err := uc.DeleteTasting(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteTasting(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got := getLog(t, uc, b.ID).Tasting; got != nil {
		t.Errorf("Get().Tasting = %+v, want nil after delete", got)
	}

	// Re-save and verify ON DELETE CASCADE when the batch is deleted.
	saveTasting(t, uc, b.ID, screen05)

	if err := batchUC.Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with tasting) error = %v", err)
	}
}

func saveCarbonation(t *testing.T, uc *usecase.Logbook, batchID int64, c batch.Carbonation) {
	t.Helper()

	if err := uc.SaveCarbonation(t.Context(), batchID, c); err != nil {
		t.Fatalf("SaveCarbonation(%s) error = %v", c.Method, err)
	}
}

func savePackaging(t *testing.T, uc *usecase.Logbook, batchID int64, p batch.Packaging) {
	t.Helper()

	if err := uc.SavePackaging(t.Context(), batchID, p); err != nil {
		t.Fatalf("SavePackaging() error = %v", err)
	}
}

func saveConditioning(t *testing.T, uc *usecase.Logbook, batchID int64, c batch.Conditioning) {
	t.Helper()

	if err := uc.SaveConditioning(t.Context(), batchID, c); err != nil {
		t.Fatalf("SaveConditioning() error = %v", err)
	}
}

func saveTasting(t *testing.T, uc *usecase.Logbook, batchID int64, tasting batch.Tasting) {
	t.Helper()

	if err := uc.SaveTasting(t.Context(), batchID, tasting); err != nil {
		t.Fatalf("SaveTasting() error = %v", err)
	}
}

func assertCarbonation(t *testing.T, got *batch.Carbonation, want batch.Carbonation) {
	t.Helper()

	if got == nil {
		t.Fatalf("carbonation = nil, want %+v", want)
	}

	if got.Method != want.Method || got.Sugar != want.Sugar || got.Days != want.Days ||
		!sameValue(got.Pressure, want.Pressure, pressure.Pressure.InBar) ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.Elevation, want.Elevation, func(v float64) float64 { return v }) ||
		!sameValue(got.TargetVolumes, want.TargetVolumes, func(v float64) float64 { return v }) ||
		!sameValue(got.Volume, want.Volume, volume.Volume.InLiters) {
		t.Errorf("carbonation = %+v, want %+v", *got, want)
	}
}

func assertPackaging(t *testing.T, got *batch.Packaging, want batch.Packaging) {
	t.Helper()

	if got == nil {
		t.Fatalf("packaging = nil, want %+v", want)
	}

	if got.BottleCount != want.BottleCount || got.Label != want.Label ||
		!sameValue(got.KegVolume, want.KegVolume, volume.Volume.InLiters) ||
		!sameValue(got.BottleSize, want.BottleSize, volume.Volume.InLiters) ||
		!sameValue(got.Losses, want.Losses, volume.Volume.InLiters) {
		t.Errorf("packaging = %+v, want %+v", *got, want)
	}
}

func assertConditioning(t *testing.T, got *batch.Conditioning, want batch.Conditioning) {
	t.Helper()

	if got == nil {
		t.Fatalf("conditioning = nil, want %+v", want)
	}

	if got.Days != want.Days || !got.EndedOn.Equal(want.EndedOn) || got.Notes != want.Notes ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) {
		t.Errorf("conditioning = %+v, want %+v", *got, want)
	}
}

func assertTasting(t *testing.T, got *batch.Tasting, want batch.Tasting) {
	t.Helper()

	if got == nil {
		t.Fatalf("tasting = nil, want %+v", want)
	}

	identity := func(v float64) float64 { return v }
	if !got.TastedOn.Equal(want.TastedOn) || got.Impressions != want.Impressions || got.NextTime != want.NextTime ||
		!sameValue(got.Appearance, want.Appearance, identity) ||
		!sameValue(got.Aroma, want.Aroma, identity) ||
		!sameValue(got.Flavor, want.Flavor, identity) ||
		!sameValue(got.Body, want.Body, identity) ||
		!sameValue(got.Carbonation, want.Carbonation, identity) ||
		!sameValue(got.Overall, want.Overall, identity) {
		t.Errorf("tasting = %+v, want %+v", *got, want)
	}
}
