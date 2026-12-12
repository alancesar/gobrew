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
)

type (
	alcoholRequest struct {
		OG          float64 `json:"og"`
		FG          float64 `json:"fg"`
		GravityUnit string  `json:"gravity_unit"`
	}

	// The gravity range is 1 up to [maxGravity]; a wort correction of 0 means
	// the default factor.
	refractometerRequest struct {
		OGBrix         float64  `json:"og_brix" validate:"gt=0"`
		FGBrix         *float64 `json:"fg_brix" validate:"omitnil,gt=0"`
		WortCorrection float64  `json:"wort_correction" validate:"gte=0"`
	}

	forcedCarbonationRequest struct {
		PressureBar  float64 `json:"pressure_bar" validate:"gte=0"`
		TemperatureC float64 `json:"temperature_c"`
		ElevationM   float64 `json:"elevation_m" validate:"gte=0,lte=9000"`
	}

	primingRequest struct {
		TargetVolumes float64 `json:"target_volumes" validate:"gt=0"`
		TemperatureC  float64 `json:"temperature_c"`
		VolumeL       float64 `json:"volume_l" validate:"gt=0"`
		Sugar         string  `json:"sugar"`
	}

	bitternessRequest struct {
		Method           string       `json:"method"`
		WortGravity      float64      `json:"wort_gravity" validate:"gte=1,lt=1.775"`
		WortVolumeL      float64      `json:"wort_volume_l" validate:"gt=0"`
		BatchSizeL       float64      `json:"batch_size_l" validate:"gt=0"`
		ElevationM       float64      `json:"elevation_m" validate:"gte=0,lte=9000"`
		HopConcentration bool         `json:"hop_concentration"`
		Hops             []hopRequest `json:"hops" validate:"min=1,dive"`
	}

	hopRequest struct {
		QuantityG   float64 `json:"quantity_g" validate:"gt=0"`
		AlphaAcids  float64 `json:"alpha_acids" validate:"gt=0,lte=1"`
		Form        string  `json:"form" validate:"oneof=pellet whole"`
		Application string  `json:"application" validate:"oneof=boil dry_hopping"`
		Duration    int     `json:"duration" validate:"gte=0"`
	}

	colorRequest struct {
		BatchSizeL   float64              `json:"batch_size_l" validate:"gt=0"`
		Fermentables []fermentableRequest `json:"fermentables" validate:"min=1,dive"`
	}

	efficiencyRequest struct {
		MeasuredGravity float64              `json:"measured_gravity" validate:"gte=1,lt=1.775"`
		VolumeL         float64              `json:"volume_l" validate:"gt=0"`
		PreBoil         bool                 `json:"pre_boil"`
		Fermentables    []fermentableRequest `json:"fermentables" validate:"min=1,dive"`
	}

	fermentableRequest struct {
		Category      string  `json:"category"`
		QuantityG     float64 `json:"quantity_g" validate:"gt=0"`
		ColorLovibond float64 `json:"color_lovibond" validate:"gte=0"`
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

func (q refractometerRequest) wortCorrection() float64 {
	if q.WortCorrection == 0 {
		return defaultWortCorrection
	}

	return q.WortCorrection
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

// checkGrist applies the rules the efficiency calculator adds to the tags of
// its fermentables: a gravity potential and a known category.
func (q efficiencyRequest) checkGrist() error {
	for _, f := range q.Fermentables {
		switch {
		case f.PPG <= 0:
			return invalid("fermentables: ppg must be positive")
		case !knownCategory(fermentable.Category(f.Category)):
			return invalid("fermentables: unknown category")
		}
	}

	return nil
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

func invalid(message string) error {
	return fmt.Errorf("%w: %s", handler.ErrInvalidBody, message)
}
