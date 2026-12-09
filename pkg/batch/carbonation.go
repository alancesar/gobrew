package batch

import (
	"errors"
	"slices"

	"gobrew/pkg/measure/mass"
	"gobrew/pkg/measure/pressure"
	"gobrew/pkg/measure/temperature"
	"gobrew/pkg/measure/volume"
	"gobrew/pkg/recipe"
	"gobrew/pkg/recipe/carbonation"
	"gobrew/pkg/recipe/style"
)

const (
	// ForcedCarbonation carbonates beer in a keg under CO₂ head pressure.
	ForcedCarbonation CarbonationMethod = "forced"
	// PrimingCarbonation carbonates beer in bottles by fermenting priming sugar.
	PrimingCarbonation CarbonationMethod = "priming"
)

var (
	carbonationMethods = []CarbonationMethod{ForcedCarbonation, PrimingCarbonation}
)

type (
	// CarbonationMethod is how a batch is carbonated.
	CarbonationMethod string

	// Carbonation records how a batch was carbonated: forced carbonation in a
	// keg or bottle priming. A batch has at most one carbonation record.
	Carbonation struct {
		Method CarbonationMethod
		// Pressure is the regulator gauge pressure, for [ForcedCarbonation]
		// only.
		Pressure *pressure.Pressure
		// Temperature is the beer temperature for [ForcedCarbonation], or the
		// highest fermentation temperature for [PrimingCarbonation] (nil falls
		// back to the highest fermentation measurement in the report).
		Temperature *temperature.Temperature
		// Elevation is the altitude above sea level, in meters, for
		// [ForcedCarbonation] only; nil falls back to the recipe's equipment
		// elevation in the report.
		Elevation *float64
		// TargetVolumes is the target dissolved CO₂, in volumes, for
		// [PrimingCarbonation] only.
		TargetVolumes *float64
		// Sugar is the priming sugar (sucrose or dextrose), for
		// [PrimingCarbonation] only.
		Sugar carbonation.Sugar
		// Volume is the beer volume being primed, for [PrimingCarbonation]
		// only; nil falls back to the fermenter measurement (else the recipe's
		// batch size) in the report.
		Volume *volume.Volume
		// Days is the carbonation or conditioning duration in days; zero means
		// not given.
		Days int
	}

	// CarbonationReport is the carbonation of a batch, derived by [NewReport].
	CarbonationReport struct {
		// StyleTarget is the target carbonation range of the recipe's style,
		// in volumes of CO₂; nil when the recipe has no style or the style
		// defines no range.
		StyleTarget *style.Range[float64]
		// Carbonation is the recorded carbonation step; nil while not recorded.
		Carbonation *Carbonation
		// Volumes is the dissolved CO₂, in volumes: computed from pressure,
		// temperature and elevation for forced carbonation, or TargetVolumes
		// for priming. Nil while no carbonation is recorded.
		Volumes *float64
		// Verdict compares Volumes against StyleTarget; [style.Unknown] when
		// either is missing.
		Verdict style.Verdict
		// Elevation is the elevation used for forced carbonation, in meters
		// (Carbonation.Elevation, else the recipe's equipment elevation); nil
		// for priming or while no carbonation is recorded.
		Elevation *float64
		// Temperature is the temperature used in the calculation: beer
		// temperature for forced carbonation, or the highest fermentation
		// temperature for priming (Carbonation.Temperature, else the highest
		// temperature measured in the fermentation stage; nil when none is
		// available).
		Temperature *temperature.Temperature
		// Volume is the beer volume used for priming (Carbonation.Volume, else
		// the fermenter measurement's volume, else the recipe's batch size);
		// nil for forced carbonation or while no carbonation is recorded.
		Volume *volume.Volume
		// ResidualCO2 is the volumes of CO₂ left by fermentation at
		// Temperature, for priming; nil when Temperature is missing or for
		// forced carbonation.
		ResidualCO2 *float64
		// PrimingSugar is the mass of priming sugar needed to reach Volumes,
		// for priming; nil when Temperature is missing or for forced
		// carbonation.
		PrimingSugar *mass.Mass
	}
)

// newCarbonationReport derives the carbonation of a batch from its log,
// brewing rec.
func newCarbonationReport(rec recipe.Recipe, log Log) CarbonationReport {
	report := CarbonationReport{StyleTarget: rec.Style.Carbonation}
	if log.Carbonation == nil {
		return report
	}

	c := *log.Carbonation
	report.Carbonation = &c

	switch c.Method {
	case ForcedCarbonation:
		return forcedCarbonationReport(report, c, rec)
	case PrimingCarbonation:
		return primingCarbonationReport(report, c, rec, log)
	default:
		return report
	}
}

