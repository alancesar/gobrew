package calculator

import (
	"fmt"
	"math"
	"strings"

	"gobrew/internal/handler"
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe/fermentable"
	"gobrew/pkg/recipe/hop"
)

const (
	// maxGravity is the original gravity at which the ABV formula diverges.
	maxGravity = 1.775

	defaultWortCorrection = 1.04
	maxElevationMeters    = 9000
)

type (
	alcoholRequest struct {
		OG          float64 `json:"og"`
		FG          float64 `json:"fg"`
		GravityUnit string  `json:"gravity_unit"`
	}

	refractometerRequest struct {
		OGBrix         float64  `json:"og_brix"`
		FGBrix         *float64 `json:"fg_brix"`
		WortCorrection float64  `json:"wort_correction"`
	}

	forcedCarbonationRequest struct {
		PressureBar  float64 `json:"pressure_bar"`
		TemperatureC float64 `json:"temperature_c"`
		ElevationM   float64 `json:"elevation_m"`
	}

	primingRequest struct {
		TargetVolumes float64 `json:"target_volumes"`
		TemperatureC  float64 `json:"temperature_c"`
		VolumeL       float64 `json:"volume_l"`
		Sugar         string  `json:"sugar"`
	}

	bitternessRequest struct {
		Method           string       `json:"method"`
		WortGravity      float64      `json:"wort_gravity"`
		WortVolumeL      float64      `json:"wort_volume_l"`
		BatchSizeL       float64      `json:"batch_size_l"`
		ElevationM       float64      `json:"elevation_m"`
		HopConcentration bool         `json:"hop_concentration"`
		Hops             []hopRequest `json:"hops"`
	}

	hopRequest struct {
		QuantityG   float64 `json:"quantity_g"`
		AlphaAcids  float64 `json:"alpha_acids"`
		Form        string  `json:"form"`
		Application string  `json:"application"`
		Duration    int     `json:"duration"`
	}

	colorRequest struct {
		BatchSizeL   float64              `json:"batch_size_l"`
		Fermentables []fermentableRequest `json:"fermentables"`
	}

	efficiencyRequest struct {
		MeasuredGravity float64              `json:"measured_gravity"`
		VolumeL         float64              `json:"volume_l"`
		PreBoil         bool                 `json:"pre_boil"`
		Fermentables    []fermentableRequest `json:"fermentables"`
	}

	fermentableRequest struct {
		Category      string  `json:"category"`
		QuantityG     float64 `json:"quantity_g"`
		ColorLovibond float64 `json:"color_lovibond"`
		PPG           float64 `json:"ppg"`
		LateAddition  bool    `json:"late_addition"`
	}
)

func (q alcoholRequest) densities() (og, fg density.Density, err error) {
	switch strings.ToLower(q.GravityUnit) {
	case "", "sg":
		og, fg = density.NewInSG(q.OG), density.NewInSG(q.FG)
	case "brix":
		og, fg = density.NewInBrix(q.OG), density.NewInBrix(q.FG)
	default:
		return og, fg, invalid("gravity_unit must be sg or brix")
	}

	if err = checkGravity("og", og.InSG()); err != nil {
		return og, fg, err
	}

	if og.InSG() <= 1 {
		return og, fg, invalid("og must be above 1")
	}

	if fg.InSG() < 1 || fg.InSG() > og.InSG() {
		return og, fg, invalid("fg must be between 1 and og")
	}

	return og, fg, nil
}

func (q refractometerRequest) validate() error {
	if q.OGBrix <= 0 {
		return invalid("og_brix must be positive")
	}

	if q.FGBrix != nil && *q.FGBrix <= 0 {
		return invalid("fg_brix must be positive")
	}

	if q.WortCorrection < 0 {
		return invalid("wort_correction must be positive")
	}

	return nil
}

func (q refractometerRequest) wortCorrection() float64 {
	if q.WortCorrection == 0 {
		return defaultWortCorrection
	}

	return q.WortCorrection
}

func (q forcedCarbonationRequest) validate() error {
	if q.PressureBar < 0 {
		return invalid("pressure_bar must not be negative")
	}

	return checkElevation(q.ElevationM)
}

func (q primingRequest) validate() error {
	if q.TargetVolumes <= 0 {
		return invalid("target_volumes must be positive")
	}

	return checkPositive("volume_l", q.VolumeL)
}

