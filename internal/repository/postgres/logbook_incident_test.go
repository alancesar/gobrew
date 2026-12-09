package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	"gobrew/internal/repository/postgres"
	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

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
