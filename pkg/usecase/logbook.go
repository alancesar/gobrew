package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/recipe"
)

type (
	// LogbookRepository stores what is recorded for a batch. Each method
	// returns an error wrapping [ErrNotFound] when no batch has the ID.
	LogbookRepository interface {
		// Get returns the log of the batch: the steps in brew-day order, the
		// hop additions by hop, the measurements by time, the events by
		// planned start day and the incidents by time, each with its photos
		// by upload. A batch with nothing recorded gives an empty log.
		Get(ctx context.Context, batchID int64) (batch.Log, error)
		// SaveStep stores the step, replacing the one of its stage.
		SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error
		// DeleteStep removes the step of the stage, or returns an error
		// wrapping [ErrNotFound].
		DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error
		// SaveHopAddition stores the addition, replacing the one of its hop.
		SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error
		// DeleteHopAddition removes the addition of the hop, or returns an
		// error wrapping [ErrNotFound].
		DeleteHopAddition(ctx context.Context, batchID int64, hop int) error
		// SaveMiscAddition stores the addition, replacing the one of its
		// misc.
		SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error
		// DeleteMiscAddition removes the addition of the misc, or returns an
		// error wrapping [ErrNotFound].
		DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error
		// CreateMeasurement stores the measurement, ignoring its ID, and
		// returns the new ID.
		CreateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (int64, error)
		// UpdateMeasurement replaces the measurement of the batch with the ID
		// of m, or returns an error wrapping [ErrNotFound].
		UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error
		// DeleteMeasurement removes the measurement of the batch with the ID,
		// or returns an error wrapping [ErrNotFound].
		DeleteMeasurement(ctx context.Context, batchID, id int64) error
		// CreateEvent stores the event, ignoring its ID, and returns the new
		// ID.
		CreateEvent(ctx context.Context, batchID int64, e batch.Event) (int64, error)
		// UpdateEvent replaces the event of the batch with the ID of e, or
		// returns an error wrapping [ErrNotFound].
		UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error
		// DeleteEvent removes the event of the batch with the ID, or returns
		// an error wrapping [ErrNotFound].
		DeleteEvent(ctx context.Context, batchID, id int64) error
		// CreateIncident stores the incident, ignoring its ID and photos,
		// and returns the new ID.
		CreateIncident(ctx context.Context, batchID int64, i batch.Incident) (int64, error)
		// UpdateIncident replaces the incident of the batch with the ID of i,
		// keeping its photos, or returns an error wrapping [ErrNotFound].
		UpdateIncident(ctx context.Context, batchID int64, i batch.Incident) error
		// DeleteIncident removes the incident of the batch with the ID, with
		// its photos, or returns an error wrapping [ErrNotFound].
		DeleteIncident(ctx context.Context, batchID, id int64) error
		// CreatePhoto stores the photo of the incident of the batch,
		// ignoring its ID, and returns the new ID, or an error wrapping
		// [ErrNotFound] when the batch has no incident with the ID.
		CreatePhoto(ctx context.Context, batchID, incidentID int64, p batch.Photo) (int64, error)
		// DeletePhoto removes the photo of the incident of the batch with the
		// ID, or returns an error wrapping [ErrNotFound].
		DeletePhoto(ctx context.Context, batchID, incidentID, id int64) error
		// SaveCarbonation stores the carbonation of the batch, replacing any
		// existing one.
		SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error
		// DeleteCarbonation removes the carbonation of the batch, or returns
		// an error wrapping [ErrNotFound].
		DeleteCarbonation(ctx context.Context, batchID int64) error
		// SavePackaging stores the packaging of the batch, replacing any
		// existing one.
		SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error
		// DeletePackaging removes the packaging of the batch, or returns an
		// error wrapping [ErrNotFound].
		DeletePackaging(ctx context.Context, batchID int64) error
		// SaveConditioning stores the conditioning of the batch, replacing any
		// existing one.
		SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error
		// DeleteConditioning removes the conditioning of the batch, or returns
		// an error wrapping [ErrNotFound].
		DeleteConditioning(ctx context.Context, batchID int64) error
	}

	// Logbook records what happens to a batch and compares it with its
	// recipe.
	Logbook struct {
		logs    LogbookRepository
		batches BatchRepository
		recipes RecipeRepository
		photos  PhotoStorage
	}
)

