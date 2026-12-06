package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	slugSeparator = regexp.MustCompile(`[^a-z0-9]+`)

	// types names the yeast types of yeasts.csv as the site lists them.
	types = map[string]string{
		"ale":            "Ale",
		"lager":          "Lager",
		"wheat":          "Wheat",
		"brett-bacteria": "Brett & Bacteria",
		"wine-cider":     "Wine & Cider",
	}

	// flocculations maps the levels of yeasts.csv to yeast.Flocculation.
	flocculations = map[string]string{
		"":            "",
		"low":         "low",
		"medium-low":  "medium low",
		"medium":      "medium",
		"medium-high": "medium high",
		"high":        "high",
		"very-high":   "very high",
	}

	// tolerances are the alcohol tolerance levels.
	tolerances = map[string]bool{"": true, "low": true, "medium": true, "high": true, "very-high": true}
)

type (
	// Catalog is the yeast catalog to insert: the laboratories and types,
	// sorted by name, and the yeasts, sorted by slug.
	Catalog struct {
		Laboratories []string
		Types        []string
		Yeasts       []Yeast
		// Suffixed are the slugs given a numeric suffix, since another
		// yeast had the same laboratory, product and name.
		Suffixed []string
		// Dropped lists the values left out as invalid, one per value.
		Dropped []string
		// Unmatched are the BrewUnited notes no yeast took.
		Unmatched []Note
	}

	// Yeast is a catalog entry. Empty strings and zero numbers are NULL.
	Yeast struct {
		Slug       string
		Name       string
		Laboratory string
		// Brand is the range of the laboratory (LalBrew, Safale).
		Brand string
		// Product is the code the laboratory sells the yeast as (WLP001).
		Product string
		Type    string
		// Form is dry or liquid, as yeast.Form.
		Form        string
		Temperature Range
		// Attenuation is the apparent attenuation, a decimal fraction. The
		// source gives a single value.
		Attenuation  float64
		Flocculation string
		// Tolerance is the alcohol tolerance level; ToleranceABV the
		// tolerance as a decimal fraction of alcohol by volume.
		Tolerance    string
		ToleranceABV float64
		Description  string
		BestFor      string
	}

	// Range is a fermentation temperature range in °C; zero when unknown.
	Range struct {
		Valid    bool
		Min, Max float64
	}
)

// newYeast reads the row. It returns the invalid values left out, and an
// error for a value it does not know.
func newYeast(row CSVRow) (Yeast, []string, error) {
	var dropped []string

	kind, ok := types[row.Type]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown type %q", row.Type)
	}

	if row.Form != "dry" && row.Form != "liquid" {
		return Yeast{}, nil, fmt.Errorf("unknown form %q", row.Form)
	}

	flocculation, ok := flocculations[row.Flocculation]
	if !ok {
		return Yeast{}, nil, fmt.Errorf("unknown flocculation %q", row.Flocculation)
	}

	if !tolerances[row.Tolerance] {
		return Yeast{}, nil, fmt.Errorf("unknown tolerance %q", row.Tolerance)
	}

	temperature, err := parseTemperature(row.MinTemperature, row.MaxTemperature)
	if err != nil {
		dropped = append(dropped, err.Error())
	}

	attenuation, err := parsePercent(row.Attenuation, 10)
	if err != nil {
		dropped = append(dropped, "attenuation "+err.Error())
	}

	tolerance, err := parsePercent(row.TolerancePercent, 1)
	if err != nil {
		dropped = append(dropped, "tolerance "+err.Error())
	}

	return Yeast{
		Name:         row.Name,
		Laboratory:   row.Laboratory,
		Brand:        row.Brand,
		Product:      row.Product,
		Type:         kind,
		Form:         row.Form,
		Temperature:  temperature,
		Attenuation:  attenuation,
		Flocculation: flocculation,
		Tolerance:    strings.ReplaceAll(row.Tolerance, "-", " "),
		ToleranceABV: tolerance,
	}, dropped, nil
}

