package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	clearSentinel = "NULL"
	maxTempC      = 60
)

var (
	// overridesHeader is the header of seed/yeast_overrides.csv.
	overridesHeader = []string{
		"slug", "form", "temperature_min_c", "temperature_max_c",
		"attenuation_min", "attenuation_max", "flocculation",
		"alcohol_tolerance", "alcohol_tolerance_abv",
	}

	validForms = []string{"dry", "liquid"}

	validFlocculations = []string{"low", "medium low", "medium", "medium high", "high", "very high"}

	validTolerances = []string{"low", "medium", "high", "very high"}

	validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type (
	// Override holds laboratory-verified specifications applied on top of
	// yeast_pages.csv, keyed by yeast slug. Empty fields preserve the source.
	// ClearAttenuation explicitly sets attenuation to NULL.
	Override struct {
		Form             string
		Temperature      Range
		Attenuation      Range
		ClearAttenuation bool
		Flocculation     string
		Tolerance        string
		ToleranceABV     float64
	}
)

// ReadOverrides reads seed/yeast_overrides.csv and validates every field.
func ReadOverrides(r io.Reader) (map[string]Override, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(overridesHeader)

	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("overrides: %w", err)
	}

	if len(records) == 0 || !slices.Equal(records[0], overridesHeader) {
		return nil, fmt.Errorf("overrides: header must be %s", strings.Join(overridesHeader, ","))
	}

	out := make(map[string]Override, len(records)-1)
	for _, rec := range records[1:] {
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}

		slug := rec[0]
		if !validSlug.MatchString(slug) {
			return nil, fmt.Errorf("overrides: invalid slug %q", slug)
		}

		if _, dup := out[slug]; dup {
			return nil, fmt.Errorf("overrides: %s appears twice", slug)
		}

		ov, err := parseOverride(rec[1:])
		if err != nil {
			return nil, fmt.Errorf("overrides: %s: %w", slug, err)
		}

		out[slug] = ov
	}

	return out, nil
}

func parseOverride(fields []string) (Override, error) {
	form, tempMin, tempMax, attMin, attMax, floc, tol, abvText :=
		fields[0], fields[1], fields[2], fields[3], fields[4], fields[5], fields[6], fields[7]

	if !slices.ContainsFunc(fields, func(s string) bool { return s != "" }) {
		return Override{}, errors.New("empty override")
	}

	if form != "" && !slices.Contains(validForms, form) {
		return Override{}, fmt.Errorf("unknown form %q", form)
	}

	if floc != "" && !slices.Contains(validFlocculations, floc) {
		return Override{}, fmt.Errorf("unknown flocculation %q", floc)
	}

	if tol != "" && !slices.Contains(validTolerances, tol) {
		return Override{}, fmt.Errorf("unknown alcohol_tolerance %q", tol)
	}

	if tol != "" && abvText != "" {
		return Override{}, errors.New("cannot set both alcohol_tolerance and alcohol_tolerance_abv")
	}

	temp, err := parseOptionalTemperature(tempMin, tempMax)
	if err != nil {
		return Override{}, fmt.Errorf("temperature: %w", err)
	}

	att, clearAtt, err := parseOptionalAttenuation(attMin, attMax)
	if err != nil {
		return Override{}, fmt.Errorf("attenuation: %w", err)
	}

	abv, err := parseOptionalABV(abvText)
	if err != nil {
		return Override{}, fmt.Errorf("alcohol_tolerance_abv: %w", err)
	}

	return Override{
		Form:             form,
		Temperature:      temp,
		Attenuation:      att,
		ClearAttenuation: clearAtt,
		Flocculation:     floc,
		Tolerance:        tol,
		ToleranceABV:     abv,
	}, nil
}

func parseOptionalTemperature(minText, maxText string) (Range, error) {
	if minText == "" && maxText == "" {
		return Range{}, nil
	}

	lo, hi, err := parseBoundPair(minText, maxText)
	if err != nil {
		return Range{}, err
	}

	if lo < 0 || hi > maxTempC || lo > hi {
		return Range{}, fmt.Errorf("invalid range %s to %s °C", minText, maxText)
	}

	return Range{Valid: true, Min: roundTenth(lo), Max: roundTenth(hi)}, nil
}

func parseOptionalAttenuation(minText, maxText string) (Range, bool, error) {
	if minText == "" && maxText == "" {
		return Range{}, false, nil
	}

	if minText == clearSentinel && maxText == clearSentinel {
		return Range{}, true, nil
	}

	if minText == clearSentinel || maxText == clearSentinel {
		return Range{}, false, errors.New("both min and max must be NULL to clear")
	}

	lo, hi, err := parseBoundPair(minText, maxText)
	if err != nil {
		return Range{}, false, err
	}

	if lo <= 0 || hi >= 100 || lo > hi {
		return Range{}, false, fmt.Errorf("invalid range %s to %s%%", minText, maxText)
	}

	minFrac, maxFrac := fraction(lo), fraction(hi)
	if minFrac <= 0 || maxFrac >= 1 || minFrac > maxFrac {
		return Range{}, false, fmt.Errorf("rounded range %s to %s%% out of bounds", minText, maxText)
	}

	return Range{Valid: true, Min: minFrac, Max: maxFrac}, false, nil
}

func parseBoundPair(minText, maxText string) (float64, float64, error) {
	if minText == "" || maxText == "" {
		return 0, 0, errors.New("both min and max must be set")
	}

	lo, err := parseFiniteFloat(minText)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid min %q", minText)
	}

	hi, err := parseFiniteFloat(maxText)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid max %q", maxText)
	}

	return lo, hi, nil
}

func parseFiniteFloat(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errors.New("not a finite number")
	}

	return v, nil
}

func parseOptionalABV(text string) (float64, error) {
	if text == "" {
		return 0, nil
	}

	v, err := parseFiniteFloat(text)
	if err != nil {
		return 0, fmt.Errorf("invalid value %q", text)
	}

	if v <= 0 || v >= 100 {
		return 0, fmt.Errorf("%s%% out of range", text)
	}

	abv := fraction(v)
	if abv <= 0 || abv >= 1 {
		return 0, fmt.Errorf("rounded %s%% out of bounds", text)
	}

	return abv, nil
}

// fraction turns a percentage into a decimal fraction rounded to three decimals
// (matching NUMERIC(4,3)), normalizing negative zero to zero.
func fraction(pct float64) float64 {
	v := math.Round(pct*10) / 1000
	if v == 0 {
		return 0
	}

	return v
}

// roundTenth rounds a temperature in °C to one decimal place (matching
// NUMERIC(4,1)), normalizing negative zero to zero.
func roundTenth(v float64) float64 {
	r := math.Round(v*10) / 10
	if r == 0 {
		return 0
	}

	return r
}
