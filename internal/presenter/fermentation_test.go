package presenter_test

import (
	"net/http"
	"testing"
	"time"

	"gobrew/internal/presenter"
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/fermentation"
	"gobrew/pkg/usecase"
)

func TestNewReport_EmptySections(t *testing.T) {
	t.Parallel()

	got := presenter.NewReport(batch.Report{})

	if got.Fermentation.Readings == nil || got.Fermentation.Events == nil ||
		got.Maturation.Additions == nil || got.Maturation.Readings == nil || got.Maturation.PHReadings == nil ||
		got.Incidents == nil {
		t.Errorf("lists must render as [], got %+v", got)
	}

	if got.Brew.Pitch != nil || got.Fermentation.Projection != nil || got.Maturation.Maturation != nil {
		t.Errorf("pitch, projection and maturation must be null, got %+v", got)
	}
}

func TestNewLog_Empty(t *testing.T) {
	t.Parallel()

	got := presenter.NewLog(batch.Log{})

	if got.Events == nil || got.MaturationAdditions == nil || got.Incidents == nil || got.Maturation != nil {
		t.Errorf("log = %+v", got)
	}
}

func TestNewEvent(t *testing.T) {
	t.Parallel()

	temp := temperature.NewInCelsius(0)

	got := presenter.NewEvent(batch.Event{
		ID: 3, Kind: batch.PitchEvent, Temperature: &temp, Quantity: mass.NewInGram(23), Generation: 1,
	})

	if got.TemperatureC == nil || *got.TemperatureC != 0 || got.QuantityG == nil || *got.QuantityG != 23 {
		t.Errorf("event = %+v", got)
	}

	if bare := presenter.NewEvent(batch.Event{Kind: batch.KrausenEvent}); bare.TemperatureC != nil || bare.QuantityG != nil {
		t.Errorf("event without values = %+v, want them omitted", bare)
	}
}

func TestNewReport_Projection(t *testing.T) {
	t.Parallel()

	fg := density.NewInSG(1.010)

	curve, err := fermentation.Fit([]fermentation.Reading{
		{Elapsed: 0, Gravity: density.NewInSG(1.050)},
		{Elapsed: 24 * time.Hour, Gravity: density.NewInSG(1.030)},
		{Elapsed: 48 * time.Hour, Gravity: density.NewInSG(1.020)},
	}, fg)
	if err != nil {
		t.Fatal(err)
	}

	pitched := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	got := presenter.NewReport(batch.Report{Fermentation: batch.FermentationReport{
		PitchedAt:  pitched,
		Projection: &curve,
		DoneBy:     pitched.Add(5*24*time.Hour + time.Hour),
	}}).Fermentation

	if got.Projection == nil || len(got.Projection.Points) != 7 {
		t.Fatalf("projection = %+v, want a point a day from D0 to D6", got.Projection)
	}

	first, last := got.Projection.Points[0], got.Projection.Points[6]
	if first.Day != 0 || first.Gravity <= last.Gravity || last.Gravity < got.Projection.FinalGravity {
		t.Errorf("points = %+v", got.Projection.Points)
	}
}

func TestNewPhotoURLs(t *testing.T) {
	t.Parallel()

	got := presenter.NewPhotoURLs(map[int64]usecase.PresignedRequest{
		9: {Method: http.MethodGet, URL: "u9", Header: http.Header{"X-A": {"1"}, "Host": {"h"}}},
		2: {Method: http.MethodGet, URL: "u2"},
	})

	if len(got) != 2 || got[0].PhotoID != 2 || got[1].PhotoID != 9 || got[1].Headers["X-A"] != "1" || len(got[1].Headers) != 1 || got[0].Headers == nil {
		t.Errorf("urls = %+v", got)
	}

	if presenter.NewPhotoURLs(nil) == nil {
		t.Error("no photos must render as []")
	}
}