// Build turns the rows of yeasts.csv into the catalog, with the description
// of the BrewUnited note of the same laboratory and product code, or name.
// Invalid values are left out and listed in Dropped.
func Build(rows []CSVRow, notes []Note) (Catalog, error) {
	var c Catalog

	slugs := make(map[string]int, len(rows))
	labs := make(map[string]bool)
	kinds := make(map[string]bool)

	for i, row := range rows {
		y, dropped, err := newYeast(row)
		if err != nil {
			return Catalog{}, fmt.Errorf("row %d (%s): %w", i+2, row.Name, err)
		}

		for _, d := range dropped {
			c.Dropped = append(c.Dropped, fmt.Sprintf("%s %s %s: %s", row.Laboratory, row.Product, row.Name, d))
		}

		base := slug(y)
		slugs[base]++
		y.Slug = base

		if n := slugs[base]; n > 1 {
			y.Slug = base + "-" + strconv.Itoa(n)
			c.Suffixed = append(c.Suffixed, y.Slug)
		}

		labs[y.Laboratory] = true
		kinds[y.Type] = true
		c.Yeasts = append(c.Yeasts, y)
	}

	c.Unmatched = addNotes(c.Yeasts, rows, notes)
	c.Laboratories = sortedKeys(labs)
	c.Types = sortedKeys(kinds)
	slices.SortFunc(c.Yeasts, func(a, b Yeast) int { return strings.Compare(a.Slug, b.Slug) })

	return c, nil
}

// addNotes gives each yeast the description of the first note that matches
// its laboratory and product code, or else its name or an alternative name.
// A key shared by several yeasts matches none. It returns the notes no yeast
// took.
func addNotes(yeasts []Yeast, rows []CSVRow, notes []Note) []Note {
	index := make(map[string][]int)

	for i, row := range rows {
		keys := []string{
			productKey(row.Laboratory, row.Product),
			productKey(row.Laboratory, row.AltProduct),
			nameKey(row.Laboratory, row.Name),
			nameKey(row.Laboratory, strings.TrimSpace(strings.TrimPrefix(row.Name, row.Brand))),
		}
		for _, n := range row.AltNames {
			keys = append(keys, nameKey(row.Laboratory, n))
		}

		// A code in the name: "Lalvin ICV D47".
		for w := range strings.FieldsSeq(row.Name) {
			if isProduct(w) {
				keys = append(keys, productKey(row.Laboratory, w))
			}
		}

		for _, k := range uniq(keys) {
			index[k] = append(index[k], i)
		}
	}

	var unmatched []Note

	for _, n := range notes {
		if n.Description == "" && n.BestFor == "" {
			continue
		}

		i, ok := lookup(index, productKey(n.Laboratory, n.Product))
		if !ok {
			i, ok = lookup(index, nameKey(n.Laboratory, n.Name))
		}

		if !ok {
			unmatched = append(unmatched, n)

			continue
		}

		if y := &yeasts[i]; y.Description == "" && y.BestFor == "" {
			y.Description, y.BestFor = n.Description, n.BestFor
		}
	}

	return unmatched
}

// lookup returns the only yeast with the key.
func lookup(index map[string][]int, key string) (int, bool) {
	if key == "" || len(index[key]) != 1 {
		return 0, false
	}

	return index[key][0], true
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
		return Range{}, fmt.Errorf("temperature %s–%s °C reversed", low, high)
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

// slug joins the laboratory, the product code (unless the name holds it) and
// the name: "white-labs-wlp001-california-ale".
func slug(y Yeast) string {
	parts := []string{y.Laboratory}
	if y.Product != "" && !strings.Contains(y.Name, y.Product) {
		parts = append(parts, y.Product)
	}

	parts = append(parts, y.Name)

	s := accents.Replace(strings.ToLower(strings.Join(parts, " ")))

	return strings.Trim(slugSeparator.ReplaceAllString(s, "-"), "-")
}

func uniq(keys []string) []string {
	seen := make(map[string]bool, len(keys))

	var out []string

	for _, k := range keys {
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}

	return out
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}
