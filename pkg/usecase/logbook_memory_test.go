package usecase_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/recipe"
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
)

func newLogs(b *batches) *logs {
	return &logs{batches: b, items: map[int64]*batch.Log{}}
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

	var maturation *batch.Maturation
	if log.Maturation != nil {
		m := *log.Maturation
		maturation = &m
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

	var tasting *batch.Tasting
	if log.Tasting != nil {
		t := *log.Tasting
		tasting = &t
	}

	return batch.Log{
		Steps:               slices.Clone(log.Steps),
		HopAdditions:        slices.Clone(log.HopAdditions),
		MiscAdditions:       slices.Clone(log.MiscAdditions),
		Measurements:        slices.Clone(log.Measurements),
		Events:              slices.Clone(log.Events),
		Maturation:          maturation,
		MaturationAdditions: slices.Clone(log.MaturationAdditions),
		Incidents:           incidents,
		Carbonation:         carb,
		Packaging:           pkg,
		Conditioning:        cond,
		Tasting:             tasting,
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

func (l *logs) SaveMaturation(ctx context.Context, batchID int64, m batch.Maturation) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Maturation = &m

	return nil
}

func (l *logs) DeleteMaturation(ctx context.Context, batchID int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	if log.Maturation == nil {
		return fmt.Errorf("maturation of batch %d: %w", batchID, usecase.ErrNotFound)
	}

	log.Maturation = nil

	return nil
}

func (l *logs) CreateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) (int64, error) {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return 0, err
	}

	l.next++
	a.ID = l.next
	log.MaturationAdditions = append(log.MaturationAdditions, a)

	return a.ID, nil
}

func (l *logs) UpdateMaturationAddition(ctx context.Context, batchID int64, a batch.MaturationAddition) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(log.MaturationAdditions, func(x batch.MaturationAddition) bool { return x.ID == a.ID })
	if i < 0 {
		return fmt.Errorf("maturation addition %d: %w", a.ID, usecase.ErrNotFound)
	}

	log.MaturationAdditions[i] = a

	return nil
}

func (l *logs) DeleteMaturationAddition(ctx context.Context, batchID, id int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	n := len(log.MaturationAdditions)
	if log.MaturationAdditions = slices.DeleteFunc(log.MaturationAdditions, func(x batch.MaturationAddition) bool { return x.ID == id }); len(log.MaturationAdditions) == n {
		return fmt.Errorf("maturation addition %d: %w", id, usecase.ErrNotFound)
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

func (l *logs) SaveTasting(ctx context.Context, batchID int64, t batch.Tasting) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	log.Tasting = &t

	return nil
}

func (l *logs) DeleteTasting(ctx context.Context, batchID int64) error {
	log, err := l.log(ctx, batchID)
	if err != nil {
		return err
	}

	if log.Tasting == nil {
		return fmt.Errorf("tasting of batch %d: %w", batchID, usecase.ErrNotFound)
	}

	log.Tasting = nil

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
		{Name: "Baunilha", Type: recipe.FlavorMisc, Use: recipe.SecondaryMisc, Amount: 2, Unit: recipe.ItemMisc, Time: 14},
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

func brewDay(hour, minute int) time.Time {
	return time.Date(2026, time.November, 28, hour, minute, 0, 0, time.UTC)
}
