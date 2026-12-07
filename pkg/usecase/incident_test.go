package usecase_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

func TestLogbook_Incidents(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, _ := logbook(t)

	inc, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil || inc.ID == 0 {
		t.Fatalf("AddIncident() = %d, %v; want an ID", inc.ID, err)
	}

	if _, err := uc.AddIncident(ctx, b.ID, batch.Incident{Stage: batch.FermentationStage}); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddIncident(invalid) error = %v, want ErrInvalidLog", err)
	}

	if _, err := uc.AddIncident(ctx, b.ID+100, blowOff()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddIncident(unknown batch) error = %v, want ErrNotFound", err)
	}

	inc.Severity = batch.HighSeverity
	if err := uc.UpdateIncident(ctx, b.ID, inc); err != nil {
		t.Fatalf("UpdateIncident() error = %v", err)
	}

	if err := uc.UpdateIncident(ctx, b.ID, blowOff()); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("UpdateIncident(no ID) error = %v, want ErrNotFound", err)
	}

	log, err := uc.Get(ctx, b.ID)
	if err != nil || len(log.Incidents) != 1 || log.Incidents[0].Severity != batch.HighSeverity {
		t.Fatalf("Get() incidents = %v, %v; want the updated one", log.Incidents, err)
	}

	if err := uc.DeleteIncident(ctx, b.ID, inc.ID); err != nil {
		t.Fatalf("DeleteIncident() error = %v", err)
	}

	if err := uc.DeleteIncident(ctx, b.ID, inc.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeleteIncident(again) error = %v, want ErrNotFound", err)
	}
}

func TestLogbook_AddPhoto(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, ph := logbook(t)

	inc, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil {
		t.Fatalf("AddIncident() error = %v", err)
	}

	upload, err := uc.RequestPhotoUpload(ctx, b.ID, inc.ID, "image/jpeg")
	if err != nil {
		t.Fatalf("RequestPhotoUpload() error = %v", err)
	}

	prefix := fmt.Sprintf("batches/%d/incidents/%d/", b.ID, inc.ID)
	if !strings.HasPrefix(upload.Key, prefix) || !strings.HasSuffix(upload.Key, ".jpg") {
		t.Errorf("RequestPhotoUpload() key = %q, want %s….jpg", upload.Key, prefix)
	}

	if upload.Header.Get("Content-Type") != "image/jpeg" {
		t.Errorf("RequestPhotoUpload() header = %v, want Content-Type image/jpeg", upload.Header)
	}

	if _, err := uc.AddPhoto(ctx, b.ID, inc.ID, upload.Key); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("AddPhoto(not uploaded) error = %v, want ErrNotFound", err)
	}

	ph.upload(upload)

	photo, err := uc.AddPhoto(ctx, b.ID, inc.ID, upload.Key)
	if err != nil || photo.ID == 0 || photo.ContentType != "image/jpeg" || photo.UploadedAt.IsZero() {
		t.Fatalf("AddPhoto() = %+v, %v; want a stored JPEG", photo, err)
	}

	urls, err := uc.PhotoURLs(ctx, b.ID)
	if err != nil || urls[photo.ID].URL != "memory://"+upload.Key {
		t.Errorf("PhotoURLs() = %v, %v; want the URL of photo %d", urls, err, photo.ID)
	}
}

func TestLogbook_DeletePhoto(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, ph := logbook(t)

	inc, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil {
		t.Fatalf("AddIncident() error = %v", err)
	}

	photo := uploadPhoto(t, uc, ph, b.ID, inc.ID, "image/jpeg")
	uploadPhoto(t, uc, ph, b.ID, inc.ID, "image/png")

	if err := uc.DeletePhoto(ctx, b.ID, inc.ID, photo.ID); err != nil {
		t.Fatalf("DeletePhoto() error = %v", err)
	}

	if _, ok := ph.objects[photo.Key]; ok {
		t.Error("DeletePhoto() kept the object")
	}

	if err := uc.DeletePhoto(ctx, b.ID, inc.ID, photo.ID); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("DeletePhoto(again) error = %v, want ErrNotFound", err)
	}

	if err := uc.DeleteIncident(ctx, b.ID, inc.ID); err != nil {
		t.Fatalf("DeleteIncident() error = %v", err)
	}

	if len(ph.objects) != 0 {
		t.Errorf("DeleteIncident() kept the objects %v", ph.objects)
	}
}

