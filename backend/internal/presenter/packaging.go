package presenter

import (
	"gobrew/pkg/batch"
	"gobrew/pkg/measure/volume"
)

type (
	// Carbonation is how a batch was carbonated. Pressure is in bar,
	// temperature in °C, elevation in meters and volumes in liters; what does
	// not apply to the method, or was not given, is null.
	Carbonation struct {
		Method        string   `json:"method"`
		PressureBar   *float64 `json:"pressure_bar"`
		TemperatureC  *float64 `json:"temperature_c"`
		ElevationM    *float64 `json:"elevation_m"`
		TargetVolumes *float64 `json:"target_volumes"`
		Sugar         string   `json:"sugar,omitempty"`
		VolumeL       *float64 `json:"volume_l"`
		Days          int      `json:"days"`
	}

	// Packaging is how a batch was packaged. Volumes are in liters; what was
	// not given is null.
	Packaging struct {
		KegVolumeL  *float64 `json:"keg_volume_l"`
		BottleCount int      `json:"bottle_count"`
		BottleSizeL *float64 `json:"bottle_size_l"`
		LossesL     *float64 `json:"losses_l"`
		Label       string   `json:"label,omitempty"`
	}

	// Conditioning is the conditioning of a batch after packaging. The date is
	// YYYY-MM-DD and the temperature in °C.
	Conditioning struct {
		Days         int      `json:"days"`
		TemperatureC *float64 `json:"temperature_c"`
		EndedOn      string   `json:"ended_on,omitempty"`
		Notes        string   `json:"notes,omitempty"`
	}

	// Tasting is the sensory evaluation of a batch. The date is YYYY-MM-DD;
	// the scores are in [0, 5] and null while not given.
	Tasting struct {
		TastedOn    string   `json:"tasted_on,omitempty"`
		Appearance  *float64 `json:"appearance"`
		Aroma       *float64 `json:"aroma"`
		Flavor      *float64 `json:"flavor"`
		Body        *float64 `json:"body"`
		Carbonation *float64 `json:"carbonation"`
		Overall     *float64 `json:"overall"`
		Impressions string   `json:"impressions,omitempty"`
		NextTime    string   `json:"next_time,omitempty"`
	}

	// CarbonationReport is the carbonation of a batch against its style's
	// target range, in volumes of CO₂. The verdict is "below", "within",
	// "above" or "unknown".
	CarbonationReport struct {
		StyleTarget  *Range[float64] `json:"style_target"`
		Carbonation  *Carbonation    `json:"carbonation"`
		Volumes      *float64        `json:"volumes"`
		Verdict      string          `json:"verdict"`
		ElevationM   *float64        `json:"elevation_m"`
		TemperatureC *float64        `json:"temperature_c"`
		VolumeL      *float64        `json:"volume_l"`
		ResidualCO2  *float64        `json:"residual_co2"`
		PrimingSugar *float64        `json:"priming_sugar_g"`
	}

	// PackagingReport is the packaging of a batch. The date is YYYY-MM-DD and
	// the day is Dn.
	PackagingReport struct {
		PackagedOn    string     `json:"packaged_on,omitempty"`
		Day           *int       `json:"day"`
		Packaging     *Packaging `json:"packaging"`
		BottleVolumeL *float64   `json:"bottle_volume_l"`
		TotalVolumeL  *float64   `json:"total_volume_l"`
		LossesL       *float64   `json:"losses_l"`
	}

	// ConditioningReport is the conditioning of a batch. Dates are YYYY-MM-DD
	// and days are Dn; the status is "pending", "current" or "done".
	ConditioningReport struct {
		Status        string        `json:"status"`
		StartedOn     string        `json:"started_on,omitempty"`
		StartedDay    *int          `json:"started_day"`
		Conditioning  *Conditioning `json:"conditioning"`
		Days          int           `json:"days"`
		TemperatureC  *float64      `json:"temperature_c"`
		ReadyOn       string        `json:"ready_on,omitempty"`
		ReadyDay      *int          `json:"ready_day"`
		EndedOn       string        `json:"ended_on,omitempty"`
		EndedDay      *int          `json:"ended_day"`
		ElapsedDays   *int          `json:"elapsed_days"`
		RemainingDays *int          `json:"remaining_days"`
		Progress      *float64      `json:"progress"`
	}

	// ResultReport is the final result of a batch: the planned and actual
	// gravities in SG and strengths as decimal fractions, with a null actual
	// until it is known.
	ResultReport struct {
		OG              Comparison `json:"og"`
		FG              Comparison `json:"fg"`
		AlcoholByVolume Comparison `json:"abv"`
		AlcoholByWeight Comparison `json:"abw"`
		Attenuation     Comparison `json:"attenuation"`
	}

	// TastingReport is the tasting of a batch. The date is YYYY-MM-DD and the
	// day is Dn; the overall score is not rounded.
	TastingReport struct {
		TastedOn           string   `json:"tasted_on,omitempty"`
		Day                *int     `json:"day"`
		DaysAfterPackaging *int     `json:"days_after_packaging"`
		Tasting            *Tasting `json:"tasting"`
		Overall            *float64 `json:"overall"`
	}
)

