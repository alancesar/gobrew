package calculator_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gobrew/internal/handler"
	"gobrew/internal/handler/calculator"
)

func TestHandler_Results(t *testing.T) {
	t.Parallel()

	const grist = `[{"category":"Grain","quantity_g":4500,"color_lovibond":3,"ppg":37}]`

	tests := []struct {
		name   string
		target string
		body   string
		field  string
		want   float64
		tol    float64
	}{
		{"abv", "/alcohol", `{"og":1.050,"fg":1.010}`, "abv", 0.0525, 0.001},
		{"attenuation", "/alcohol", `{"og":1.050,"fg":1.010}`, "attenuation", 0.8, 1e-9},
		{"og from brix", "/refractometer", `{"og_brix":12,"wort_correction":1.04}`, "og_sg", 1.0464, 0.0005},
		{"forced", "/carbonation/forced", `{"pressure_bar":0.83,"temperature_c":4}`, "volumes_co2", 2.4, 0.15},
		{"priming", "/carbonation/priming", `{"target_volumes":2.4,"temperature_c":20,"volume_l":20,"sugar":"sucrose"}`, "sugar_g", 100, 40},
		{
			"tinseth", "/ibu",
			`{"method":"tinseth","wort_gravity":1.050,"wort_volume_l":20,"batch_size_l":20,
			"hops":[{"quantity_g":30,"alpha_acids":0.1,"form":"pellet","application":"boil","duration":60}]}`,
			"ibu", 30, 8,
		},
		{"color", "/color", `{"batch_size_l":20,"fermentables":` + grist + `}`, "color.srm", 3.5, 3},
		{
			"efficiency", "/efficiency", `{"measured_gravity":1.050,"volume_l":20,"fermentables":` + grist + `}`,
			"efficiency", 0.7, 0.4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, tt.target, tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}

			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}

			var cur any = body

			for key := range strings.SplitSeq(tt.field, ".") {
				obj, isObject := cur.(map[string]any)
				if !isObject {
					t.Fatalf("%s: %v is not an object", tt.field, cur)
				}

				cur = obj[key]
			}

			got, ok := cur.(float64)
			if !ok || math.Abs(got-tt.want) > tt.tol {
				t.Errorf("%s = %v, want %v ± %v", tt.field, cur, tt.want, tt.tol)
			}
		})
	}
}

func TestHandler_RefractometerFinal(t *testing.T) {
	t.Parallel()

	rec := serve(t, "/refractometer", `{"og_brix":12,"fg_brix":6}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"fg_sg"`) {
		t.Errorf("status = %d, body = %s, want 200 with fg_sg", rec.Code, rec.Body)
	}

	rec = serve(t, "/refractometer", `{"og_brix":12}`)
	if strings.Contains(rec.Body.String(), "fg_sg") {
		t.Errorf("body = %s, want no fg_sg without a final reading", rec.Body)
	}
}

func TestHandler_BadRequests(t *testing.T) {
	t.Parallel()

	hopJSON := `{"quantity_g":30,"alpha_acids":0.1,"form":"pellet","application":"boil","duration":60}`
	ibu := func(method, volume string) string {
		return `{"method":"` + method + `","wort_gravity":1.05,"wort_volume_l":` + volume + `,"batch_size_l":20,"hops":[` + hopJSON + `]}`
	}

	tests := []struct {
		name, target, body string
	}{
		{"malformed", "/alcohol", `{`},
		{"og too high", "/alcohol", `{"og":1.8,"fg":1.01}`},
		{"og of water", "/alcohol", `{"og":1.0,"fg":1.0}`},
		{"fg above og", "/alcohol", `{"og":1.05,"fg":1.06}`},
		{"gravity unit", "/alcohol", `{"og":1.05,"fg":1.01,"gravity_unit":"plato"}`},
		{"no brix", "/refractometer", `{}`},
		{"zero final brix", "/refractometer", `{"og_brix":12,"fg_brix":0}`},
		{"negative wort correction", "/refractometer", `{"og_brix":12,"wort_correction":-1}`},
		{"elevation too high", "/carbonation/forced", `{"pressure_bar":1,"temperature_c":4,"elevation_m":9001}`},
		{"hop form", "/ibu", `{"method":"tinseth","wort_gravity":1.05,"wort_volume_l":20,"batch_size_l":20,"hops":[{"quantity_g":30,"alpha_acids":0.1,"form":"cone","application":"boil","duration":60}]}`},
		{"hop alpha acids", "/ibu", `{"method":"tinseth","wort_gravity":1.05,"wort_volume_l":20,"batch_size_l":20,"hops":[{"quantity_g":30,"alpha_acids":10,"form":"pellet","application":"boil","duration":60}]}`},
		{"unknown category", "/efficiency", `{"measured_gravity":1.05,"volume_l":20,"fermentables":[{"category":"Rock","quantity_g":500,"ppg":37}]}`},
		{"no ppg", "/efficiency", `{"measured_gravity":1.05,"volume_l":20,"fermentables":[{"category":"Grain","quantity_g":500}]}`},
		{"negative pressure", "/carbonation/forced", `{"pressure_bar":-1,"temperature_c":4}`},
		{"unknown sugar", "/carbonation/priming", `{"target_volumes":2.4,"temperature_c":20,"volume_l":20,"sugar":"honey"}`},
		{"zero volume", "/carbonation/priming", `{"target_volumes":2.4,"temperature_c":20,"volume_l":0,"sugar":"sucrose"}`},
		{"unknown method", "/ibu", ibu("nope", "20")},
		{"zero wort volume", "/ibu", ibu("tinseth", "0")},
		{"no hops", "/ibu", `{"method":"tinseth","wort_gravity":1.05,"wort_volume_l":20,"batch_size_l":20}`},
		{"no fermentables", "/color", `{"batch_size_l":20}`},
		{"no mashed grain", "/efficiency", `{"measured_gravity":1.05,"volume_l":20,"fermentables":[{"category":"Sugar","quantity_g":500,"ppg":46}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if rec := serve(t, tt.target, tt.body); rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400: %s", rec.Code, rec.Body)
			}
		})
	}
}

func serve(t *testing.T, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	h := calculator.NewHandler(handler.NewResponder(slog.New(slog.NewTextHandler(io.Discard, nil)))).Routes()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, strings.NewReader(body)))

	return rec
}
