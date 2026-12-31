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
	// overridesHeader is the header of seed/fermentable_overrides.csv.
	overridesHeader = []string{"slug", "category", "type", "country", "color", "ppg", "drop"}

	validCountry = regexp.MustCompile(`^[A-Z]{3}$`)
)

type (
	// Override holds manual data fixes applied on top of fermentable_pages.csv,
	// keyed by the derived catalog slug. Blank/nil fields preserve the source.
	// Drop excludes the row from the catalog and cannot be combined with other fields.
	Override struct {
		Category string
		Type     string
		Country  string
		Color    *int
		PPG      *float64
		Drop     bool
	}
)

// ReadOverrides reads seed/fermentable_overrides.csv and validates every field.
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
	category, kind, country, colorText, ppgText, dropText := fields[0], fields[1], fields[2], fields[3], fields[4], fields[5]

	drop, err := parseOptionalDrop(dropText)
	if err != nil {
		return Override{}, err
	}

	hasField := slices.ContainsFunc(fields[:5], func(s string) bool { return s != "" })
	if drop {
		if hasField {
			return Override{}, errors.New("drop cannot be combined with other overrides")
		}

		return Override{Drop: true}, nil
	}

	if !hasField {
		return Override{}, errors.New("empty override")
	}

	if category != "" && !categories[category] {
		return Override{}, fmt.Errorf("unknown category %q", category)
	}

	if kind != "" && !types[kind] {
		return Override{}, fmt.Errorf("unknown type %q", kind)
	}

	if country != "" && !validCountry.MatchString(country) {
		return Override{}, fmt.Errorf("invalid country %q", country)
	}

	color, err := parseOptionalColor(colorText)
	if err != nil {
		return Override{}, err
	}

	ppg, err := parseOptionalPPG(ppgText)
	if err != nil {
		return Override{}, err
	}

	return Override{
		Category: category,
		Type:     kind,
		Country:  country,
		Color:    color,
		PPG:      ppg,
	}, nil
}

func parseOptionalColor(raw string) (*int, error) {
	if raw == "" {
		return nil, nil //nolint:nilnil // blank column preserves source value
	}

	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return nil, fmt.Errorf("invalid color %q", raw)
	}

	return &v, nil
}

func parseOptionalPPG(raw string) (*float64, error) {
	if raw == "" {
		return nil, nil //nolint:nilnil // blank column preserves source value
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return nil, fmt.Errorf("invalid ppg %q", raw)
	}

	if v > sgMin && v < sgMax {
		return nil, fmt.Errorf("ppg %q looks like specific gravity", raw)
	}

	return &v, nil
}

func parseOptionalDrop(raw string) (bool, error) {
	switch raw {
	case "":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("invalid drop %q", raw)
	}
}
