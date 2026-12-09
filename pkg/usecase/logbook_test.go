package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/hop"
	"gobrew/pkg/usecase"
)

type (
	// logs is an in-memory logbook repository over the batches of a batch
	// repository.
	logs struct {
		batches *batches
		items   map[int64]*batch.Log
		next    int64
	}

	// photos is an in-memory photo storage: the content type of each
	// object, by key.
	photos struct {
		objects map[string]string
	}
)

func newLogs(b *batches) *logs {
	return &logs{batches: b, items: map[int64]*batch.Log{}}
}

func newPhotos() *photos {
	return &photos{objects: map[string]string{}}
}

func (l *logs) Get(ctx context.Context, batchID int64) (batch.Log, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return batch.Log{}, err
	}

	incidents := make([]batch.Incident, len(log.Incidents))
	for i, inc := range log.Incidents {
		inc.Photos = slices.Clone(inc.Photos)
		incidents[i] = inc
	}

	var carb *batch.Carbonation
	if log.Carbonation != nil {
		c := *log.Carbonation
		carb = &c
	}

	var pkg *batch.Packaging
	if log.Packaging != nil {
		p := *log.Packaging
		pkg = &p
	}

	var cond *batch.Conditioning
	if log.Conditioning != nil {
		c := *log.Conditioning
		cond = &c
	}

	return batch.Log{
		Steps:         slices.Clone(log.Steps),
		HopAdditions:  slices.Clone(log.HopAdditions),
		MiscAdditions: slices.Clone(log.MiscAdditions),
		Measurements:  slices.Clone(log.Measurements),
		Events:        slices.Clone(log.Events),
		Incidents:     incidents,
		Carbonation:   carb,
		Packaging:     pkg,
		Conditioning:  cond,
	}, nil
}

func (l *logs) SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Steps = append(slices.DeleteFunc(log.Steps, func(x batch.StepLog) bool { return x.Stage == s.Stage }), s)

	return nil
}

func (l *logs) DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.Steps)
	if log.Steps = slices.DeleteFunc(log.Steps, func(x batch.StepLog) bool { return x.Stage == stage }); len(log.Steps) == n {
		return fmt.Errorf("step %s: %w", stage, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.HopAdditions = append(slices.DeleteFunc(log.HopAdditions, func(x batch.HopAddition) bool { return x.Hop == a.Hop }), a)

	return nil
}

func (l *logs) DeleteHopAddition(ctx context.Context, batchID int64, hopIndex int) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.HopAdditions)
	if log.HopAdditions = slices.DeleteFunc(log.HopAdditions, func(x batch.HopAddition) bool { return x.Hop == hopIndex }); len(log.HopAdditions) == n {
		return fmt.Errorf("hop %d: %w", hopIndex, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.MiscAdditions = append(slices.DeleteFunc(log.MiscAdditions, func(x batch.MiscAddition) bool { return x.Misc == a.Misc }), a)

	return nil
}

func (l *logs) DeleteMiscAddition(ctx context.Context, batchID int64, miscIndex int) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.MiscAdditions)
	if log.MiscAdditions = slices.DeleteFunc(log.MiscAdditions, func(x batch.MiscAddition) bool { return x.Misc == miscIndex }); len(log.MiscAdditions) == n {
		return fmt.Errorf("misc %d: %w", miscIndex, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) CreateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (int64, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return 0, err
	}

	l.next++
	m.ID = l.next
	log.Measurements = append(log.Measurements, m)

	return m.ID, nil
}

func (l *logs) UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(log.Measurements, func(x batch.Measurement) bool { return x.ID == m.ID })
	if i < 0 {
		return fmt.Errorf("measurement %d: %w", m.ID, usecase.ErrNotFound)
	}

	log.Measurements[i] = m

	return nil
}

func (l *logs) DeleteMeasurement(ctx context.Context, batchID, id int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.Measurements)
	if log.Measurements = slices.DeleteFunc(log.Measurements, func(x batch.Measurement) bool { return x.ID == id }); len(log.Measurements) == n {
		return fmt.Errorf("measurement %d: %w", id, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) CreateEvent(ctx context.Context, batchID int64, e batch.Event) (int64, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return 0, err
	}

	l.next++
	e.ID = l.next
	log.Events = append(log.Events, e)

	return e.ID, nil
}

