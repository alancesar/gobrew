package logbook_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/usecase"
)

func (f *fakeService) SaveCarbonation(_ context.Context, id int64, v batch.Carbonation) error {
	f.batchID, f.carbonation = id, v

	return f.err
}

func (f *fakeService) DeleteCarbonation(_ context.Context, id int64) error {
	f.batchID, f.deletedStage = id, "carbonation"

	return f.err
}

func (f *fakeService) SavePackaging(_ context.Context, id int64, v batch.Packaging) error {
	f.batchID, f.packaging = id, v

	return f.err
}

func (f *fakeService) DeletePackaging(_ context.Context, id int64) error {
	f.batchID, f.deletedStage = id, "packaging"

	return f.err
}

func (f *fakeService) SaveConditioning(_ context.Context, id int64, v batch.Conditioning) error {
	f.batchID, f.conditioning = id, v

	return f.err
}

func (f *fakeService) DeleteConditioning(_ context.Context, id int64) error {
	f.batchID, f.deletedStage = id, "conditioning"

	return f.err
}

func (f *fakeService) SaveTasting(_ context.Context, id int64, v batch.Tasting) error {
	f.batchID, f.tasting = id, v

	return f.err
}

func (f *fakeService) DeleteTasting(_ context.Context, id int64) error {
	f.batchID, f.deletedStage = id, "tasting"

	return f.err
}

func TestHandler_SaveCarbonation(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/carbonation",
		`{"method": "forced", "pressure_bar": 1.2, "temperature_c": 4, "elevation_m": 760, "days": 5}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	c := svc.carbonation
	if svc.batchID != 4 || c.Method != batch.ForcedCarbonation || c.Pressure == nil || c.Pressure.InBar() != 1.2 ||
		c.Temperature == nil || c.Temperature.InCelsius() != 4 || c.Elevation == nil || *c.Elevation != 760 || c.Days != 5 {
		t.Errorf("batch %d carbonation %+v", svc.batchID, c)
	}
}

func TestHandler_SaveCarbonation_priming(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/carbonation",
		`{"method": "priming", "target_volumes": 2.4, "sugar": "dextrose", "volume_l": 20}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	c := svc.carbonation
	if c.Sugar.String() != "dextrose" || c.TargetVolumes == nil || *c.TargetVolumes != 2.4 || c.Volume == nil || c.Volume.InLiters() != 20 {
		t.Errorf("carbonation = %+v", c)
	}
}

func TestHandler_SavePackaging(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/packaging",
		`{"keg_volume_l": 10, "bottle_count": 20, "bottle_size_l": 0.5, "losses_l": 0, "label": "PQ-07"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	p := svc.packaging
	if p.KegVolume == nil || p.KegVolume.InLiters() != 10 || p.BottleCount != 20 || p.BottleSize == nil ||
		p.BottleSize.InLiters() != 0.5 || p.Label != "PQ-07" {
		t.Errorf("packaging = %+v", p)
	}

	if p.Losses == nil || p.Losses.InLiters() != 0 {
		t.Errorf("losses = %v, want 0 kept as a value", p.Losses)
	}
}

func TestHandler_SaveConditioning(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/conditioning",
		`{"days": 14, "temperature_c": 20, "ended_on": "2027-01-20", "notes": "ok"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	c := svc.conditioning
	if c.Days != 14 || c.Temperature == nil || c.Temperature.InCelsius() != 20 || c.Notes != "ok" ||
		!c.EndedOn.Equal(time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("conditioning = %+v", c)
	}
}

func TestHandler_SaveTasting(t *testing.T) {
	t.Parallel()

	svc := &fakeService{}

	rec := serve(t, svc, http.MethodPut, "/batches/4/tasting",
		`{"tasted_on": "2027-01-25", "appearance": 4, "aroma": 0, "overall": 4.5, "next_time": "less hops"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
	}

	v := svc.tasting
	if v.Appearance == nil || *v.Appearance != 4 || v.Aroma == nil || *v.Aroma != 0 || v.Flavor != nil ||
		v.Overall == nil || *v.Overall != 4.5 || v.NextTime != "less hops" ||
		!v.TastedOn.Equal(time.Date(2027, 1, 25, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("tasting = %+v", v)
	}
}

func TestHandler_PackagingSteps_invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, target, body string
	}{
		{"unknown sugar", "carbonation", `{"method": "priming", "sugar": "honey"}`},
		{"carbonation body", "carbonation", `{"days": "x"}`},
		{"packaging body", "packaging", `[`},
		{"conditioning date", "conditioning", `{"ended_on": "20/01/2027"}`},
		{"tasting date", "tasting", `{"tasted_on": "yesterday"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, &fakeService{}, http.MethodPut, "/batches/4/"+tt.target, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestHandler_PackagingSteps_errors(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"carbonation", "packaging", "conditioning", "tasting"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, &fakeService{}, http.MethodPut, "/batches/x/"+target, `{}`)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("bad ID: status = %d, want 400", rec.Code)
			}

			svc := &fakeService{err: usecase.ErrNotFound}

			rec = serve(t, svc, http.MethodPut, "/batches/4/"+target, `{"label": "x"}`)
			if rec.Code != http.StatusNotFound {
				t.Errorf("save: status = %d, want 404: %s", rec.Code, rec.Body)
			}

			rec = serve(t, svc, http.MethodDelete, "/batches/4/"+target, "")
			if rec.Code != http.StatusNotFound {
				t.Errorf("delete: status = %d, want 404: %s", rec.Code, rec.Body)
			}

			svc = &fakeService{err: errors.Join(batch.ErrInvalidLog)}

			rec = serve(t, svc, http.MethodPut, "/batches/4/"+target, `{"label": "x"}`)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("invalid log: status = %d, want 400: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestHandler_DeletePackagingSteps(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"carbonation", "packaging", "conditioning", "tasting"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			svc := &fakeService{}

			rec := serve(t, svc, http.MethodDelete, "/batches/4/"+target, "")
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body)
			}

			if svc.batchID != 4 || svc.deletedStage != target {
				t.Errorf("batch %d deleted %q", svc.batchID, svc.deletedStage)
			}
		})
	}
}