func TestLogbook_PhotoErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, ph := logbook(t)

	inc, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil {
		t.Fatalf("AddIncident() error = %v", err)
	}

	other, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil {
		t.Fatalf("AddIncident() error = %v", err)
	}

	if _, err := uc.RequestPhotoUpload(ctx, b.ID, inc.ID, "image/gif"); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("RequestPhotoUpload(gif) error = %v, want ErrInvalidLog", err)
	}

	if _, err := uc.RequestPhotoUpload(ctx, b.ID, inc.ID+100, "image/jpeg"); !errors.Is(err, usecase.ErrNotFound) {
		t.Errorf("RequestPhotoUpload(unknown incident) error = %v, want ErrNotFound", err)
	}

	upload, err := uc.RequestPhotoUpload(ctx, b.ID, inc.ID, "image/jpeg")
	if err != nil {
		t.Fatalf("RequestPhotoUpload() error = %v", err)
	}

	ph.upload(upload)

	if _, err := uc.AddPhoto(ctx, b.ID, other.ID, upload.Key); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddPhoto(key of another incident) error = %v, want ErrInvalidLog", err)
	}

	ph.objects[upload.Key] = "text/html"

	if _, err := uc.AddPhoto(ctx, b.ID, inc.ID, upload.Key); !errors.Is(err, batch.ErrInvalidLog) {
		t.Errorf("AddPhoto(text/html) error = %v, want ErrInvalidLog", err)
	}
}

func TestBatch_DeletePhotos(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	uc, b, ph := logbook(t)

	inc, err := uc.AddIncident(ctx, b.ID, blowOff())
	if err != nil {
		t.Fatalf("AddIncident() error = %v", err)
	}

	photo := uploadPhoto(t, uc, ph, b.ID, inc.ID, "image/jpeg")

	kept := fmt.Sprintf("batches/%d0/incidents/1/photo.jpg", b.ID)
	ph.objects[kept] = "image/jpeg"

	batches := &batches{memory: *newMemory(func(b batch.Batch) int64 { return b.ID })}
	batches.items[b.ID] = b

	if err := usecase.NewBatch(batches, ph).Delete(ctx, b.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, ok := ph.objects[photo.Key]; ok {
		t.Error("Delete() kept the photo of the batch")
	}

	if _, ok := ph.objects[kept]; !ok {
		t.Errorf("Delete() removed %s, of another batch", kept)
	}
}

// uploadPhoto requests an upload for the incident, uploads and adds the
// photo.
func uploadPhoto(t *testing.T, uc *usecase.Logbook, ph *photos, batchID, incidentID int64, contentType string) batch.Photo {
	t.Helper()

	upload, err := uc.RequestPhotoUpload(t.Context(), batchID, incidentID, contentType)
	if err != nil {
		t.Fatalf("RequestPhotoUpload(%s) error = %v", contentType, err)
	}

	ph.upload(upload)

	photo, err := uc.AddPhoto(t.Context(), batchID, incidentID, upload.Key)
	if err != nil {
		t.Fatalf("AddPhoto(%s) error = %v", contentType, err)
	}

	return photo
}

// blowOff is the incident of screen 04.
func blowOff() batch.Incident {
	return batch.Incident{
		Stage:       batch.FermentationStage,
		OccurredAt:  brewDay(7, 30).AddDate(0, 0, 2),
		Title:       "Blow-off transbordou",
		Description: "Mangueira trocada, sem contaminação aparente",
		Severity:    batch.MediumSeverity,
	}
}