func (l *logs) UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(log.Events, func(x batch.Event) bool { return x.ID == e.ID })
	if i < 0 {
		return fmt.Errorf("event %d: %w", e.ID, usecase.ErrNotFound)
	}

	log.Events[i] = e

	return nil
}

func (l *logs) DeleteEvent(ctx context.Context, batchID, id int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.Events)
	if log.Events = slices.DeleteFunc(log.Events, func(x batch.Event) bool { return x.ID == id }); len(log.Events) == n {
		return fmt.Errorf("event %d: %w", id, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) CreateIncident(ctx context.Context, batchID int64, i batch.Incident) (int64, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return 0, err
	}

	l.next++
	i.ID, i.Photos = l.next, nil
	log.Incidents = append(log.Incidents, i)

	return i.ID, nil
}

func (l *logs) UpdateIncident(ctx context.Context, batchID int64, i batch.Incident) error {
	inc, err := l.incident(ctx, batchID, i.ID)
	if err != nil {
		return err
	}

	i.Photos = inc.Photos
	*inc = i

	return nil
}

func (l *logs) DeleteIncident(ctx context.Context, batchID, id int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.Incidents)
	if log.Incidents = slices.DeleteFunc(log.Incidents, func(x batch.Incident) bool { return x.ID == id }); len(log.Incidents) == n {
		return fmt.Errorf("incident %d: %w", id, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) CreatePhoto(ctx context.Context, batchID, incidentID int64, p batch.Photo) (int64, error) {
	inc, err := l.incident(ctx, batchID, incidentID)
	if err != nil {
		return 0, err
	}

	l.next++
	p.ID = l.next
	inc.Photos = append(inc.Photos, p)

	return p.ID, nil
}

func (l *logs) DeletePhoto(ctx context.Context, batchID, incidentID, id int64) error {
	inc, err := l.incident(ctx, batchID, incidentID)
	if err != nil {
		return err
	}

	n := len(inc.Photos)
	if inc.Photos = slices.DeleteFunc(inc.Photos, func(x batch.Photo) bool { return x.ID == id }); len(inc.Photos) == n {
		return fmt.Errorf("photo %d: %w", id, usecase.ErrNotFound)
	}

	return nil
}

func (l *logs) SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Carbonation = &c

	return nil
}

func (l *logs) DeleteCarbonation(ctx context.Context, batchID int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	if log.Carbonation == nil {
		return fmt.Errorf("carbonation of batch %d: %w", batchID, usecase.ErrNotFound)
	}

	log.Carbonation = nil

	return nil
}

func (l *logs) SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Packaging = &p

	return nil
}

func (l *logs) DeletePackaging(ctx context.Context, batchID int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	if log.Packaging == nil {
		return fmt.Errorf("packaging of batch %d: %w", batchID, usecase.ErrNotFound)
	}

	log.Packaging = nil

	return nil
}

func (l *logs) SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Conditioning = &c

	return nil
}

func (l *logs) DeleteConditioning(ctx context.Context, batchID int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	if log.Conditioning == nil {
		return fmt.Errorf("conditioning of batch %d: %w", batchID, usecase.ErrNotFound)
	}

	log.Conditioning = nil

	return nil
}

func (p *photos) PresignUpload(_ context.Context, key, contentType string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{
		Method: http.MethodPut,
		URL:    "memory://" + key,
		Header: http.Header{"Content-Type": {contentType}},
	}, nil
}

func (p *photos) PresignDownload(_ context.Context, key string) (usecase.PresignedRequest, error) {
	return usecase.PresignedRequest{Method: http.MethodGet, URL: "memory://" + key}, nil
}

func (p *photos) Stat(_ context.Context, key string) (string, error) {
	contentType, ok := p.objects[key]
	if !ok {
		return "", fmt.Errorf("object %s: %w", key, usecase.ErrNotFound)
	}

	return contentType, nil
}

func (p *photos) Delete(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(p.objects, k)
	}

	return nil
}

func (p *photos) DeletePrefix(_ context.Context, prefix string) error {
	for k := range p.objects {
		if strings.HasPrefix(k, prefix) {
			delete(p.objects, k)
		}
	}

	return nil
}