// NewLogbook returns the logbook use case on the repositories, keeping the
// photos of the incidents in the storage.
func NewLogbook(logs LogbookRepository, batches BatchRepository, recipes RecipeRepository, photos PhotoStorage) *Logbook {
	return &Logbook{logs: logs, batches: batches, recipes: recipes, photos: photos}
}

// Get returns the log of the batch, or an error wrapping [ErrNotFound].
func (u *Logbook) Get(ctx context.Context, batchID int64) (batch.Log, error) {
	log, err := u.logs.Get(ctx, batchID)
	if err != nil {
		return batch.Log{}, fmt.Errorf("get log of batch %d: %w", batchID, err)
	}

	return log, nil
}

// SaveStep validates the step and stores it, replacing the one of its
// stage. It returns the error of [batch.StepLog.Validate], or an error
// wrapping [ErrNotFound].
func (u *Logbook) SaveStep(ctx context.Context, batchID int64, s batch.StepLog) error {
	if err := s.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveStep(ctx, batchID, s); err != nil {
		return fmt.Errorf("save step %s of batch %d: %w", s.Stage, batchID, err)
	}

	return nil
}

// DeleteStep removes the step of the stage, or returns an error wrapping
// [ErrNotFound].
func (u *Logbook) DeleteStep(ctx context.Context, batchID int64, stage batch.Stage) error {
	if err := u.logs.DeleteStep(ctx, batchID, stage); err != nil {
		return fmt.Errorf("delete step %s of batch %d: %w", stage, batchID, err)
	}

	return nil
}

// SaveHopAddition validates the addition against the recipe the batch brews
// and stores it, replacing the one of its hop. It returns the error of
// [batch.HopAddition.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) SaveHopAddition(ctx context.Context, batchID int64, a batch.HopAddition) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := a.Validate(rec); err != nil {
		return err
	}

	if err := u.logs.SaveHopAddition(ctx, batchID, a); err != nil {
		return fmt.Errorf("save hop addition %d of batch %d: %w", a.Hop, batchID, err)
	}

	return nil
}

// DeleteHopAddition removes the addition of the hop, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteHopAddition(ctx context.Context, batchID int64, hop int) error {
	if err := u.logs.DeleteHopAddition(ctx, batchID, hop); err != nil {
		return fmt.Errorf("delete hop addition %d of batch %d: %w", hop, batchID, err)
	}

	return nil
}

// SaveMiscAddition validates the addition against the recipe the batch brews
// and stores it, replacing the one of its misc. It returns the error of
// [batch.MiscAddition.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) SaveMiscAddition(ctx context.Context, batchID int64, a batch.MiscAddition) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := a.Validate(rec); err != nil {
		return err
	}

	if err := u.logs.SaveMiscAddition(ctx, batchID, a); err != nil {
		return fmt.Errorf("save misc addition %d of batch %d: %w", a.Misc, batchID, err)
	}

	return nil
}

// DeleteMiscAddition removes the addition of the misc, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteMiscAddition(ctx context.Context, batchID int64, misc int) error {
	if err := u.logs.DeleteMiscAddition(ctx, batchID, misc); err != nil {
		return fmt.Errorf("delete misc addition %d of batch %d: %w", misc, batchID, err)
	}

	return nil
}

// AddMeasurement validates the measurement and stores it. It returns the
// measurement with its new ID, the error of [batch.Measurement.Validate] or
// [batch.Log.ValidatePoint], or an error wrapping [ErrNotFound].
func (u *Logbook) AddMeasurement(ctx context.Context, batchID int64, m batch.Measurement) (batch.Measurement, error) {
	if err := u.validateMeasurement(ctx, batchID, m); err != nil {
		return batch.Measurement{}, err
	}

	id, err := u.logs.CreateMeasurement(ctx, batchID, m)
	if err != nil {
		return batch.Measurement{}, fmt.Errorf("create measurement of batch %d: %w", batchID, err)
	}

	m.ID = id

	return m, nil
}

// UpdateMeasurement validates the measurement and replaces the stored one
// with its ID. It returns the error of [batch.Measurement.Validate] or
// [batch.Log.ValidatePoint], or an error wrapping [ErrNotFound] when the
// batch has no measurement with the ID (or the ID is zero).
func (u *Logbook) UpdateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	if m.ID == 0 {
		return fmt.Errorf("update measurement of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := u.validateMeasurement(ctx, batchID, m); err != nil {
		return err
	}

	if err := u.logs.UpdateMeasurement(ctx, batchID, m); err != nil {
		return fmt.Errorf("update measurement %d of batch %d: %w", m.ID, batchID, err)
	}

	return nil
}

