package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

const (
	// photoNameBytes is the length of the random part of a photo key.
	photoNameBytes = 16
)

type (
	// PhotoStorage keeps the photos of the incidents in an object storage.
	// The app sends and reads the files itself, with presigned requests; the
	// backend only signs them, checks an upload and deletes.
	PhotoStorage interface {
		// PresignUpload returns a PUT request that stores an object of the
		// content type at the key.
		PresignUpload(ctx context.Context, key, contentType string) (PresignedRequest, error)
		// PresignDownload returns a GET request that reads the object at the
		// key.
		PresignDownload(ctx context.Context, key string) (PresignedRequest, error)
		// Stat returns the content type of the object at the key, or an error
		// wrapping [ErrNotFound] when there is none.
		Stat(ctx context.Context, key string) (contentType string, err error)
		// Delete removes the objects at the keys; a missing one is not an
		// error.
		Delete(ctx context.Context, keys ...string) error
		// DeletePrefix removes every object whose key starts with the prefix.
		DeletePrefix(ctx context.Context, prefix string) error
	}

	// PresignedRequest is a request to the object storage signed for a
	// while: the app sends it as is, with every header given.
	PresignedRequest struct {
		Method    string
		URL       string
		Header    http.Header
		ExpiresAt time.Time
	}

	// PhotoUpload is where the app sends a new photo of an incident: the
	// request to send it, and the key to give [Logbook.AddPhoto] afterwards.
	PhotoUpload struct {
		Key string
		PresignedRequest
	}
)

// batchPhotoPrefix returns the start of the keys of every photo of the
// batch.
func batchPhotoPrefix(batchID int64) string {
	return fmt.Sprintf("batches/%d/", batchID)
}

// incidentPhotoPrefix returns the start of the keys of the photos of the
// incident.
func incidentPhotoPrefix(batchID, incidentID int64) string {
	return fmt.Sprintf("%sincidents/%d/", batchPhotoPrefix(batchID), incidentID)
}

// newPhotoKey returns a new key for a photo of the incident, with the
// extension ext.
func newPhotoKey(batchID, incidentID int64, ext string) string {
	name := make([]byte, photoNameBytes)
	_, _ = rand.Read(name) // never returns an error

	return incidentPhotoPrefix(batchID, incidentID) + hex.EncodeToString(name) + ext
}