// NewCarbonation returns the JSON representation of c.
func NewCarbonation(c batch.Carbonation) Carbonation {
	out := Carbonation{
		Method:        string(c.Method),
		TemperatureC:  celsius(c.Temperature),
		ElevationM:    optionalFinite(c.Elevation),
		TargetVolumes: optionalFinite(c.TargetVolumes),
		Sugar:         c.Sugar.String(),
		VolumeL:       liters(c.Volume),
		Days:          c.Days,
	}

	if c.Pressure != nil {
		p := finite(c.Pressure.InBar())
		out.PressureBar = &p
	}

	return out
}

// NewPackaging returns the JSON representation of p.
func NewPackaging(p batch.Packaging) Packaging {
	return Packaging{
		KegVolumeL:  liters(p.KegVolume),
		BottleCount: p.BottleCount,
		BottleSizeL: liters(p.BottleSize),
		LossesL:     liters(p.Losses),
		Label:       p.Label,
	}
}

// NewConditioning returns the JSON representation of c.
func NewConditioning(c batch.Conditioning) Conditioning {
	return Conditioning{
		Days:         c.Days,
		TemperatureC: celsius(c.Temperature),
		EndedOn:      formatDate(c.EndedOn),
		Notes:        c.Notes,
	}
}

// NewTasting returns the JSON representation of t.
func NewTasting(t batch.Tasting) Tasting {
	return Tasting{
		TastedOn:    formatDate(t.TastedOn),
		Appearance:  optionalFinite(t.Appearance),
		Aroma:       optionalFinite(t.Aroma),
		Flavor:      optionalFinite(t.Flavor),
		Body:        optionalFinite(t.Body),
		Carbonation: optionalFinite(t.Carbonation),
		Overall:     optionalFinite(t.Overall),
		Impressions: t.Impressions,
		NextTime:    t.NextTime,
	}
}

func newCarbonationReport(c batch.CarbonationReport) CarbonationReport {
	out := CarbonationReport{
		StyleTarget:  floatRange(c.StyleTarget),
		Volumes:      optionalFinite(c.Volumes),
		Verdict:      c.Verdict.String(),
		ElevationM:   optionalFinite(c.Elevation),
		TemperatureC: celsius(c.Temperature),
		VolumeL:      liters(c.Volume),
		ResidualCO2:  optionalFinite(c.ResidualCO2),
	}

	if c.Carbonation != nil {
		carbonation := NewCarbonation(*c.Carbonation)
		out.Carbonation = &carbonation
	}

	if c.PrimingSugar != nil {
		g := finite(c.PrimingSugar.InGrams())
		out.PrimingSugar = &g
	}

	return out
}

func newPackagingReport(p batch.PackagingReport) PackagingReport {
	out := PackagingReport{
		PackagedOn:    formatDate(p.PackagedOn),
		Day:           p.Day,
		BottleVolumeL: liters(p.BottleVolume),
		TotalVolumeL:  liters(p.TotalVolume),
		LossesL:       liters(p.Losses),
	}

	if p.Packaging != nil {
		packaging := NewPackaging(*p.Packaging)
		out.Packaging = &packaging
	}

	return out
}

func newConditioningReport(c batch.ConditioningReport) ConditioningReport {
	out := ConditioningReport{
		Status:        string(c.Status),
		StartedOn:     formatDate(c.StartedOn),
		StartedDay:    c.StartedDay,
		Days:          c.Days,
		TemperatureC:  celsius(c.Temperature),
		ReadyOn:       formatDate(c.ReadyOn),
		ReadyDay:      c.ReadyDay,
		EndedOn:       formatDate(c.EndedOn),
		EndedDay:      c.EndedDay,
		ElapsedDays:   c.ElapsedDays,
		RemainingDays: c.RemainingDays,
		Progress:      optionalFinite(c.Progress),
	}

	if c.Conditioning != nil {
		conditioning := NewConditioning(*c.Conditioning)
		out.Conditioning = &conditioning
	}

	return out
}

func newResultReport(r batch.ResultReport) ResultReport {
	return ResultReport{
		OG:              comparison(r.OriginalGravity, densitySG),
		FG:              comparison(r.FinalGravity, densitySG),
		AlcoholByVolume: comparison(r.AlcoholByVolume, identity),
		AlcoholByWeight: comparison(r.AlcoholByWeight, identity),
		Attenuation:     comparison(r.Attenuation, identity),
	}
}

func newTastingReport(t batch.TastingReport) TastingReport {
	out := TastingReport{
		TastedOn:           formatDate(t.TastedOn),
		Day:                t.Day,
		DaysAfterPackaging: t.DaysAfterPackaging,
		Overall:            optionalFinite(t.Overall),
	}

	if t.Tasting != nil {
		tasting := NewTasting(*t.Tasting)
		out.Tasting = &tasting
	}

	return out
}

// liters returns v in liters, or nil when v is nil.
func liters(v *volume.Volume) *float64 {
	if v == nil {
		return nil
	}

	l := finite(v.InLiters())

	return &l
}
