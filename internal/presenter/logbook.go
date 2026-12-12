package presenter

import (
	"strings"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/volume"
)

type (
	// Log is the JSON representation of what is recorded for a batch on the
	// brew day. Times are RFC 3339 in UTC.
	Log struct {
		Steps         []StepLog      `json:"steps"`
		HopAdditions  []HopAddition  `json:"hop_additions"`
		MiscAdditions []MiscAddition `json:"misc_additions"`
		Measurements  []Measurement  `json:"measurements"`
		// Events are the fermentation events, planned or done.
		Events []Event `json:"events"`
		// Maturation is the optional maturation step, null while not
		// recorded.
		Maturation          *Maturation          `json:"maturation"`
		MaturationAdditions []MaturationAddition `json:"maturation_additions"`
		Incidents           []Incident           `json:"incidents"`
		// Carbonation, Packaging, Conditioning and Tasting are the steps
		// after fermentation, null while not recorded.
		Carbonation  *Carbonation  `json:"carbonation"`
		Packaging    *Packaging    `json:"packaging"`
		Conditioning *Conditioning `json:"conditioning"`
		Tasting      *Tasting      `json:"tasting"`
	}

	// StepLog is a brew-day step with its start and completion times,
	// omitted while not reached.
	StepLog struct {
		Stage       string `json:"stage"`
		StartedAt   string `json:"started_at,omitempty"`
		CompletedAt string `json:"completed_at,omitempty"`
	}

	// HopAddition is when the boil hop at index Hop of the recipe was added.
	HopAddition struct {
		Hop     int    `json:"hop"`
		AddedAt string `json:"added_at"`
	}

	// MiscAddition is when the boil misc ingredient at index Misc of the
	// recipe was added.
	MiscAddition struct {
		Misc    int    `json:"misc"`
		AddedAt string `json:"added_at"`
	}

	// Measurement is one logbook entry. A value not measured is omitted;
	// volumes are in liters, temperatures in °C and the gravity in the unit it
	// was read in ("sg" or "brix").
	Measurement struct {
		ID           int64    `json:"id"`
		Stage        string   `json:"stage"`
		TakenAt      string   `json:"taken_at"`
		Point        string   `json:"point,omitempty"`
		Description  string   `json:"description"`
		VolumeL      *float64 `json:"volume_l,omitempty"`
		TemperatureC *float64 `json:"temperature_c,omitempty"`
		PH           *float64 `json:"ph,omitempty"`
		Gravity      *float64 `json:"gravity,omitempty"`
		GravityUnit  string   `json:"gravity_unit,omitempty"`
	}

	// Report is the JSON representation of a batch compared with its recipe.
	Report struct {
		Brew         BrewReport         `json:"brew"`
		Fermentation FermentationReport `json:"fermentation"`
		Maturation   MaturationReport   `json:"maturation"`
		Carbonation  CarbonationReport  `json:"carbonation"`
		Packaging    PackagingReport    `json:"packaging"`
		Conditioning ConditioningReport `json:"conditioning"`
		Result       ResultReport       `json:"result"`
		Tasting      TastingReport      `json:"tasting"`
		Incidents    []IncidentState    `json:"incidents"`
	}

	// BrewReport is the brew day of a batch: the steps, the boil additions
	// and the planned and actual values of the measured points.
	BrewReport struct {
		Steps          []StepState    `json:"steps"`
		StepsDone      int            `json:"steps_done"`
		ElapsedSeconds int64          `json:"elapsed_seconds"`
		Boil           []BoilAddition `json:"boil"`
		PreBoilVolume  Comparison     `json:"pre_boil_volume_l"`
		PreBoilGravity Comparison     `json:"pre_boil_gravity"`
		PostBoilVolume Comparison     `json:"post_boil_volume_l"`
		OG             Comparison     `json:"og"`
		FermenterVol   Comparison     `json:"fermenter_volume_l"`
		Efficiency     *float64       `json:"efficiency"`
		Pending        []string       `json:"pending"`
		// Pitch is the pitch event with the yeast details, null while not
		// recorded.
		Pitch *Event `json:"pitch"`
	}

	// StepState is a brew-day step with its status: pending, current or done.
	StepState struct {
		StepLog
		Status string `json:"status"`
	}

	// BoilAddition is a boil hop or misc ingredient of the recipe, by index in
	// its list, the boil minute it goes in at and when it was added.
	BoilAddition struct {
		Ingredient string `json:"ingredient"`
		Index      int    `json:"index"`
		Minute     int    `json:"minute"`
		AddedAt    string `json:"added_at,omitempty"`
	}

	// Comparison is a planned value and the actual one, null while not
	// measured.
	Comparison struct {
		Planned float64  `json:"planned"`
		Actual  *float64 `json:"actual"`
	}
)