// DeleteMeasurement removes the measurement of the batch with the ID, or
// returns an error wrapping [ErrNotFound].
func (u *Logbook) DeleteMeasurement(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteMeasurement(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete measurement %d of batch %d: %w", id, batchID, err)
	}

	return nil
}

// AddEvent validates the event against the recipe the batch brews and
// stores it. It returns the event with its new ID, the error of
// [batch.Event.Validate] or [batch.Log.ValidateEvent], or an error wrapping
// [ErrNotFound].
func (u *Logbook) AddEvent(ctx context.Context, batchID int64, e batch.Event) (batch.Event, error) {
	if err := u.validateEvent(ctx, batchID, e); err != nil {
		return batch.Event{}, err
	}

	id, err := u.logs.CreateEvent(ctx, batchID, e)
	if err != nil {
		return batch.Event{}, fmt.Errorf("create event of batch %d: %w", batchID, err)
	}

	e.ID = id

	return e, nil
}

// UpdateEvent validates the event and replaces the stored one with its ID.
// It returns the error of [batch.Event.Validate] or
// [batch.Log.ValidateEvent], or an error wrapping [ErrNotFound] when the
// batch has no event with the ID (or the ID is zero).
func (u *Logbook) UpdateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	if e.ID == 0 {
		return fmt.Errorf("update event of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := u.validateEvent(ctx, batchID, e); err != nil {
		return err
	}

	if err := u.logs.UpdateEvent(ctx, batchID, e); err != nil {
		return fmt.Errorf("update event %d of batch %d: %w", e.ID, batchID, err)
	}

	return nil
}

// DeleteEvent removes the event of the batch with the ID, or returns an
// error wrapping [ErrNotFound].
func (u *Logbook) DeleteEvent(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteEvent(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete event %d of batch %d: %w", id, batchID, err)
	}

	return nil
}

// AddIncident validates the incident and stores it, without photos. It
// returns the incident with its new ID, the error of
// [batch.Incident.Validate], or an error wrapping [ErrNotFound].
func (u *Logbook) AddIncident(ctx context.Context, batchID int64, i batch.Incident) (batch.Incident, error) {
	if err := i.Validate(); err != nil {
		return batch.Incident{}, err
	}

	id, err := u.logs.CreateIncident(ctx, batchID, i)
	if err != nil {
		return batch.Incident{}, fmt.Errorf("create incident of batch %d: %w", batchID, err)
	}

	i.ID, i.Photos = id, nil

	return i, nil
}

// UpdateIncident validates the incident and replaces the stored one with its
// ID, keeping the stored photos. It returns the error of
// [batch.Incident.Validate], or an error wrapping [ErrNotFound] when the
// batch has no incident with the ID (or the ID is zero).
func (u *Logbook) UpdateIncident(ctx context.Context, batchID int64, i batch.Incident) error {
	if i.ID == 0 {
		return fmt.Errorf("update incident of batch %d: no ID: %w", batchID, ErrNotFound)
	}

	if err := i.Validate(); err != nil {
		return err
	}

	if err := u.logs.UpdateIncident(ctx, batchID, i); err != nil {
		return fmt.Errorf("update incident %d of batch %d: %w", i.ID, batchID, err)
	}

	return nil
}

// DeleteIncident removes the incident of the batch with the ID, then its
// photos from the storage. It returns an error wrapping [ErrNotFound], or the
// error of the storage, the incident already removed.
func (u *Logbook) DeleteIncident(ctx context.Context, batchID, id int64) error {
	if err := u.logs.DeleteIncident(ctx, batchID, id); err != nil {
		return fmt.Errorf("delete incident %d of batch %d: %w", id, batchID, err)
	}

	if err := u.photos.DeletePrefix(ctx, incidentPhotoPrefix(batchID, id)); err != nil {
		return fmt.Errorf("delete photos of incident %d of batch %d: %w", id, batchID, err)
	}

	return nil
}

