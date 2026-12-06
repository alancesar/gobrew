package main

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	// productPattern matches a product code: WLP001, 1056, US-05, W-34/70,
	// CL-0010, 71B-1122. It must also contain a digit.
	productPattern     = regexp.MustCompile(`^[A-Z0-9][A-Z0-9/-]*$`)
	temperaturePattern = regexp.MustCompile(`^([0-9.]+)°F - ([0-9.]+)°F$`)
	slugSeparator      = regexp.MustCompile(`[^a-z0-9]+`)

	// laboratories renames the source laboratories: "Lal" is cut short.
	laboratories = map[string]string{
		"Lallemand - Lal": "Lalvin",
	}

	// spacedProducts are product codes with a space, which the first word
	// of the name does not hold.
	spacedProducts = []string{"RC 212"}

	// typos fixes misspelled names.
	typos = strings.NewReplacer(
		"Munuch", "Munich",
		"Noth-Eastern", "North-Eastern", //nolint:misspell // the typo being fixed
		"Lambucus", "Lambicus",
	)

	// types fixes the yeast type of a product.
	types = map[string]string{
		"WLP860": "Lager", // Munich Helles, listed as an ale
	}

	// flocculations maps the source levels to yeast.Flocculation. The
	// in-between levels ("Medium Hig" is cut short) become medium.
	flocculations = map[string]string{
		"":           "",
		"Low":        "low",
		"Medium Low": "medium",
		"Medium":     "medium",
		"Medium Hig": "medium",
		"High":       "high",
		"Very High":  "very high",
	}
)

type (
	// Catalog is the yeast catalog to insert: the laboratories and types,
	// sorted by name, and the yeasts, sorted by slug.
	Catalog struct {
		Laboratories []string
		Types        []string
		Yeasts       []Yeast
		// Duplicates is the number of rows dropped as copies of another.
		Duplicates int
		// Suffixed are the slugs given a numeric suffix, since another
		// yeast had the same laboratory, product and name.
		Suffixed []string
	}

	// Yeast is a catalog entry. Empty strings are NULL.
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
		// source gives a single value.
		Attenuation  float64
		Flocculation string
		Description  string
		BestFor      string
	}

	// Range is a fermentation temperature range in °C; zero when unknown.
	Range struct {
		Valid    bool
		Min, Max float64
	}
)

// newYeast reads the row, fixing the known errors of the source.
func newYeast(row Row) (Yeast, error) {
	lab := row.Laboratory
	if renamed, ok := laboratories[lab]; ok {
		lab = renamed
	}

	name := typos.Replace(row.Name)
	name = strings.TrimPrefix(name, "Array ") // a stray word in two names
	name = strings.TrimPrefix(name, "- ")     // a dash where there is no product code
	product, name := splitProduct(name)

	if lab == "Lalvin" {
		// "Lalvin - K1V-1116": the product is the name.
		name = strings.TrimLeft(strings.TrimPrefix(name, "Lalvin"), " -")
		name = strings.Trim(strings.TrimPrefix(name, product), " ()")

		if name == "" {
			name = product
		}
	}

	kind := row.Type
	if fixed, ok := types[product]; ok {
		kind = fixed
	}

	form := strings.ToLower(row.Form)
	if form != "dry" && form != "liquid" {
		return Yeast{}, fmt.Errorf("unknown form %q", row.Form)
	}

	temperature, err := parseTemperature(row.Temperature)
	if err != nil {
		return Yeast{}, err
	}

	attenuation, err := strconv.ParseFloat(strings.TrimSuffix(row.Attenuation, "%"), 64)
	if err != nil || attenuation <= 0 || attenuation >= 100 {
		return Yeast{}, fmt.Errorf("invalid attenuation %q", row.Attenuation)
	}

	flocculation, ok := flocculations[row.Flocculation]
	if !ok {
		return Yeast{}, fmt.Errorf("unknown flocculation %q", row.Flocculation)
	}

	return Yeast{
		Name:         name,
		Laboratory:   lab,
		Product:      product,
		Type:         kind,
		Form:         form,
		Temperature:  temperature,
		Attenuation:  attenuation / 100,
		Flocculation: flocculation,
		Description:  row.Description,
		BestFor:      row.BestFor,
	}, nil
}