func (q bitternessRequest) validate() error {
	if err := checkGravity("wort_gravity", q.WortGravity); err != nil {
		return err
	}

	if err := checkPositive("wort_volume_l", q.WortVolumeL); err != nil {
		return err
	}

	if err := checkPositive("batch_size_l", q.BatchSizeL); err != nil {
		return err
	}

	if err := checkElevation(q.ElevationM); err != nil {
		return err
	}

	if len(q.Hops) == 0 {
		return invalid("hops must not be empty")
	}

	for _, h := range q.Hops {
		if err := h.validate(); err != nil {
			return err
		}
	}

	return nil
}

func (q bitternessRequest) request() hop.BitternessRequest {
	return hop.BitternessRequest{
		WortGravity:       density.NewInSG(q.WortGravity),
		WortVolume:        volume.NewInLiter(q.WortVolumeL),
		BatchSize:         volume.NewInLiter(q.BatchSizeL),
		Method:            hop.Method(q.Method),
		ElevationInMeters: q.ElevationM,
		HopConcentration:  q.HopConcentration,
	}
}

func (q bitternessRequest) hops() hop.Hops {
	hops := make(hop.Hops, len(q.Hops))
	for i, h := range q.Hops {
		hops[i] = hop.Hop{
			Quantity:   mass.NewInGram(h.QuantityG),
			AlphaAcids: h.AlphaAcids,
			Form:       hop.Form(h.Form),
			Application: hop.Application{
				Type:     hop.ApplicationType(h.Application),
				Duration: h.Duration,
			},
		}
	}

	return hops
}

func (h hopRequest) validate() error {
	switch {
	case h.QuantityG <= 0:
		return invalid("hops: quantity_g must be positive")
	case h.AlphaAcids <= 0 || h.AlphaAcids > 1:
		return invalid("hops: alpha_acids must be a fraction in (0, 1]")
	case h.Duration < 0:
		return invalid("hops: duration must not be negative")
	case h.Form != string(hop.PelletHopForm) && h.Form != string(hop.WholeHopForm):
		return invalid("hops: form must be pellet or whole")
	case h.Application != string(hop.BoilApplication) && h.Application != string(hop.DryHoppingApplication):
		return invalid("hops: application must be boil or dry_hopping")
	}

	return nil
}

func (q colorRequest) validate() error {
	if err := checkPositive("batch_size_l", q.BatchSizeL); err != nil {
		return err
	}

	return validateFermentables(q.Fermentables, false)
}

func (q efficiencyRequest) validate() error {
	if err := checkGravity("measured_gravity", q.MeasuredGravity); err != nil {
		return err
	}

	if err := checkPositive("volume_l", q.VolumeL); err != nil {
		return err
	}

	return validateFermentables(q.Fermentables, true)
}

func toFermentables(items []fermentableRequest) fermentable.List {
	list := make(fermentable.List, len(items))
	for i, f := range items {
		list[i] = fermentable.Fermentable{
			Category:     fermentable.Category(f.Category),
			Quantity:     mass.NewInGram(f.QuantityG),
			Color:        color.NewInLovibond(f.ColorLovibond),
			PPG:          f.PPG,
			LateAddition: f.LateAddition,
		}
	}

	return list
}

func validateFermentables(items []fermentableRequest, withPoints bool) error {
	if len(items) == 0 {
		return invalid("fermentables must not be empty")
	}

	for _, f := range items {
		switch {
		case f.QuantityG <= 0:
			return invalid("fermentables: quantity_g must be positive")
		case f.ColorLovibond < 0:
			return invalid("fermentables: color_lovibond must not be negative")
		case withPoints && f.PPG <= 0:
			return invalid("fermentables: ppg must be positive")
		case withPoints && !knownCategory(fermentable.Category(f.Category)):
			return invalid("fermentables: unknown category")
		}
	}

	return nil
}

func knownCategory(c fermentable.Category) bool {
	switch c {
	case fermentable.AdjunctCategory, fermentable.DryExtractCategory, fermentable.FruitCategory,
		fermentable.GrainCategory, fermentable.LiquidExtractCategory, fermentable.SugarCategory:
		return true
	default:
		return false
	}
}

func checkGravity(field string, sg float64) error {
	if math.IsNaN(sg) || sg < 1 || sg >= maxGravity {
		return invalid(field + " must be a gravity from 1 up to 1.775")
	}

	return nil
}

func checkPositive(field string, value float64) error {
	if value <= 0 {
		return invalid(field + " must be positive")
	}

	return nil
}

func checkElevation(meters float64) error {
	if meters < 0 || meters > maxElevationMeters {
		return invalid("elevation_m must be between 0 and 9000")
	}

	return nil
}

func invalid(message string) error {
	return fmt.Errorf("%w: %s", handler.ErrInvalidBody, message)
}