// Validate returns every problem in the carbonation, joined, each wrapping
// [ErrInvalidLog]. Forced carbonation needs a non-negative pressure and a
// temperature (elevation is optional); priming needs positive target volumes
// and a known priming sugar (temperature and volume are optional). Fields of
// the other method must not be set, and days must not be negative.
func (c Carbonation) Validate() error {
	var errs []error

	invalid := reporter(&errs)

	if !slices.Contains(carbonationMethods, c.Method) {
		invalid("unknown carbonation method %q", c.Method)
	}

	if c.Days < 0 {
		invalid("days must not be negative, got %d", c.Days)
	}

	switch c.Method {
	case ForcedCarbonation:
		c.validateForced(invalid)
	case PrimingCarbonation:
		c.validatePriming(invalid)
	}

	return errors.Join(errs...)
}

// validateForced checks the fields of a forced carbonation record.
func (c Carbonation) validateForced(invalid func(format string, args ...any)) {
	switch {
	case c.Pressure == nil:
		invalid("forced carbonation needs a pressure")
	case !finite(c.Pressure.Amount()) || c.Pressure.Amount() < 0:
		invalid("pressure must not be negative, got %v", *c.Pressure)
	}

	switch {
	case c.Temperature == nil:
		invalid("forced carbonation needs a temperature")
	case !finite(c.Temperature.Amount()):
		invalid("temperature must be a number, got %v", c.Temperature.Amount())
	}

	if c.Elevation != nil && !finite(*c.Elevation) {
		invalid("elevation must be a number, got %v", *c.Elevation)
	}

	if c.TargetVolumes != nil || c.Sugar != (carbonation.Sugar{}) || c.Volume != nil {
		invalid("forced carbonation must not have priming fields")
	}
}

// validatePriming checks the fields of a bottle priming record.
func (c Carbonation) validatePriming(invalid func(format string, args ...any)) {
	switch {
	case c.TargetVolumes == nil:
		invalid("priming needs target volumes of CO₂")
	case !positive(*c.TargetVolumes):
		invalid("target volumes of CO₂ must be positive, got %v", *c.TargetVolumes)
	}

	if c.Sugar != carbonation.Sucrose && c.Sugar != carbonation.Dextrose {
		invalid("unknown priming sugar %q", c.Sugar)
	}

	if c.Temperature != nil && !finite(c.Temperature.Amount()) {
		invalid("temperature must be a number, got %v", c.Temperature.Amount())
	}

	if c.Volume != nil && !positive(c.Volume.Amount()) {
		invalid("volume must be positive, got %v", *c.Volume)
	}

	if c.Pressure != nil || c.Elevation != nil {
		invalid("priming must not have forced carbonation fields")
	}
}

// maxFermentationTemperature returns the highest temperature measured in the
// fermentation stage, or nil when none was recorded.
func (l Log) maxFermentationTemperature() *temperature.Temperature {
	var highest *temperature.Temperature

	for _, m := range l.Measurements {
		if m.Stage != FermentationStage || m.Temperature == nil {
			continue
		}

		if highest == nil || m.Temperature.InCelsius() > highest.InCelsius() {
			t := *m.Temperature
			highest = &t
		}
	}

	return highest
}

// forcedCarbonationReport fills report for forced carbonation in a keg.
func forcedCarbonationReport(report CarbonationReport, c Carbonation, rec recipe.Recipe) CarbonationReport {
	if c.Pressure == nil || c.Temperature == nil {
		return report
	}

	elev := rec.Equipment.ElevationInMeters
	if c.Elevation != nil {
		elev = *c.Elevation
	}

	temp := *c.Temperature
	vols := pressure.VolumesOfCarbonationAtElevation(*c.Pressure, temp, elev)

	report.Elevation = &elev
	report.Temperature = &temp
	report.Volumes = &vols
	report.Verdict = rec.Style.CheckCarbonation(vols)

	return report
}

// primingCarbonationReport fills report for bottle priming.
func primingCarbonationReport(report CarbonationReport, c Carbonation, rec recipe.Recipe, log Log) CarbonationReport {
	if c.TargetVolumes == nil {
		return report
	}

	vols := *c.TargetVolumes
	report.Volumes = &vols
	report.Verdict = rec.Style.CheckCarbonation(vols)

	vol := rec.Equipment.BatchSize
	switch {
	case c.Volume != nil:
		vol = *c.Volume
	case log.volume(FermenterPoint) != nil:
		vol = *log.volume(FermenterPoint)
	}

	report.Volume = &vol

	temp := log.maxFermentationTemperature()
	if c.Temperature != nil {
		t := *c.Temperature
		temp = &t
	}

	if temp == nil {
		return report
	}

	report.Temperature = temp
	residual := carbonation.ResidualCO2(*temp)
	sugar := carbonation.PrimingSugar(vols, *temp, vol, c.Sugar)
	report.ResidualCO2 = &residual
	report.PrimingSugar = &sugar

	return report
}