// Build cleans the rows into the catalog: fixes the known errors of the
// source, drops exact duplicates and gives each yeast a unique slug.
func Build(rows []Row) (Catalog, error) {
	var c Catalog

	// seen indexes the yeasts kept by their data without the notes.
	seen := make(map[Yeast]int, len(rows))
	slugs := make(map[string]int, len(rows))
	labs := make(map[string]bool)
	kinds := make(map[string]bool)

	for i, row := range rows {
		y, err := newYeast(row)
		if err != nil {
			return Catalog{}, fmt.Errorf("row %d (%s): %w", i+1, row.Name, err)
		}

		key := y
		key.Description, key.BestFor = "", ""

		if j, ok := seen[key]; ok && mergeNotes(&c.Yeasts[j], y) {
			c.Duplicates++

			continue
		}

		if _, ok := seen[key]; !ok {
			seen[key] = len(c.Yeasts)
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

	c.Laboratories = sortedKeys(labs)
	c.Types = sortedKeys(kinds)
	slices.SortFunc(c.Yeasts, func(a, b Yeast) int { return strings.Compare(a.Slug, b.Slug) })

	return c, nil
}

// mergeNotes reports whether dup is a copy of kept: the same notes, or none
// on either. kept takes the notes of dup when it has none.
func mergeNotes(kept *Yeast, dup Yeast) bool {
	switch {
	case dup.Description == "" && dup.BestFor == "":
		return true
	case kept.Description == "" && kept.BestFor == "":
		kept.Description, kept.BestFor = dup.Description, dup.BestFor

		return true
	}

	return kept.Description == dup.Description && kept.BestFor == dup.BestFor
}

// splitProduct splits the product code from the name: the first word, or the
// last one when the first is not a code. A code repeated at the end is
// dropped.
func splitProduct(name string) (product, rest string) {
	for _, p := range spacedProducts {
		if after, ok := strings.CutPrefix(name, p+" "); ok {
			return p, after
		}
	}

	words := strings.Fields(name)
	if len(words) < 2 {
		return "", name
	}

	if first := words[0]; isProduct(first) {
		words = words[1:]
		if len(words) > 1 && words[len(words)-1] == first {
			words = words[:len(words)-1]
		}

		return first, strings.Join(words, " ")
	}

	// A code at the end has letters too, unlike "Denny's Favorite 50".
	if last := words[len(words)-1]; isProduct(last) && strings.ContainsAny(last, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return last, strings.Join(words[:len(words)-1], " ")
	}

	return "", name
}

func isProduct(word string) bool {
	return productPattern.MatchString(word) && strings.ContainsAny(word, "0123456789")
}

// parseTemperature reads "68°F - 73°F" in °C. A range with equal ends
// ("32°F - 32°F") is a placeholder, read as unknown.
func parseTemperature(s string) (Range, error) {
	m := temperaturePattern.FindStringSubmatch(s)
	if m == nil {
		return Range{}, fmt.Errorf("invalid temperature %q", s)
	}

	low, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return Range{}, fmt.Errorf("invalid temperature %q: %w", s, err)
	}

	high, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		return Range{}, fmt.Errorf("invalid temperature %q: %w", s, err)
	}

	switch {
	case low == high:
		return Range{}, nil
	case low > high:
		return Range{}, fmt.Errorf("reversed temperature %q", s)
	}

	return Range{Valid: true, Min: celsius(low), Max: celsius(high)}, nil
}

// celsius converts °F to °C, rounded to the 0.1 °C the column keeps.
func celsius(f float64) float64 {
	return math.Round((f-32)/1.8*10) / 10
}

// slug joins the laboratory, the product code (unless the name holds it) and
// the name: "white-labs-wlp001-california-ale".
func slug(y Yeast) string {
	parts := []string{y.Laboratory}
	if y.Product != "" && !strings.Contains(y.Name, y.Product) {
		parts = append(parts, y.Product)
	}

	parts = append(parts, y.Name)

	return strings.Trim(slugSeparator.ReplaceAllString(strings.ToLower(strings.Join(parts, " ")), "-"), "-")
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}
