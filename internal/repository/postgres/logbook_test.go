package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/usecase"
)

type (
	// noPhotos is a photo storage that holds nothing: the repository tests
	// do not upload.
	noPhotos struct{}
)

func (noPhotos) PresignUpload(context.Context, string, string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{}, nil
}

func (noPhotos) PresignDownload(context.Context, string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{}, nil
}

func (noPhotos) Stat(context.Context, string) (string, error) {
	return "", usecase.ErrNotFound
}

func (noPhotos) Delete(context.Context, ...string) error {
	return nil
}

func (noPhotos) DeletePrefix(context.Context, string) error {
	return nil
}

func TestLogbookRepository(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, rec, b := logbookOf(t)

	// Saved out of brew-day order, and the mash twice.
	steps := []batch.StepLog{
		{Stage: batch.MashStage, StartedAt: brewTime(8, 15)},
		{Stage: batch.PreparationStage, StartedAt: brewTime(7, 40), CompletedAt: brewTime(8, 0)},
		{Stage: batch.MashStage, StartedAt: brewTime(8, 15), CompletedAt: brewTime(9, 30)},
	}
	for _, s := range steps {
		if err := uc.SaveStep(ctx, b.ID, s); err != nil {
			t.Fatalf("SaveStep(%s) error = %v", s.Stage, err)
		}
	}

	boil := slices.IndexFunc(rec.Hops, func(h recipe.Hop) bool { return h.Application.Type == hop.BoilApplication })
	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: boil, AddedAt: brewTime(10, 15)}); err != nil {
		t.Fatalf("SaveHopAddition() error = %v", err)
	}

	pH, preBoil := mashPH(), preBoilReading()
	for _, m := range []*batch.Measurement{&preBoil, &pH} {
		stored, err := uc.AddMeasurement(ctx, b.ID, *m)
		if err != nil {
			t.Fatalf("AddMeasurement(%s) error = %v", m.Description, err)
		}

		*m = stored
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.Steps) != 2 || got.Steps[0].Stage != batch.PreparationStage || got.Steps[1].Status() != batch.DoneStep {
		t.Errorf("Get().Steps = %+v, want preparation, then the completed mash", got.Steps)
	}

	if len(got.HopAdditions) != 1 || got.HopAdditions[0].Hop != boil || !got.HopAdditions[0].AddedAt.Equal(brewTime(10, 15)) {
		t.Errorf("Get().HopAdditions = %+v, want hop %d at 10:15", got.HopAdditions, boil)
	}

	if len(got.Measurements) != 2 {
		t.Fatalf("Get().Measurements has %d, want 2", len(got.Measurements))
	}

	assertMeasurement(t, got.Measurements[0], pH)
	assertMeasurement(t, got.Measurements[1], preBoil)
}

