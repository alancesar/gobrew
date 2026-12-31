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

var (
	// overridesHeader is the header of seed/hop_overrides.csv.
	overridesHeader = []string{
		"slug", "alpha_level", "alpha_acid_min", "alpha_acid_max", "beta_acid_min", "beta_acid_max",
	}

	validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type (
	// Override holds grower-verified acid specifications applied on top of
	// hop_pages.csv, keyed by hop slug. Blank/invalid fields preserve the source.
	Override struct {
		AlphaLevel string
		AlphaAcids Range
		BetaAcids  Range
	}
)

// ReadOverrides reads seed/hop_overrides.csv and validates every field.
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
	level, alphaMin, alphaMax, betaMin, betaMax := fields[0], fields[1], fields[2], fields[3], fields[4]

	if !slices.ContainsFunc(fields, func(s string) bool { return s != "" }) {
		return Override{}, errors.New("empty override")
	}

	if level != "" && !slices.Contains(alphaLevels, level) {
		return Override{}, fmt.Errorf("unknown alpha level %q", level)
	}

	alpha, err := parseOptionalRange(alphaMin, alphaMax)
	if err != nil {
		return Override{}, fmt.Errorf("alpha acids: %w", err)
	}

	beta, err := parseOptionalRange(betaMin, betaMax)
	if err != nil {
		return Override{}, fmt.Errorf("beta acids: %w", err)
	}

	return Override{
		AlphaLevel: level,
		AlphaAcids: alpha,
		BetaAcids:  beta,
	}, nil
}

func parseOptionalRange(minText, maxText string) (Range, error) {
	if minText == "" && maxText == "" {
		return Range{}, nil
	}

	if minText == "" || maxText == "" {
		return Range{}, errors.New("both min and max must be set")
	}

	lo, err := strconv.ParseFloat(minText, 64)
	if err != nil || math.IsNaN(lo) || math.IsInf(lo, 0) {
		return Range{}, fmt.Errorf("invalid min %q", minText)
	}

	hi, err := strconv.ParseFloat(maxText, 64)
	if err != nil || math.IsNaN(hi) || math.IsInf(hi, 0) {
		return Range{}, fmt.Errorf("invalid max %q", maxText)
	}

	if lo < 0 || hi > 100 || lo > hi {
		return Range{}, fmt.Errorf("invalid range %s to %s%%", minText, maxText)
	}

	return Range{Valid: true, Min: fraction(lo), Max: fraction(hi)}, nil
}
