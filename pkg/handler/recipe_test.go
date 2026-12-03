package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/presenter"
	"gobrew/pkg/recipe/hop"
)

const validBitternessBody = `{
	"method": "tinseth",
	"wort_gravity": {"unit": "sg", "amount": 1.050},
	"wort_volume": {"unit": "l", "amount": 20},
	"hops": [
		{
			"quantity": {"unit": "g", "amount": 30},
			"alpha_acids": 0.12,
			"form": "pellet",
			"application": {"type": "boil", "duration": 60}
		},
		{
			"quantity": {"unit": "g", "amount": 50},
			"alpha_acids": 0.08,
			"form": "whole",
			"application": {"type": "dry_hopping", "duration": 3}
		}
	]
}`

func postBitterness(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/recipe/calculate/bitterness", strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewRouter().ServeHTTP(rec, req)

	return rec
}

func TestRecipe_Bitterness(t *testing.T) {
	t.Parallel()

	rec := postBitterness(t, validBitternessBody)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var got presenter.CalculateBitternessResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	// batch_size is omitted, so it defaults to wort_volume; dry hopping is
	// ignored.
	want := hop.Hops{{
		Quantity:    mass.NewInGram(30),
		AlphaAcids:  0.12,
		Application: hop.Application{Type: hop.BoilApplication, Duration: 60},
	}}.ExpectedBitterness(density.NewInSG(1.050), volume.NewInLiter(20), volume.NewInLiter(20), hop.TinsethMethod)

	if got.Method != "tinseth" || got.IBU != want {
		t.Errorf("response = %+v, want method tinseth and ibu %v", got, want)
	}
}

func TestRecipe_Bitterness_BadRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		body        string
		wantDetails []string
	}{
		{
			name: "malformed json",
			body: `{"method":`,
		},
		{
			name:        "unknown method",
			body:        strings.Replace(validBitternessBody, `"tinseth"`, `"garetz"`, 1),
			wantDetails: []string{"method: oneof=tinseth rager daniels"},
		},
		{
			name:        "unsupported plato gravity",
			body:        strings.Replace(validBitternessBody, `"unit": "sg"`, `"unit": "p"`, 1),
			wantDetails: []string{"wort_gravity.unit: oneof=sg bx"},
		},
		{
			name:        "invalid hop form",
			body:        strings.Replace(validBitternessBody, `"pellet"`, `"powder"`, 1),
			wantDetails: []string{"hops[0].form: oneof=pellet whole"},
		},
		{
			name:        "alpha acids as percentage",
			body:        strings.Replace(validBitternessBody, `0.12`, `12`, 1),
			wantDetails: []string{"hops[0].alpha_acids: lte=1"},
		},
		{
			name: "no hops",
			body: `{
				"method": "rager",
				"wort_gravity": {"unit": "sg", "amount": 1.050},
				"wort_volume": {"unit": "l", "amount": 20},
				"hops": []
			}`,
			wantDetails: []string{"hops: min=1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := postBitterness(t, tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body)
			}

			var got errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decoding response: %v", err)
			}

			if !slices.Equal(got.Details, tt.wantDetails) {
				t.Errorf("details = %q, want %q", got.Details, tt.wantDetails)
			}
		})
	}
}