// incident returns the stored incident of the batch.
func (l *logs) incident(ctx context.Context, batchID, id int64) (*batch.Incident, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return nil, err
	}

	i := slices.IndexFunc(log.Incidents, func(x batch.Incident) bool { return x.ID == id })
	if i < 0 {
		return nil, fmt.Errorf("incident %d: %w", id, usecase.ErrNotFound)
	}

	return &log.Incidents[i], nil
}

// log returns the log of a stored batch, creating it on first use.
func (l *logs) log(ctx context.Context, batchID int64) (*batch.Log, error) {
	if _, err := l.batches.Get(ctx, batchID); err != nil {
		return nil, err
	}

	if l.items[batchID] == nil {
		l.items[batchID] = &batch.Log{}
	}

	return l.items[batchID], nil
}

// upload sends the file of the presigned upload, as the app does.
func (p *photos) upload(u usecase.PhotoUpload) {
	p.objects[strings.TrimPrefix(u.URL, "memory://")] = u.Header.Get("Content-Type")
}

func TestLogbook(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	start := brewDay(7, 40)
	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.MashStage, StartedAt: start}); err != nil {
		t.Fatalf("SaveStep() error = %v", err)
	}

	done := batch.StepLog{Stage: batch.MashStage, StartedAt: start, CompletedAt: start.Add(time.Hour)}
	if err := uc.SaveStep(ctx, b.ID, done); err != nil {
		t.Fatalf("SaveStep(completed) error = %v", err)
	}

	if err := uc.SaveStep(ctx, b.ID, batch.StepLog{Stage: batch.FermentationStage, StartedAt: start}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveStep(fermentation) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: 0, AddedAt: brewDay(10, 15)}); err != nil {
		t.Fatalf("SaveHopAddition() error = %v", err)
	}

	if err := uc.SaveHopAddition(ctx, b.ID, batch.HopAddition{Hop: 1, AddedAt: brewDay(10, 15)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveHopAddition(dry hop) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if m, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); err != nil || m.ID == 0 {
		t.Fatalf("AddMeasurement() = ID %d, %v; want an ID", m.ID, err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.Steps) != 1 || log.Steps[0].Status() != batch.DoneStep || len(log.HopAdditions) != 1 || len(log.Measurements) != 1 {
		t.Errorf("Get() = %+v, want one completed step, one addition and one measurement", log)
	}
}

func TestLogbook_MiscAddition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: 0, AddedAt: brewDay(11, 0)}); err != nil {
		t.Fatalf("SaveMiscAddition() error = %v", err)
	}

	if err := uc.SaveMiscAddition(ctx, b.ID, batch.MiscAddition{Misc: 1, AddedAt: brewDay(8, 0)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("SaveMiscAddition(mash misc) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if err := uc.SaveMiscAddition(ctx, -1, batch.MiscAddition{Misc: 0, AddedAt: brewDay(11, 0)}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("SaveMiscAddition(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.MiscAdditions) != 1 || log.MiscAdditions[0].Misc != 0 {
		t.Errorf("Get().MiscAdditions = %+v, want misc 0", log.MiscAdditions)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); err != nil {
		t.Errorf("DeleteMiscAddition() error = %v", err)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbook_Report(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	report, err := uc.Report(ctx, b.ID, brewDay(10, 0))
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}

	if report.Brew.PreBoilVolume.Actual == nil || report.Brew.Efficiency == nil {
		t.Errorf("Report().Brew = %+v, want the pre-boil volume and an efficiency", report.Brew)
	}

	if _, err := uc.Report(ctx, -1, brewDay(10, 0)); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("Report(-1) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbook_Measurement(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	preBoil, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement())
	if err != nil {
		t.Fatalf("AddMeasurement() error = %v", err)
	}

	if _, err := uc.AddMeasurement(ctx, b.ID, preBoilMeasurement()); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddMeasurement(pre-boil again) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	if _, err := uc.AddMeasurement(ctx, b.ID, batch.Measurement{Stage: batch.MashStage}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddMeasurement(invalid) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	preBoil.Volume = new(volume.NewInLiter(28))
	if err := uc.UpdateMeasurement(ctx, b.ID, preBoil); err != nil {
		t.Errorf("UpdateMeasurement(same point) error = %v", err)
	}

	if err := uc.UpdateMeasurement(ctx, b.ID, batch.Measurement{Stage: batch.MashStage, TakenAt: brewDay(8, 0), Description: "pH"}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateMeasurement(no ID) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.AddMeasurement(ctx, -1, preBoilMeasurement()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddMeasurement(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, preBoil.ID); err != nil {
		t.Errorf("DeleteMeasurement() error = %v", err)
	}

	if err := uc.DeleteMeasurement(ctx, b.ID, preBoil.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMeasurement(again) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteStep(ctx, b.ID, batch.BoilStage); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteStep(not started) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteHopAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteHopAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteMiscAddition(ctx, b.ID, 0); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteMiscAddition(not added) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

func TestLogbook_Event(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	pitch, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent, StartedAt: brewDay(13, 55), Hydrated: true})
	if err != nil {
		t.Fatalf("AddEvent(pitch) error = %v", err)
	}

	if _, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.PitchEvent}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddEvent(pitch again) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	dryHop, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.DryHopEvent, StartDay: 7, EndDay: 11, Hop: new(1)})
	if err != nil {
		t.Fatalf("AddEvent(dry hop) error = %v", err)
	}

	if _, err := uc.AddEvent(ctx, b.ID, batch.Event{Kind: batch.DryHopEvent, Hop: new(0)}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddEvent(boil hop) error = %v, want %v", err, batch.ErrInvalidLog)
	}

	dryHop.StartedAt = brewDay(9, 0).AddDate(0, 0, 7)
	if err := uc.UpdateEvent(ctx, b.ID, dryHop); err != nil {
		t.Errorf("UpdateEvent(same hop) error = %v", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(log.Events) != 2 || !log.Events[1].StartedAt.Equal(dryHop.StartedAt) {
		t.Errorf("Get().Events = %+v, want the pitch and the dry hop started", log.Events)
	}

	if err := uc.UpdateEvent(ctx, b.ID, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateEvent(no ID) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if _, err := uc.AddEvent(ctx, -1, batch.Event{Kind: batch.KrausenEvent}); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddEvent(unknown batch) error = %v, want %v", err, usecase.ErrNotFound)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); err != nil {
		t.Errorf("DeleteEvent() error = %v", err)
	}

	if err := uc.DeleteEvent(ctx, b.ID, pitch.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteEvent(again) error = %v, want %v", err, usecase.ErrNotFound)
	}
}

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

// logbook returns the use case and a stored batch of a recipe with a boil
// hop and a dry hop.
func logbook(t *testing.T) (*usecase.Logbook, batch.Batch, *photos) {
	t.Helper()

	ctx := t.Context()
	recipeRepository := newRecipes()
	batchRepository := &batches{memory: *newMemory(func(b batch.Batch) int64 { return b.ID })}

	rec := smash()
	rec.Hops = []recipe.Hop{
		{Name: "Magnum",
			Quantity: mass.NewInGram(20), AlphaAcids: 0.12, Form: hop.PelletHopForm,
			Application: hop.Application{Type: hop.BoilApplication, Duration: 60}},
		{Name: "Cascade",
			Quantity: mass.NewInGram(50), AlphaAcids: 0.06, Form: hop.PelletHopForm,
			Application: hop.Application{Type: hop.DryHoppingApplication, Duration: 4}},
	}
	rec.Misc = []recipe.Misc{
		{Name: "Whirlfloc", Type: recipe.FiningMisc, Use: recipe.BoilMisc, Amount: 1, Unit: recipe.ItemMisc, Time: 15},
		{Name: "Gypsum", Type: recipe.WaterAgentMisc, Use: recipe.MashMisc, Amount: 5, Unit: recipe.GramMisc, Time: 60},
	}

	stored, err := usecase.NewRecipe(recipeRepository).Create(ctx, rec)
	if err != nil {
		t.Fatalf("create recipe: %v", err)
	}

	ph := newPhotos()

	b, err := usecase.NewBatch(batchRepository, ph).Create(ctx, batch.Batch{RecipeID: stored.ID})
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}

	return usecase.NewLogbook(newLogs(batchRepository), batchRepository, recipeRepository, ph), b, ph
}

func preBoilMeasurement() batch.Measurement {
	return batch.Measurement{
		Stage:   batch.LauteringStage,
		TakenAt: brewDay(9, 50),
		Point:   batch.PreBoilPoint,
		Volume:  new(volume.NewInLiter(28.4)),
		Gravity: new(density.NewInSG(1.041)),
	}
}

func brewDay(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