func TestLogbookRepository_MiscAddition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, rec, b := logbookOf(t)

	fining := slices.IndexFunc(rec.Misc, func(m recipe.Misc) bool { return m.Use == recipe.BoilMisc })
	for _, at := range []time.Time{brewTime(10, 55), brewTime(11, 0)} { // the second replaces the first
		if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: fining, AddedAt: at}); err != nil {
			t.Fatalf("SaveMiscAddition() error = %v", err)
		}
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.MiscAdditions) != 1 || got.MiscAdditions[0].Misc != fining ||
		!got.MiscAdditions[0].AddedAt.Equal(brewTime(11, 0)) {
		t.Errorf("Get().MiscAdditions = %+v, want misc %d at 11:00", got.MiscAdditions, fining)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, fining); err != nil {
		t.Errorf("DeleteMiscAddition() error = %v", err)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, fining); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbookRepository_UnknownBatch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repository := postgres.NewLogbookRepository(open(t))

	if _, err := repository.Get(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	step := batch.StepLog{Stage: batch.MashStage, StartedAt: brewTime(8, 15)}
	if err := repository.SaveStep(ctx, -1, step); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveStep(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	addition := batch.HopAddition{AddedAt: brewTime(10, 15)}
	if err := repository.SaveHopAddition(ctx, -1, addition); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveHopAddition(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveMiscAddition(ctx, -1, batch.MiscAddition{AddedAt: brewTime(11, 0)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMiscAddition(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := repository.CreateMeasurement(ctx, -1, mashPH()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateMeasurement(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := repository.CreateEvent(ctx, -1, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreateEvent(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.SaveConditioning(ctx, -1, batch.Conditioning{Days: 7}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveConditioning(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.DeleteConditioning(ctx, -1); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteConditioning(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbookRepository_Events(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, rec, b := logbookOf(t)
	_, _, other := logbookOf(t)

	dryHopIndex := slices.IndexFunc(rec.Hops, func(h recipe.Hop) bool {
		return h.Application.Type == hop.DryHoppingApplication
	})

	// Added out of order: the cold crash, a dry hop, then the pitch at 0 °C.
	coldCrash := batch.Event{
		Kind: batch.ColdCrashEvent, StartDay: 11, EndDay: 13, Description: "2 °C por 3 dias",
		Temperature: new(temperature.NewInCelsius(2)),
	}
	dryHop := batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: &dryHopIndex}
	pitch := batch.Event{
		Kind: batch.PitchEvent, StartedAt: brewTime(13, 55), EndedAt: brewTime(13, 55),
		Temperature: new(temperature.NewInCelsius(0)), Quantity: mass.NewInGram(23), Generation: 1, Hydrated: true,
	}

	for _, e := range []*batch.Event{&coldCrash, &dryHop, &pitch} {
		stored, err := uc.AddEvent(ctx, b.ID, *e)
		if err != nil {
			t.Fatalf("AddEvent(%s) error = %v", e.Kind, err)
		}

		*e = stored
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.Events) != 3 {
		t.Fatalf("Get().Events has %d, want 3", len(got.Events))
	}

	assertEvent(t, got.Events[0], pitch)
	assertEvent(t, got.Events[1], dryHop)
	assertEvent(t, got.Events[2], coldCrash)

	// A second pitch breaks the unique index, past the use case.
	repository := postgres.NewLogbookRepository(db)
	if _, err := repository.CreateEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent}); err == nil {
		t.Error("CreateEvent(second pitch) error = nil, want a unique violation")
	}

	dryHop.StartedAt = brewTime(9, 0).AddDate(0, 0, 7)
	if err := uc.UpdateEvent(ctx, b.ID, dryHop); err != nil {
		t.Fatalf("UpdateEvent() error = %v", err)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || !got.Events[1].StartedAt.Equal(dryHop.StartedAt) {
		t.Errorf("Get() after UpdateEvent = %+v, %v; want the dry hop started", got.Events, err)
	}

	if err := uc.UpdateEvent(ctx, other.ID, dryHop); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, other.ID, pitch.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteEvent(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); err != nil {
		t.Errorf("DeleteEvent() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with events) error = %v", err)
	}
}

func TestLogbookRepository_UpdateDelete(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, _, b := logbookOf(t)
	_, _, other := logbookOf(t)

	m, err := uc.AddMeasurement(ctx, b.ID, preBoilReading())
	if err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	// Clear the volume, record a refractometer reading instead.
	m.Volume, m.Gravity = nil, new(density.NewInBrix(10.4))
	if err := uc.UpdateMeasurement(ctx, b.ID, m); err != nil {
		t.Fatalf("UpdateMeasurement() error = %v", err)
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertMeasurement(t, got.Measurements[0], m)

	if err := uc.UpdateMeasurement(ctx, other.ID, m); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMeasurement(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, other.ID, m.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMeasurement(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, m.ID); err != nil {
		t.Errorf("DeleteMeasurement() error = %v", err)
	}

	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.BoilStage, StartedAt: brewTime(10, 15)}); err != nil {
		t.Fatalf("SaveStep() error = %v", err)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); err != nil {
		t.Errorf("DeleteStep() error = %v", err)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteStep(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteHopAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteHopAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || len(got.Steps)+len(got.Measurements) != 0 {
		t.Errorf("Get() after deletes = %+v, %v; want an empty log", got, err)
	}
}

func TestLogbookRepository_DeleteBatch(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	uc, _, b := logbookOf(t)

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilReading()); err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with a log) error = %v", err)
	}

	if _, err := uc.Get(ctx, b.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Get(deleted batch) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbookRepository_Incidents(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, _, b := logbookOf(t)
	_, _, other := logbookOf(t)

	// Added out of order: read back by time.
	later := addIncident(t, uc, b.ID, blowOff())
	earlier := addIncident(t, uc, b.ID, batch.Incident{
		Stage: batch.BoilStage, OccurredAt: brewTime(10, 30), Title: "Boilover", Severity: batch.LowSeverity,
	})

	if _, err := uc.AddIncident(ctx, b.ID+1_000_000, earlier); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddIncident(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	later.Severity, later.Title = batch.HighSeverity, "Blow-off transbordou de novo"
	if err := uc.UpdateIncident(ctx, b.ID, later); err != nil {
		t.Fatalf("UpdateIncident() error = %v", err)
	}

	if err := uc.UpdateIncident(ctx, other.ID, later); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateIncident(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertIncidents(t, got.Incidents, []batch.Incident{earlier, later})

	if err := uc.DeleteIncident(ctx, other.ID, later.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteIncident(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteIncident(ctx, b.ID, later.ID); err != nil {
		t.Fatalf("DeleteIncident() error = %v", err)
	}

	if got, err := uc.Get(ctx, b.ID); err != nil || len(got.Incidents) != 1 {
		t.Errorf("Get() after DeleteIncident = %d incidents, %v; want 1", len(got.Incidents), err)
	}
}

func TestLogbookRepository_Photos(t *testing.T) {
	t.Parallel()

	db := open(t)
	ctx := t.Context()
	repository := postgres.NewLogbookRepository(db)
	uc, _, b := logbookOf(t)
	_, _, other := logbookOf(t)
	inc := addIncident(t, uc, b.ID, blowOff())

	inc.Photos = []batch.Photo{
		{Key: incidentKey(b.ID, inc.ID, "a.jpg"), ContentType: "image/jpeg", UploadedAt: brewTime(11, 0)},
		{Key: incidentKey(b.ID, inc.ID, "b.png"), ContentType: "image/png", UploadedAt: brewTime(11, 5)},
	}

	var err error
	for i, p := range inc.Photos {
		if inc.Photos[i].ID, err = repository.CreatePhoto(ctx, b.ID, inc.ID, p); err != nil {
			t.Fatalf("CreatePhoto(%s) error = %v", p.Key, err)
		}
	}

	if _, err := repository.CreatePhoto(ctx, other.ID, inc.ID, inc.Photos[0]); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("CreatePhoto(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	got, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	assertIncidents(t, got.Incidents, []batch.Incident{inc})

	if err := repository.DeletePhoto(ctx, other.ID, inc.ID, inc.Photos[0].ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeletePhoto(other batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := repository.DeletePhoto(ctx, b.ID, inc.ID, inc.Photos[0].ID); err != nil {
		t.Fatalf("DeletePhoto() error = %v", err)
	}

	if err := usecase.NewBatch(postgres.NewBatchRepository(db), noPhotos{}).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete(batch with a photo) error = %v", err)
	}

	var left int
	if err := db.GetContext(ctx, &left, "SELECT count(*) FROM batch_incident_photo WHERE incident_id = $1",
		inc.ID); err != nil || left != 0 {
		t.Errorf("photos left after Delete(batch) = %d, %v; want 0", left, err)
	}
}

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

func saveConditioning(t *testing.T, uc *usecase.Logbook, batchID int64, c batch.Conditioning) {
	t.Helper()

	if err := uc.SaveConditioning(t.Context(), batchID, c); err != nil {
		t.Fatalf("SaveConditioning() error = %v", err)
	}
}

func savePackaging(t *testing.T, uc *usecase.Logbook, batchID int64, p batch.Packaging) {
	t.Helper()

	if err := uc.SavePackaging(t.Context(), batchID, p); err != nil {
		t.Fatalf("SavePackaging() error = %v", err)
	}
}

func saveCarbonation(t *testing.T, uc *usecase.Logbook, batchID int64, c batch.Carbonation) {
	t.Helper()

	if err := uc.SaveCarbonation(t.Context(), batchID, c); err != nil {
		t.Fatalf("SaveCarbonation(%s) error = %v", c.Method, err)
	}
}

func getLog(t *testing.T, uc *usecase.Logbook, batchID int64) batch.Log {
	t.Helper()

	log, err := uc.Get(t.Context(), batchID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	return log
}

// assertIncidents compares the incidents and their photos, times by
// instant.
func assertIncidents(t *testing.T, got, want []batch.Incident) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d incidents, want %d", len(got), len(want))
	}

	for i := range want {
		g, w := got[i], want[i]
		if g.ID != w.ID || g.Stage != w.Stage || !g.OccurredAt.Equal(w.OccurredAt) || g.Title != w.Title ||
			g.Description != w.Description || g.Severity != w.Severity || len(g.Photos) != len(w.Photos) {
			t.Errorf("incident %d = %+v, want %+v", i, g, w)

			continue
		}

		for j := range w.Photos {
			gp, wp := g.Photos[j], w.Photos[j]
			if gp.ID != wp.ID || gp.Key != wp.Key || gp.ContentType != wp.ContentType || !gp.UploadedAt.Equal(wp.UploadedAt) {
				t.Errorf("incident %d photo %d = %+v, want %+v", i, j, gp, wp)
			}
		}
	}
}

// addIncident stores the incident of the batch.
func addIncident(t *testing.T, uc *usecase.Logbook, batchID int64, i batch.Incident) batch.Incident {
	t.Helper()

	stored, err := uc.AddIncident(t.Context(), batchID, i)
	if err != nil {
		t.Fatalf("AddIncident(%s) error = %v", i.Title, err)
	}

	return stored
}

// blowOff is the incident of screen 04.
func blowOff() batch.Incident {
	return batch.Incident{
		Stage:       batch.FermentationStage,
		OccurredAt:  brewTime(9, 0).AddDate(0, 0, 2),
		Title:       "Blow-off transbordou",
		Description: "Mangueira trocada, sem contaminação aparente",
		Severity:    batch.MediumSeverity,
	}
}

// incidentKey returns the key of a photo of the incident, unique to the
// batch.
func incidentKey(batchID, incidentID int64, name string) string {
	return fmt.Sprintf("batches/%d/incidents/%d/%s", batchID, incidentID, name)
}

// logbookOf returns the logbook use case, a stored recipe and a batch of it.
func logbookOf(t *testing.T) (*usecase.Logbook, recipe.Recipe, batch.Batch) {
	t.Helper()

	db := open(t)
	recipeRepository := postgres.NewRecipeRepository(db)
	batchRepository := postgres.NewBatchRepository(db)

	rec, b := usedRecipe(t, usecase.NewRecipe(recipeRepository), usecase.NewBatch(batchRepository, noPhotos{}))

	return usecase.NewLogbook(postgres.NewLogbookRepository(db), batchRepository, recipeRepository, noPhotos{}), rec, b
}

// mashPH is a measurement at 0 °C, which must not read back as NULL.
func mashPH() batch.Measurement {
	return batch.Measurement{
		Stage:       batch.MashStage,
		TakenAt:     brewTime(8, 45),
		Description: "pH da mostura",
		Temperature: new(temperature.NewInCelsius(0)),
		PH:          new(5.4),
	}
}

func preBoilReading() batch.Measurement {
	return batch.Measurement{
		Stage:       batch.LauteringStage,
		TakenAt:     brewTime(9, 50),
		Point:       batch.PreBoilPoint,
		Description: "Pré-fervura",
		Volume:      new(volume.NewInLiter(28.4)),
		Gravity:     new(density.NewInSG(1.041)),
	}
}

func assertMeasurement(t *testing.T, got, want batch.Measurement) {
	t.Helper()

	if got.ID != want.ID || got.Stage != want.Stage || !got.TakenAt.Equal(want.TakenAt) ||
		got.Point != want.Point || got.Description != want.Description ||
		!sameValue(got.Volume, want.Volume, volume.Volume.InLiters) ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.PH, want.PH, func(v float64) float64 { return v }) ||
		!sameValue(got.Gravity, want.Gravity, density.Density.Amount) ||
		(got.Gravity != nil && got.Gravity.Unit() != want.Gravity.Unit()) {
		t.Errorf("measurement = %s, want %s", describe(got), describe(want))
	}
}

func assertEvent(t *testing.T, got, want batch.Event) {
	t.Helper()

	if got.ID != want.ID || got.Kind != want.Kind || got.StartDay != want.StartDay || got.EndDay != want.EndDay ||
		!got.StartedAt.Equal(want.StartedAt) || !got.EndedAt.Equal(want.EndedAt) ||
		got.Description != want.Description ||
		!sameValue(got.Temperature, want.Temperature, temperature.Temperature.InCelsius) ||
		!sameValue(got.Hop, want.Hop, func(i int) float64 { return float64(i) }) ||
		!same(got.Quantity.InGrams(), want.Quantity.InGrams()) ||
		got.Generation != want.Generation || got.Hydrated != want.Hydrated {
		t.Errorf("event = %+v, want %+v", got, want)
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

// sameValue reports whether a and b are both nil, or both set to the same
// value.
func sameValue[T any](a, b *T, value func(T) float64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return same(value(*a), value(*b))
}

func describe(m batch.Measurement) string {
	return m.Description + " " + m.TakenAt.Format(time.RFC3339)
}

// brewTime returns a time on the brew day of the screens, 28 Nov 2026.
func brewTime(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