// NewLog returns the JSON representation of l.
func NewLog(l batch.Log) Log {
	out := Log{
		Steps:         Slice(l.Steps, NewStepLog),
		HopAdditions:  Slice(l.HopAdditions, NewHopAddition),
		MiscAdditions: Slice(l.MiscAdditions, NewMiscAddition),
		Measurements:  Slice(l.Measurements, NewMeasurement),
		Events:        Slice(l.Events, NewEvent),

		MaturationAdditions: Slice(l.MaturationAdditions, NewMaturationAddition),
		Incidents:           Slice(l.Incidents, NewIncident),
	}

	if l.Maturation != nil {
		m := NewMaturation(*l.Maturation)
		out.Maturation = &m
	}

	if l.Carbonation != nil {
		c := NewCarbonation(*l.Carbonation)
		out.Carbonation = &c
	}

	if l.Packaging != nil {
		p := NewPackaging(*l.Packaging)
		out.Packaging = &p
	}

	if l.Conditioning != nil {
		c := NewConditioning(*l.Conditioning)
		out.Conditioning = &c
	}

	if l.Tasting != nil {
		t := NewTasting(*l.Tasting)
		out.Tasting = &t
	}

	return out
}

// NewStepLog returns the JSON representation of s.
func NewStepLog(s batch.StepLog) StepLog {
	return StepLog{
		Stage:       string(s.Stage),
		StartedAt:   formatTime(s.StartedAt),
		CompletedAt: formatTime(s.CompletedAt),
	}
}

// NewHopAddition returns the JSON representation of a.
func NewHopAddition(a batch.HopAddition) HopAddition {
	return HopAddition{Hop: a.Hop, AddedAt: formatTime(a.AddedAt)}
}

// NewMiscAddition returns the JSON representation of a.
func NewMiscAddition(a batch.MiscAddition) MiscAddition {
	return MiscAddition{Misc: a.Misc, AddedAt: formatTime(a.AddedAt)}
}

// NewMeasurement returns the JSON representation of m.
func NewMeasurement(m batch.Measurement) Measurement {
	out := Measurement{
		ID:          m.ID,
		Stage:       string(m.Stage),
		TakenAt:     formatTime(m.TakenAt),
		Point:       string(m.Point),
		Description: m.Description,
		PH:          m.PH,
	}

	if m.Volume != nil {
		v := finite(m.Volume.InLiters())
		out.VolumeL = &v
	}

	if m.Temperature != nil {
		t := finite(m.Temperature.InCelsius())
		out.TemperatureC = &t
	}

	if m.Gravity != nil {
		g := finite(m.Gravity.Amount())
		out.Gravity, out.GravityUnit = &g, strings.ToLower(m.Gravity.Unit())
	}

	return out
}

// NewReport returns the JSON representation of r.
func NewReport(r batch.Report) Report {
	b := r.Brew

	brew := BrewReport{
		Steps: Slice(b.Steps, func(s batch.StepState) StepState {
			return StepState{StepLog: NewStepLog(s.StepLog), Status: string(s.Status)}
		}),
		StepsDone:      b.StepsDone,
		ElapsedSeconds: int64(b.Elapsed / time.Second),
		Boil: Slice(b.Boil, func(a batch.BoilAddition) BoilAddition {
			return BoilAddition{
				Ingredient: string(a.Ingredient),
				Index:      a.Index,
				Minute:     a.Minute,
				AddedAt:    formatTime(a.AddedAt),
			}
		}),
		PreBoilVolume:  comparison(b.PreBoilVolume, volumeLiters),
		PreBoilGravity: comparison(b.PreBoilGravity, densitySG),
		PostBoilVolume: comparison(b.PostBoilVolume, volumeLiters),
		OG:             comparison(b.OriginalGravity, densitySG),
		FermenterVol:   comparison(b.FermenterVolume, volumeLiters),
		Efficiency:     optionalFinite(b.Efficiency),
		Pending:        Slice(b.Pending, func(p batch.Point) string { return string(p) }),
	}

	if b.Pitch != nil {
		pitch := NewEvent(*b.Pitch)
		brew.Pitch = &pitch
	}

	return Report{
		Brew:         brew,
		Fermentation: newFermentationReport(r.Fermentation),
		Maturation:   newMaturationReport(r.Maturation),
		Carbonation:  newCarbonationReport(r.Carbonation),
		Packaging:    newPackagingReport(r.Packaging),
		Conditioning: newConditioningReport(r.Conditioning),
		Result:       newResultReport(r.Result),
		Tasting:      newTastingReport(r.Tasting),
		Incidents:    Slice(r.Incidents, newIncidentState),
	}
}

// formatTime returns t as RFC 3339 in UTC, or "" for the zero time.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(time.RFC3339)
}

// comparison returns the JSON representation of c, with value turning each
// side into a number.
func comparison[T any](c batch.Comparison[T], value func(T) float64) Comparison {
	out := Comparison{Planned: finite(value(c.Planned))}

	if c.Actual != nil {
		actual := finite(value(*c.Actual))
		out.Actual = &actual
	}

	return out
}

func volumeLiters(v volume.Volume) float64 {
	return v.InLiters()
}

func densitySG(d density.Density) float64 {
	return d.InSG()
}

func optionalFinite(v *float64) *float64 {
	if v == nil {
		return nil
	}

	f := finite(*v)

	return &f
}
