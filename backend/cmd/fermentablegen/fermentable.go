package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	// sgMin and sgMax delimit specific gravity values accidentally entered in the
	// PPG column (1.032, 1.037), distinct from low-PPG fruits like Tomato (1.25).
	sgMin = 1.0
	sgMax = 1.2
)

var (
	// countries maps the country names on Brewer's Friend to ISO 3166-1 alpha-3.
	countries = map[string]string{
		"":               "",
		"Argentina":      "ARG",
		"Australia":      "AUS",
		"Belgium":        "BEL",
		"Brazil":         "BRA",
		"Canada":         "CAN",
		"Chile":          "CHL",
		"Finland":        "FIN",
		"France":         "FRA",
		"Germany":        "DEU",
		"Ireland":        "IRL",
		"Netherlands":    "NLD",
		"New Zealand":    "NZL",
		"Spain":          "ESP",
		"United Kingdom": "GBR",
		"United States":  "USA",
	}

	categories = map[string]bool{
		"Adjunct":        true,
		"Dry Extract":    true,
		"Fruit":          true,
		"Grain":          true,
		"Liquid Extract": true,
		"Sugar":          true,
	}

	types = map[string]bool{
		"Acidulated malt":  true,
		"Base malt":        true,
		"Crystal malt":     true,
		"Extract":          true,
		"Fruit":            true,
		"Gluten-free malt": true,
		"Honey":            true,
		"Juice":            true,
		"Other":            true,
		"Puree":            true,
		"Raw":              true,
		"Roasted malt":     true,
		"Smoked malt":      true,
		"Specialty malt":   true,
		"Sugar":            true,
	}

	// slugOverrides disambiguates source rows whose raw slug would collide with
	// a transliterated accented slug. Castle Malting's miscategorized Fruit
	// duplicate keeps a -0 suffix so the real Grain entry owns the canonical slug.
	slugOverrides = map[string]string{
		"castle-malting-chateau-cara-gold": "castle-malting-chateau-cara-gold-0",
	}

	// accentedRunes maps accented Latin letters to their ASCII equivalents.
	// Non-letter symbols such as °, º, ®, ’, and – are intentionally omitted.
	accentedRunes = map[rune]string{
		'À': "a", 'Á': "a", 'Â': "a", 'Ã': "a", 'Ä': "a", 'Å': "a", 'Æ': "ae",
		'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae",
		'Ç': "c", 'ç': "c",
		'È': "e", 'É': "e", 'Ê': "e", 'Ë': "e",
		'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
		'Ì': "i", 'Í': "i", 'Î': "i", 'Ï': "i",
		'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
		'Ñ': "n", 'ñ': "n",
		'Ò': "o", 'Ó': "o", 'Ô': "o", 'Õ': "o", 'Ö': "o", 'Ø': "o", 'Œ': "oe",
		'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o", 'œ': "oe",
		'ß': "ss",
		'Ù': "u", 'Ú': "u", 'Û': "u", 'Ü': "u",
		'ù': "u", 'ú': "u", 'û': "u", 'ü': "u",
		'Ý': "y", 'ý': "y", 'ÿ': "y",
	}

	nonSlug   = regexp.MustCompile(`[^a-z0-9]+`)
	validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type (
	// Catalog is the fermentable catalog to insert, sorted by slug.
	Catalog struct {
		Fermentables []Fermentable
		// Dropped lists the rows left out as invalid or dropped by override, one per row.
		Dropped []string
	}

	// Fermentable is a catalog entry. An empty Country is NULL.
	Fermentable struct {
		Slug     string
		Name     string
		Category string
		Type     string
		Country  string
		Color    int
		PPG      float64
	}
)

func newFermentable(slug string, p Page, ov Override) (Fermentable, string, error) {
	if p.Name == "" {
		return Fermentable{}, "", errors.New("empty name")
	}

	country, ok := countries[p.Country]
	if !ok {
		return Fermentable{}, "", fmt.Errorf("unknown country %q", p.Country)
	}

	if ov.Country != "" {
		country = ov.Country
	}

	category := firstNonEmpty(ov.Category, p.Category)
	if !categories[category] {
		return Fermentable{}, "", fmt.Errorf("unknown category %q", category)
	}

	kind := firstNonEmpty(ov.Type, p.Type)
	if !types[kind] {
		return Fermentable{}, "", fmt.Errorf("unknown type %q", kind)
	}

	color, err := resolveColor(p.Color, ov.Color)
	if err != nil {
		return Fermentable{}, "", err
	}

	ppg, err := resolvePPG(p.PPG, ov.PPG)
	if err != nil {
		return Fermentable{}, "", err
	}

	if ppg > sgMin && ppg < sgMax {
		return Fermentable{Slug: slug}, fmt.Sprintf("ppg %s looks like specific gravity", p.PPG), nil
	}

	return Fermentable{
		Slug:     slug,
		Name:     p.Name,
		Category: category,
		Type:     kind,
		Country:  country,
		Color:    color,
		PPG:      math.Round(ppg*100) / 100,
	}, "", nil
}

// Build turns the extracted pages into the catalog, applying any manual
// overrides keyed by derived slug. Rows dropped by override or with an
// un-overridden SG-like PPG are left out and listed in Dropped; unknown
// countries, categories, types, invalid numbers, repeated slugs, or overrides
// that match no page are errors.
func Build(pages []Page, overrides map[string]Override) (Catalog, error) {
	var c Catalog

	slugs := make(map[string]bool, len(pages))
	used := make(map[string]bool, len(overrides))

	for _, p := range pages {
		slug, err := deriveSlug(p.Slug, p.Name)
		if err != nil {
			return Catalog{}, fmt.Errorf("%s: %w", p.Slug, err)
		}

		if slugs[slug] {
			return Catalog{}, fmt.Errorf("%s: slug repeated", slug)
		}

		slugs[slug] = true

		ov, hasOv := overrides[slug]
		if hasOv {
			used[slug] = true
		}

		if ov.Drop {
			c.Dropped = append(c.Dropped, slug+": dropped by override")
			continue
		}

		f, dropReason, err := newFermentable(slug, p, ov)
		if err != nil {
			return Catalog{}, fmt.Errorf("%s: %w", p.Slug, err)
		}

		if dropReason != "" {
			c.Dropped = append(c.Dropped, f.Slug+": "+dropReason)
			continue
		}

		c.Fermentables = append(c.Fermentables, f)
	}

	var unmatched []string
	for slug := range overrides {
		if !used[slug] {
			unmatched = append(unmatched, slug)
		}
	}

	if len(unmatched) > 0 {
		slices.Sort(unmatched)

		errs := make([]error, len(unmatched))
		for i, slug := range unmatched {
			errs[i] = fmt.Errorf("override %s matches no fermentable", slug)
		}

		return Catalog{}, errors.Join(errs...)
	}

	slices.SortFunc(c.Fermentables, func(a, b Fermentable) int { return strings.Compare(a.Slug, b.Slug) })

	return c, nil
}

func firstNonEmpty(primary, fallback string) string {
	if primary != "" {
		return primary
	}

	return fallback
}

func resolveColor(raw string, override *int) (int, error) {
	if override != nil {
		if *override < 0 {
			return 0, fmt.Errorf("invalid color %d", *override)
		}

		return *override, nil
	}

	color, err := strconv.Atoi(raw)
	if err != nil || color < 0 {
		return 0, fmt.Errorf("invalid color %q", raw)
	}

	return color, nil
}

func resolvePPG(raw string, override *float64) (float64, error) {
	if override != nil {
		if *override < 0 {
			return 0, fmt.Errorf("invalid ppg %g", *override)
		}

		return *override, nil
	}

	ppg, err := strconv.ParseFloat(raw, 64)
	if err != nil || ppg < 0 {
		return 0, fmt.Errorf("invalid ppg %q", raw)
	}

	return ppg, nil
}

func deriveSlug(rawSlug, name string) (string, error) {
	if fixed, ok := slugOverrides[rawSlug]; ok {
		return cleanSlug(fixed)
	}

	slug, err := cleanSlug(rawSlug)
	if err != nil {
		return "", err
	}

	if !hasAccentedRune(name) {
		return slug, nil
	}

	nameSlug, err := cleanSlug(replaceAccents(name, func(ascii string) string { return ascii }))
	if err != nil {
		return "", err
	}

	for _, mode := range []string{"-", ""} {
		mangled, err := cleanSlug(replaceAccents(name, func(string) string { return mode }))
		if err != nil {
			continue
		}

		if prefix, ok := strings.CutSuffix(slug, "-"+mangled); ok {
			return prefix + "-" + nameSlug, nil
		}
	}

	return nameSlug, nil
}

func cleanSlug(raw string) (string, error) {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(raw), "-"), "-")
	if !validSlug.MatchString(slug) {
		return "", fmt.Errorf("invalid slug %q", raw)
	}

	return slug, nil
}

func hasAccentedRune(s string) bool {
	for _, r := range s {
		if _, ok := accentedRunes[r]; ok {
			return true
		}
	}

	return false
}

func replaceAccents(s string, replacement func(ascii string) string) string {
	var sb strings.Builder
	sb.Grow(len(s))

	for _, r := range s {
		if ascii, ok := accentedRunes[r]; ok {
			sb.WriteString(replacement(ascii))
		} else {
			sb.WriteRune(r)
		}
	}

	return sb.String()
}
