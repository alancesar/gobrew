package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var (
	// types names the yeast types of the page URLs as the site lists them.
	types = map[string]string{
		"ale":            "Ale",
		"lager":          "Lager",
		"wheat":          "Wheat",
		"brett-bacteria": "Brett & Bacteria",
		"wine-cider":     "Wine & Cider",
	}

	// forms maps the forms of the pages to yeast.Form.
	forms = map[string]string{"Dry": "dry", "Liquid": "liquid"}

	// flocculations maps the levels of the pages to yeast.Flocculation.
	flocculations = map[string]string{
		"":            "",
		"Low":         "low",
		"Medium-Low":  "medium low",
		"Medium":      "medium",
		"Medium-High": "medium high",
		"High":        "high",
		"Very High":   "very high",
	}

	// tolerances maps the alcohol tolerance levels of the pages.
	tolerances = map[string]string{
		"": "", "Low": "low", "Medium": "medium", "High": "high", "Very High": "very high",
	}
)

type (
	// Catalog is the yeast catalog to insert: the laboratories and types,
	// sorted by name, and the yeasts, sorted by slug.
	Catalog struct {
		Laboratories []string
		Types        []string
		Yeasts       []Yeast
		// Dropped lists the values left out as invalid, one per value.
		Dropped []string
	}

	// Yeast is a catalog entry. Empty strings and zero numbers are NULL.
	Yeast struct {
		Slug       string
		Name       string
		Laboratory string
		// Product is the code the laboratory sells the yeast as (WLP001).
		Product string
		Type    string
		// Form is dry or liquid, as yeast.Form.
		Form        string
		Temperature Range
		// Attenuation is the apparent attenuation, a decimal fraction. The
		// site gives a single value.
		Attenuation  float64
		Flocculation string
		// Tolerance is the alcohol tolerance level; ToleranceABV the
		// tolerance as a decimal fraction of alcohol by volume.
		Tolerance    string
		ToleranceABV float64
		AltNames     []string
		Description  string
	}

	// Range is a fermentation temperature range in °C; zero when unknown.
	Range struct {
		Valid    bool
		Min, Max float64
	}
)

// newYeast reads the page. It returns the invalid values left out, and an
// error for a value it does not know.
func newYeast(p Page) (Yeast, []string, error) {
	var dropped []string

	kind, ok := types[p.Type]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown type %q", p.Type)
	}

	form, ok := forms[p.Form]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown form %q", p.Form)
	}

	flocculation, ok := flocculations[p.Flocculation]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown flocculation %q", p.Flocculation)
	}

	tolerance, ok := tolerances[p.Tolerance]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown tolerance %q", p.Tolerance)
	}

	temperature, err := parseTemperature(p.TemperatureMin, p.TemperatureMax)
	if err != nil {
		dropped = append(dropped, err.Error())
	}

	attenuation, err := parsePercent(p.Attenuation, 10)
	if err != nil {
		dropped = append(dropped, "attenuation "+err.Error())
	}

	abv, err := parsePercent(p.TolerancePercent, 1)
	if err != nil {
		dropped = append(dropped, "tolerance "+err.Error())
	}

	return Yeast{
		Slug:         p.Slug,
		Name:         p.Name,
		Laboratory:   p.Laboratory,
		Product:      p.Product,
		Type:         kind,
		Form:         form,
		Temperature:  temperature,
		Attenuation:  attenuation,
		Flocculation: flocculation,
		Tolerance:    tolerance,
		ToleranceABV: abv,
		AltNames:     p.AltNames,
		Description:  p.Description,
	}, dropped, nil
}

// Build turns the pages into the catalog. Invalid values are left out and
// listed in Dropped; an unknown value or a slug repeated is an error.
func Build(pages []Page) (Catalog, error) {
	var c Catalog

	slugs := make(map[string]bool, len(pages))
	labs := make(map[string]bool)
	kinds := make(map[string]bool)

	for _, p := range pages {
		if slugs[p.Slug] {
			return Catalog{}, fmt.Errorf("%s: slug repeated", p.Slug)
		}

		slugs[p.Slug] = true

		y, dropped, err := newYeast(p)
		if err != nil {
			return Catalog{}, fmt.Errorf("%s: %w", p.Slug, err)
		}

		for _, d := range dropped {
			c.Dropped = append(c.Dropped, p.Slug+": "+d)
		}

		labs[y.Laboratory] = true
		kinds[y.Type] = true
		c.Yeasts = append(c.Yeasts, y)
	}

	c.Laboratories = sortedKeys(labs)
	c.Types = sortedKeys(kinds)
	slices.SortFunc(c.Yeasts, func(a, b Yeast) int { return strings.Compare(a.Slug, b.Slug) })

	return c, nil
}

// parseTemperature reads the range in °C. A missing end, or a reversed
// range, is unknown.
func parseTemperature(low, high string) (Range, error) {
	if low == "" || high == "" {
		return Range{}, nil
	}

	lo, err := strconv.ParseFloat(low, 64)
	if err != nil {
		return Range{}, fmt.Errorf("temperature %q: %w", low, err)
	}

	hi, err := strconv.ParseFloat(high, 64)
	if err != nil {
		return Range{}, fmt.Errorf("temperature %q: %w", high, err)
	}

	if lo > hi {
		return Range{}, fmt.Errorf("temperature %s to %s °C reversed", low, high)
	}

	return Range{Valid: true, Min: lo, Max: hi}, nil
}

// parsePercent reads a percentage as a decimal fraction, zero when empty. A
// value below minimum or of 100% or more is invalid.
func parsePercent(s string, minimum float64) (float64, error) {
	if s == "" {
		return 0, nil
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q: %w", s, err)
	}

	if v < minimum || v >= 100 {
		return 0, fmt.Errorf("%s%% out of range", s)
	}

	return v / 100, nil
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}
