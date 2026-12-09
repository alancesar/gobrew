package usecase

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"gobrew/pkg/batch"
)

type (
	// IncidentLogRepository stores the incidents of a batch and their photo
	// metadata. Each method returns an error wrapping [ErrNotFound] when no
	// batch has the ID.
	IncidentLogRepository interface {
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
	}
)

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
