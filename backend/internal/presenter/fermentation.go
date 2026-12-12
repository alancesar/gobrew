package presenter

import (
	"math"
	"net/http"
	"slices"
	"time"

	"gobrew/pkg/batch"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/recipe/fermentation"
	"gobrew/pkg/usecase"
)

const (
	// projectionMaxDays caps the days of the projected curve.
	projectionMaxDays = 120
	// projectionDefaultDays is the length of the curve without a done-by
	// time.
	projectionDefaultDays = 30
)

type (
	// Event is something planned for, or done to, a batch over a range of
	// days Dn. Times are RFC 3339; a value not given is omitted.
	Event struct {
		ID           int64    `json:"id"`
		Kind         string   `json:"kind"`
		StartDay     int      `json:"start_day"`
		EndDay       int      `json:"end_day"`
		StartedAt    string   `json:"started_at,omitempty"`
		EndedAt      string   `json:"ended_at,omitempty"`
		Description  string   `json:"description"`
		TemperatureC *float64 `json:"temperature_c,omitempty"`
		Hop          *int     `json:"hop,omitempty"`
		QuantityG    *float64 `json:"quantity_g,omitempty"`
		Generation   int      `json:"generation,omitempty"`
		Hydrated     bool     `json:"hydrated,omitempty"`
	}

	// EventState is an event with its status (pending, current or done) and
	// the days Dn it started and ended.
	EventState struct {
		Event
		Status     string `json:"status"`
		StartedDay *int   `json:"started_day"`
		EndedDay   *int   `json:"ended_day"`
	}

	// Maturation is the maturation step. Dates are YYYY-MM-DD.
	Maturation struct {
		Vessel       string   `json:"vessel,omitempty"`
		Barrel       string   `json:"barrel,omitempty"`
		StartedOn    string   `json:"started_on,omitempty"`
		Days         int      `json:"days,omitempty"`
		TemperatureC *float64 `json:"temperature_c,omitempty"`
		EndedOn      string   `json:"ended_on,omitempty"`
		Notes        string   `json:"notes,omitempty"`
	}

	// MaturationAddition is an ingredient added during maturation.
	MaturationAddition struct {
		ID        int64   `json:"id"`
		Misc      *int    `json:"misc,omitempty"`
		Name      string  `json:"name,omitempty"`
		Amount    float64 `json:"amount,omitempty"`
		Unit      string  `json:"unit,omitempty"`
		AddedAt   string  `json:"added_at"`
		RemovedAt string  `json:"removed_at,omitempty"`
		Notes     string  `json:"notes,omitempty"`
	}

	// FermentationReport is the fermentation of a batch against its recipe.
	FermentationReport struct {
		Readings          []Reading        `json:"readings"`
		Gravity           *float64         `json:"gravity"`
		Attenuation       Comparison       `json:"attenuation"`
		Alcohol           Comparison       `json:"alcohol"`
		TemperatureC      *float64         `json:"temperature_c"`
		TargetTemperature TemperatureRange `json:"target_temperature_c"`
		TargetEvent       string           `json:"target_event,omitempty"`
		InRange           bool             `json:"in_range"`
		PitchedAt         string           `json:"pitched_at,omitempty"`
		Projection        *Projection      `json:"projection"`
		DoneBy            string           `json:"done_by,omitempty"`
		Events            []EventState     `json:"events"`
		Stability         Stability        `json:"stability"`
		FinalGravity      Comparison       `json:"final_gravity"`
	}

	// Reading is a gravity measurement with its day Dn and corrected gravity.
	Reading struct {
		Measurement
		Day int     `json:"day"`
		SG  float64 `json:"sg"`
	}

	// TemperatureRange is a range in °C.
	TemperatureRange struct {
		Min float64 `json:"min"`
		Max float64 `json:"max"`
	}

	// Projection is the gravity projected down to the final gravity, a point
	// per day since the pitch.
	Projection struct {
		FinalGravity float64           `json:"final_gravity"`
		Points       []ProjectionPoint `json:"points"`
	}

	// ProjectionPoint is the projected gravity a number of days after the
	// pitch.
	ProjectionPoint struct {
		Day     int     `json:"day"`
		Gravity float64 `json:"gravity"`
	}

	// Stability is the check for the end of fermentation: the latest reading
	// against an earlier one, null while missing.
	Stability struct {
		Previous *Reading `json:"previous"`
		Latest   *Reading `json:"latest"`
		Stable   bool     `json:"stable"`
	}

	// MaturationReport is the optional maturation of a batch. Dates are
	// YYYY-MM-DD and days are Dn; a value not known is null.
	MaturationReport struct {
		Active            bool                      `json:"active"`
		Status            string                    `json:"status"`
		Maturation        *Maturation               `json:"maturation"`
		StartedOn         string                    `json:"started_on,omitempty"`
		StartedDay        *int                      `json:"started_day"`
		Days              int                       `json:"days"`
		ReadyOn           string                    `json:"ready_on,omitempty"`
		ReadyDay          *int                      `json:"ready_day"`
		EndedOn           string                    `json:"ended_on,omitempty"`
		EndedDay          *int                      `json:"ended_day"`
		ElapsedDays       *int                      `json:"elapsed_days"`
		RemainingDays     *int                      `json:"remaining_days"`
		Progress          *float64                  `json:"progress"`
		Additions         []MaturationAdditionState `json:"additions"`
		Readings          []Reading                 `json:"readings"`
		Gravity           *float64                  `json:"gravity"`
		PHReadings        []PHReading               `json:"ph_readings"`
		PH                *float64                  `json:"ph"`
		TemperatureC      *float64                  `json:"temperature_c"`
		TargetTemperature *float64                  `json:"target_temperature_c"`
		InRange           bool                      `json:"in_range"`
	}

	// MaturationAdditionState is a maturation addition with its resolved
	// ingredient, days Dn and the days it stayed in contact with the beer.
	MaturationAdditionState struct {
		MaturationAddition
		ResolvedName   string  `json:"resolved_name"`
		ResolvedAmount float64 `json:"resolved_amount"`
		ResolvedUnit   string  `json:"resolved_unit,omitempty"`
		AddedDay       *int    `json:"added_day"`
		RemovedDay     *int    `json:"removed_day"`
		ContactDays    int     `json:"contact_days"`
	}

	// PHReading is a pH measurement with its day Dn.
	PHReading struct {
		Measurement
		Day *int `json:"day"`
	}

	// Incident is something that went wrong with a batch, with its photos.
	Incident struct {
		ID          int64   `json:"id"`
		Stage       string  `json:"stage"`
		OccurredAt  string  `json:"occurred_at"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Severity    string  `json:"severity"`
		Photos      []Photo `json:"photos"`
	}

	// IncidentState is an incident with the day Dn it occurred.
	IncidentState struct {
		Incident
		Day *int `json:"day"`
	}

	// Photo is a picture of an incident. Its URL comes from the photo
	// endpoint, signed for a while.
	Photo struct {
		ID          int64  `json:"id"`
		Key         string `json:"key"`
		ContentType string `json:"content_type"`
		UploadedAt  string `json:"uploaded_at"`
	}

	// PresignedRequest is a request to the object storage that the app sends
	// as is, with every header given, before it expires.
	PresignedRequest struct {
		Method    string            `json:"method"`
		URL       string            `json:"url"`
		Headers   map[string]string `json:"headers"`
		ExpiresAt string            `json:"expires_at,omitempty"`
	}

	// PhotoUpload is where to send a new photo, and the key that records it
	// afterwards.
	PhotoUpload struct {
		Key string `json:"key"`
		PresignedRequest
	}

	// PhotoURL is the request that reads a photo.
	PhotoURL struct {
		PhotoID int64 `json:"photo_id"`
		PresignedRequest
	}
)

// NewEvent returns the JSON representation of e.
func NewEvent(e batch.Event) Event {
	out := Event{
		ID:          e.ID,
		Kind:        string(e.Kind),
		StartDay:    e.StartDay,
		EndDay:      e.EndDay,
		StartedAt:   formatTime(e.StartedAt),
		EndedAt:     formatTime(e.EndedAt),
		Description: e.Description,
		Hop:         e.Hop,
		Generation:  e.Generation,
		Hydrated:    e.Hydrated,
	}

	out.TemperatureC = celsius(e.Temperature)

	if g := e.Quantity.InGrams(); g != 0 {
		g = finite(g)
		out.QuantityG = &g
	}

	return out
}

// NewMaturation returns the JSON representation of m.
func NewMaturation(m batch.Maturation) Maturation {
	return Maturation{
		Vessel:       string(m.Vessel),
		Barrel:       m.Barrel,
		StartedOn:    formatDate(m.StartedOn),
		Days:         m.Days,
		TemperatureC: celsius(m.Temperature),
		EndedOn:      formatDate(m.EndedOn),
		Notes:        m.Notes,
	}
}

// NewMaturationAddition returns the JSON representation of a.
func NewMaturationAddition(a batch.MaturationAddition) MaturationAddition {
	return MaturationAddition{
		ID:        a.ID,
		Misc:      a.Misc,
		Name:      a.Name,
		Amount:    finite(a.Amount),
		Unit:      string(a.Unit),
		AddedAt:   formatTime(a.AddedAt),
		RemovedAt: formatTime(a.RemovedAt),
		Notes:     a.Notes,
	}
}

// NewIncident returns the JSON representation of i.
func NewIncident(i batch.Incident) Incident {
	return Incident{
		ID:          i.ID,
		Stage:       string(i.Stage),
		OccurredAt:  formatTime(i.OccurredAt),
		Title:       i.Title,
		Description: i.Description,
		Severity:    string(i.Severity),
		Photos:      Slice(i.Photos, NewPhoto),
	}
}

// NewPhoto returns the JSON representation of p.
func NewPhoto(p batch.Photo) Photo {
	return Photo{
		ID:          p.ID,
		Key:         p.Key,
		ContentType: p.ContentType,
		UploadedAt:  formatTime(p.UploadedAt),
	}
}

// NewPresignedRequest returns the JSON representation of r.
func NewPresignedRequest(r usecase.PresignedRequest) PresignedRequest {
	headers := make(map[string]string, len(r.Header))
	for name := range r.Header {
		if http.CanonicalHeaderKey(name) == "Host" {
			continue // the client takes it from the URL
		}

		headers[name] = r.Header.Get(name)
	}

	return PresignedRequest{
		Method:    r.Method,
		URL:       r.URL,
		Headers:   headers,
		ExpiresAt: formatTime(r.ExpiresAt),
	}
}

// NewPhotoUpload returns the JSON representation of u.
func NewPhotoUpload(u usecase.PhotoUpload) PhotoUpload {
	return PhotoUpload{Key: u.Key, PresignedRequest: NewPresignedRequest(u.PresignedRequest)}
}

func newFermentationReport(f batch.FermentationReport) FermentationReport {
	out := FermentationReport{
		Readings:     Slice(f.Readings, newReading),
		Gravity:      densitySGPtr(f.Gravity),
		Attenuation:  comparison(f.Attenuation, identity),
		Alcohol:      comparison(f.Alcohol, identity),
		TemperatureC: celsius(f.Temperature),
		TargetTemperature: TemperatureRange{
			Min: finite(f.TargetTemperature.Min.InCelsius()),
			Max: finite(f.TargetTemperature.Max.InCelsius()),
		},
		TargetEvent: string(f.TargetEvent),
		InRange:     f.InRange,
		PitchedAt:   formatTime(f.PitchedAt),
		Projection:  newProjection(f.Projection, f.PitchedAt, f.DoneBy),
		DoneBy:      formatTime(f.DoneBy),
		Events: Slice(f.Events, func(s batch.EventState) EventState {
			return EventState{
				Event:      NewEvent(s.Event),
				Status:     string(s.Status),
				StartedDay: s.StartedDay,
				EndedDay:   s.EndedDay,
			}
		}),
		Stability: Stability{
			Previous: optionalReading(f.Stability.Previous),
			Latest:   optionalReading(f.Stability.Latest),
			Stable:   f.Stability.Stable,
		},
		FinalGravity: comparison(f.FinalGravity, densitySG),
	}

	return out
}

func newMaturationReport(m batch.MaturationReport) MaturationReport {
	out := MaturationReport{
		Active:        m.Active,
		Status:        string(m.Status),
		StartedOn:     formatDate(m.StartedOn),
		StartedDay:    m.StartedDay,
		Days:          m.Days,
		ReadyOn:       formatDate(m.ReadyOn),
		ReadyDay:      m.ReadyDay,
		EndedOn:       formatDate(m.EndedOn),
		EndedDay:      m.EndedDay,
		ElapsedDays:   m.ElapsedDays,
		RemainingDays: m.RemainingDays,
		Progress:      optionalFinite(m.Progress),
		Additions: Slice(m.Additions, func(a batch.MaturationAdditionState) MaturationAdditionState {
			return MaturationAdditionState{
				MaturationAddition: NewMaturationAddition(a.Addition),
				ResolvedName:       a.Name,
				ResolvedAmount:     finite(a.Amount),
				ResolvedUnit:       string(a.Unit),
				AddedDay:           a.AddedDay,
				RemovedDay:         a.RemovedDay,
				ContactDays:        a.ContactDays,
			}
		}),
		Readings: Slice(m.Readings, newReading),
		Gravity:  densitySGPtr(m.Gravity),
		PHReadings: Slice(m.PHReadings, func(p batch.PHReading) PHReading {
			return PHReading{Measurement: NewMeasurement(p.Measurement), Day: p.Day}
		}),
		PH:           optionalFinite(m.PH),
		TemperatureC: celsius(m.Temperature),
		InRange:      m.InRange,
	}

	if m.Maturation != nil {
		mat := NewMaturation(*m.Maturation)
		out.Maturation = &mat
	}

	out.TargetTemperature = celsius(m.TargetTemperature)

	return out
}

func newIncidentState(s batch.IncidentState) IncidentState {
	return IncidentState{Incident: NewIncident(s.Incident), Day: s.Day}
}

func newReading(r batch.Reading) Reading {
	return Reading{Measurement: NewMeasurement(r.Measurement), Day: r.Day, SG: finite(r.SG.InSG())}
}

// newProjection samples the curve once a day from the pitch to the day the
// beer is done, or nil without a curve.
func newProjection(c *fermentation.Curve, pitchedAt, doneBy time.Time) *Projection {
	if c == nil {
		return nil
	}

	days := projectionDefaultDays

	if !doneBy.IsZero() && doneBy.After(pitchedAt) {
		days = min(int(math.Ceil(doneBy.Sub(pitchedAt).Hours()/24)), projectionMaxDays)
	}

	out := &Projection{FinalGravity: finite(c.FinalGravity().InSG()), Points: make([]ProjectionPoint, 0, days+1)}

	for d := 0; d <= days; d++ {
		g := c.GravityAt(time.Duration(d) * 24 * time.Hour)
		out.Points = append(out.Points, ProjectionPoint{Day: d, Gravity: finite(g.InSG())})
	}

	return out
}

// NewPhotoURLs returns the requests that read the photos, by photo ID.
func NewPhotoURLs(urls map[int64]usecase.PresignedRequest) []PhotoURL {
	out := make([]PhotoURL, 0, len(urls))

	for id, req := range urls {
		out = append(out, PhotoURL{PhotoID: id, PresignedRequest: NewPresignedRequest(req)})
	}

	slices.SortFunc(out, func(a, b PhotoURL) int { return int(a.PhotoID - b.PhotoID) })

	return out
}

func celsius(t *temperature.Temperature) *float64 {
	if t == nil {
		return nil
	}

	c := finite(t.InCelsius())

	return &c
}

func identity(v float64) float64 {
	return v
}

func densitySGPtr(d *density.Density) *float64 {
	if d == nil {
		return nil
	}

	g := finite(d.InSG())

	return &g
}

func optionalReading(r *batch.Reading) *Reading {
	if r == nil {
		return nil
	}

	out := newReading(*r)

	return &out
}