// RequestPhotoUpload returns a new key for a photo of the incident and the
// request that uploads it. The content type must be one of
// [batch.PhotoTypes]. It returns an error wrapping [batch.ErrInvalidLog] for
// another type, or [ErrNotFound] when the batch has no incident with the ID.
func (u *Logbook) RequestPhotoUpload(
	ctx context.Context, batchID, incidentID int64, contentType string,
) (PhotoUpload, error) {
	ext, ok := batch.PhotoTypes[contentType]
	if !ok {
		return PhotoUpload{}, fmt.Errorf("%w: photo type %q is not accepted", batch.ErrInvalidLog, contentType)
	}

	if _, err := u.incident(ctx, batchID, incidentID); err != nil {
		return PhotoUpload{}, err
	}

	key := newPhotoKey(batchID, incidentID, ext)

	req, err := u.photos.PresignUpload(ctx, key, contentType)
	if err != nil {
		return PhotoUpload{}, fmt.Errorf("presign upload of %s: %w", key, err)
	}

	return PhotoUpload{Key: key, PresignedRequest: req}, nil
}

// AddPhoto stores the photo uploaded at the key, given by
// [Logbook.RequestPhotoUpload] for the incident, and returns it with its new
// ID. It returns an error wrapping [batch.ErrInvalidLog] for a key of another
// incident or an object of a type not accepted, or [ErrNotFound] when the
// batch has no incident with the ID or nothing was uploaded at the key.
func (u *Logbook) AddPhoto(ctx context.Context, batchID, incidentID int64, key string) (batch.Photo, error) {
	if !strings.HasPrefix(key, incidentPhotoPrefix(batchID, incidentID)) {
		return batch.Photo{}, fmt.Errorf("%w: key %q is not of incident %d of batch %d",
			batch.ErrInvalidLog, key, incidentID, batchID)
	}

	contentType, err := u.photos.Stat(ctx, key)
	if err != nil {
		return batch.Photo{}, fmt.Errorf("stat photo %s: %w", key, err)
	}

	if _, ok := batch.PhotoTypes[contentType]; !ok {
		return batch.Photo{}, fmt.Errorf("%w: photo %s has type %q, not accepted",
			batch.ErrInvalidLog, key, contentType)
	}

	p := batch.Photo{Key: key, ContentType: contentType, UploadedAt: time.Now().UTC()}

	id, err := u.logs.CreatePhoto(ctx, batchID, incidentID, p)
	if err != nil {
		return batch.Photo{}, fmt.Errorf("create photo of incident %d of batch %d: %w", incidentID, batchID, err)
	}

	p.ID = id

	return p, nil
}

// DeletePhoto removes the photo of the incident with the ID, then its
// object. It returns an error wrapping [ErrNotFound], or the error of the
// storage, the photo already removed.
func (u *Logbook) DeletePhoto(ctx context.Context, batchID, incidentID, id int64) error {
	inc, err := u.incident(ctx, batchID, incidentID)
	if err != nil {
		return err
	}

	i := slices.IndexFunc(inc.Photos, func(p batch.Photo) bool { return p.ID == id })
	if i < 0 {
		return fmt.Errorf("photo %d of incident %d of batch %d: %w", id, incidentID, batchID, ErrNotFound)
	}

	if err := u.logs.DeletePhoto(ctx, batchID, incidentID, id); err != nil {
		return fmt.Errorf("delete photo %d of incident %d of batch %d: %w", id, incidentID, batchID, err)
	}

	if err := u.photos.Delete(ctx, inc.Photos[i].Key); err != nil {
		return fmt.Errorf("delete photo %s: %w", inc.Photos[i].Key, err)
	}

	return nil
}

// PhotoURLs returns the request that reads each photo of the incidents of
// the batch, by photo ID, or an error wrapping [ErrNotFound].
func (u *Logbook) PhotoURLs(ctx context.Context, batchID int64) (map[int64]PresignedRequest, error) {
	log, err := u.Get(ctx, batchID)
	if err != nil {
		return nil, err
	}

	urls := map[int64]PresignedRequest{}

	for _, inc := range log.Incidents {
		for _, p := range inc.Photos {
			req, err := u.photos.PresignDownload(ctx, p.Key)
			if err != nil {
				return nil, fmt.Errorf("presign download of %s: %w", p.Key, err)
			}

			urls[p.ID] = req
		}
	}

	return urls, nil
}

// SaveCarbonation validates the carbonation and stores it, replacing any
// existing one. It returns the error of [batch.Carbonation.Validate], or an
// error wrapping [ErrNotFound].
func (u *Logbook) SaveCarbonation(ctx context.Context, batchID int64, c batch.Carbonation) error {
	if err := c.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveCarbonation(ctx, batchID, c); err != nil {
		return fmt.Errorf("save carbonation of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteCarbonation removes the carbonation of the batch, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeleteCarbonation(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteCarbonation(ctx, batchID); err != nil {
		return fmt.Errorf("delete carbonation of batch %d: %w", batchID, err)
	}

	return nil
}

// SavePackaging validates the packaging and stores it, replacing any existing
// one. It returns the error of [batch.Packaging.Validate], or an error
// wrapping [ErrNotFound].
func (u *Logbook) SavePackaging(ctx context.Context, batchID int64, p batch.Packaging) error {
	if err := p.Validate(); err != nil {
		return err
	}

	if err := u.logs.SavePackaging(ctx, batchID, p); err != nil {
		return fmt.Errorf("save packaging of batch %d: %w", batchID, err)
	}

	return nil
}

// DeletePackaging removes the packaging of the batch, or returns an error
// wrapping [ErrNotFound].
func (u *Logbook) DeletePackaging(ctx context.Context, batchID int64) error {
	if err := u.logs.DeletePackaging(ctx, batchID); err != nil {
		return fmt.Errorf("delete packaging of batch %d: %w", batchID, err)
	}

	return nil
}

// SaveConditioning validates the conditioning and stores it, replacing any
// existing one. It returns the error of [batch.Conditioning.Validate], or an
// error wrapping [ErrNotFound].
func (u *Logbook) SaveConditioning(ctx context.Context, batchID int64, c batch.Conditioning) error {
	if err := c.Validate(); err != nil {
		return err
	}

	if err := u.logs.SaveConditioning(ctx, batchID, c); err != nil {
		return fmt.Errorf("save conditioning of batch %d: %w", batchID, err)
	}

	return nil
}

// DeleteConditioning removes the conditioning of the batch, or returns an
// error wrapping [ErrNotFound].
func (u *Logbook) DeleteConditioning(ctx context.Context, batchID int64) error {
	if err := u.logs.DeleteConditioning(ctx, batchID); err != nil {
		return fmt.Errorf("delete conditioning of batch %d: %w", batchID, err)
	}

	return nil
}

// Report compares the log of the batch with the recipe version it brews, on
// the day now (see [batch.NewReport]). It returns an error wrapping
// [ErrNotFound] when no batch has the ID.
func (u *Logbook) Report(ctx context.Context, batchID int64, now time.Time) (batch.Report, error) {
	b, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return batch.Report{}, err
	}

	report, err := batch.NewReport(b, rec, log, now)
	if err != nil {
		return batch.Report{}, fmt.Errorf("report of batch %d: %w", batchID, err)
	}

	return report, nil
}

// batchRecipe returns the batch and the recipe version it brews.
func (u *Logbook) batchRecipe(ctx context.Context, batchID int64) (batch.Batch, recipe.Recipe, error) {
	b, err := u.batches.Get(ctx, batchID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get batch %d: %w", batchID, err)
	}

	rec, err := u.recipes.Get(ctx, b.RecipeID)
	if err != nil {
		return batch.Batch{}, recipe.Recipe{}, fmt.Errorf("get recipe %d of batch %d: %w", b.RecipeID, batchID, err)
	}

	return b, rec, nil
}

// incident returns the incident of the batch with the ID, or an error
// wrapping [ErrNotFound].
func (u *Logbook) incident(ctx context.Context, batchID, id int64) (batch.Incident, error) {
	log, err := u.Get(ctx, batchID)
	if err != nil {
		return batch.Incident{}, err
	}

	inc, ok := log.Incident(id)
	if !ok {
		return batch.Incident{}, fmt.Errorf("incident %d of batch %d: %w", id, batchID, ErrNotFound)
	}

	return inc, nil
}

// validateMeasurement validates m and checks that no other measurement of
// the batch has its point.
func (u *Logbook) validateMeasurement(ctx context.Context, batchID int64, m batch.Measurement) error {
	if err := m.Validate(); err != nil {
		return err
	}

	if m.Point == "" {
		return nil
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return err
	}

	return log.ValidatePoint(m)
}

// validateEvent validates e against the recipe the batch brews and checks
// that it repeats no pitch or dry hop of the batch.
func (u *Logbook) validateEvent(ctx context.Context, batchID int64, e batch.Event) error {
	_, rec, err := u.batchRecipe(ctx, batchID)
	if err != nil {
		return err
	}

	if err := e.Validate(rec); err != nil {
		return err
	}

	log, err := u.Get(ctx, batchID)
	if err != nil {
		return err
	}

	return log.ValidateEvent(e)
}
