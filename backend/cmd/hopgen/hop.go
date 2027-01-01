package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	// countries maps the origins of hops.csv to ISO 3166-1 alpha-3.
	countries = map[string]string{
		"ARG": "ARG", "AUS": "AUS", "AUT": "AUT", "BEL": "BEL", "CAN": "CAN", "CHN": "CHN", "CZH": "CZE",
		"DNK": "DNK", "FRA": "FRA", "GBR": "GBR", "GER": "DEU", "JPN": "JPN", "NZL": "NZL", "POL": "POL",
		"RUS": "RUS", "SER": "SRB", "SLO": "SVN", "SWE": "SWE", "UKR": "UKR", "USA": "USA", "ZAF": "ZAF",
	}

	// purposes maps the purposes of the pages to hop purposes.
	purposes = map[string][]string{
		"Aroma":        {"Aroma"},
		"Bittering":    {"Bittering"},
		"Dual Purpose": {"Aroma", "Bittering"},
	}

	// alphaLevels are the alpha levels the pages show.
	alphaLevels = []string{"Low", "Moderate", "High", "Super High"}

	// Categories are the flavor categories of flavors.csv, in the order of
	// the site's flavors page, with the names it gives them.
	Categories = []Category{
		{Slug: "fruity", Name: "Fruity"},
		{Slug: "citrus", Name: "Citrus"},
		{Slug: "tropical", Name: "Tropical"},
		{Slug: "floral", Name: "Floral"},
		{Slug: "earthy-woody", Name: "Earthy & Woody"},
		{Slug: "herbal", Name: "Herbal"},
		{Slug: "spicy", Name: "Spicy"},
		{Slug: "cream-caramel", Name: "Creamy & Caramel"},
		{Slug: "vegetal", Name: "Vegetal"},
		{Slug: "other", Name: "General Descriptors"},
	}
)

type (
	// Catalog is the hop catalog to insert: the flavors, sorted by name, and
	// the hops, sorted by slug.
	Catalog struct {
		Flavors []FlavorRow
		Hops    []Hop
		// Overridden is the number of hops that received a manual override.
		Overridden int
		// SelfLinks lists the substitutes and pairings left out because a
		// page links to itself.
		SelfLinks []string
	}

	// Category is a flavor category: its code in flavors.csv and its name.
	Category struct {
		Slug, Name string
	}

	// Hop is a catalog entry. Empty strings are NULL.
	Hop struct {
		Slug       string
		Name       string
		Country    string
		AlphaLevel string
		AlphaAcids Range
		BetaAcids  Range
		AltNames   []string
		// Purposes are sorted; Flavors, Substitutes and Pairings (slugs) are
		// in the page's order.
		Purposes    []string
		Flavors     []string
		Substitutes []string
		Pairings    []string
		Description string
	}

	// Range is an acid content range as decimal fractions; NULL when not
	// Valid.
	Range struct {
		Valid    bool
		Min, Max float64
	}
)

// newHop makes the hop of a page, applying any override.
func (c *Catalog) newHop(
	p Page, origin Origin, known map[string]string, slugs map[string]bool, ov Override,
) (Hop, error) {
	use, ok := purposes[p.Purpose]
	if !ok {
		return Hop{}, fmt.Errorf("unknown purpose %q", p.Purpose)
	}

	alphaLevel := p.AlphaLevel
	if ov.AlphaLevel != "" {
		alphaLevel = ov.AlphaLevel
	}

	if alphaLevel != "" && !slices.Contains(alphaLevels, alphaLevel) {
		return Hop{}, fmt.Errorf("unknown alpha level %q", alphaLevel)
	}

	alpha, err := p.AlphaAcids.Range()
	if err != nil {
		return Hop{}, fmt.Errorf("alpha acids: %w", err)
	}

	if ov.AlphaAcids.Valid {
		alpha = ov.AlphaAcids
		if alphaLevel == "" {
			return Hop{}, errors.New("alpha acids override requires alpha_level")
		}
	}

	beta, err := p.BetaAcids.Range()
	if err != nil {
		return Hop{}, fmt.Errorf("beta acids: %w", err)
	}

	if ov.BetaAcids.Valid {
		beta = ov.BetaAcids
	}

	country, err := firstCountry(origin[p.Name])
	if err != nil {
		return Hop{}, err
	}

	h := Hop{
		Slug: p.Slug, Name: p.Name, Country: country, AlphaLevel: alphaLevel, AlphaAcids: alpha,
		BetaAcids: beta, AltNames: p.AltNames, Purposes: use, Description: p.Description,
	}

	for _, f := range p.Flavors {
		name, ok := known[strings.ToLower(f)]
		if !ok {
			return Hop{}, fmt.Errorf("flavor %q is not in flavors.csv", f)
		}

		h.Flavors = appendNew(h.Flavors, name)
	}

	if h.Substitutes, err = c.linked(p.Slug, "substitute", p.Substitutes, slugs); err != nil {
		return Hop{}, err
	}

	if h.Pairings, err = c.linked(p.Slug, "pairing", p.Pairings, slugs); err != nil {
		return Hop{}, err
	}

	return h, nil
}

// linked checks that the linked slugs have a page, leaving out a link to
// the page itself.
func (c *Catalog) linked(slug, kind string, links []string, slugs map[string]bool) ([]string, error) {
	var out []string

	for _, l := range links {
		switch {
		case l == slug:
			c.SelfLinks = append(c.SelfLinks, slug+" "+kind)
		case !slugs[l]:
			return nil, fmt.Errorf("%s %s has no page", kind, l)
		default:
			out = appendNew(out, l)
		}
	}

	return out, nil
}

// Build makes the catalog of the pages, with the country of hops.csv,
// the flavors of flavors.csv, and any grower acid overrides. A page that links
// to no saved page, names a flavor flavors.csv lacks, or an override matching
// no page is an error.
func Build(pages []Page, origin Origin, flavors []FlavorRow, overrides map[string]Override) (Catalog, error) {
	c := Catalog{Flavors: slices.Clone(flavors)}
	slices.SortFunc(c.Flavors, func(a, b FlavorRow) int { return strings.Compare(a.Name, b.Name) })

	known, err := flavorNames(flavors)
	if err != nil {
		return Catalog{}, err
	}

	slugs := make(map[string]bool, len(pages))
	for _, p := range pages {
		if slugs[p.Slug] {
			return Catalog{}, fmt.Errorf("two pages for %s", p.Slug)
		}

		slugs[p.Slug] = true
	}

	used := make(map[string]bool, len(overrides))

	for _, p := range pages {
		ov, hasOv := overrides[p.Slug]
		if hasOv {
			used[p.Slug] = true
			c.Overridden++
		}

		h, err := c.newHop(p, origin, known, slugs, ov)
		if err != nil {
			return Catalog{}, fmt.Errorf("%s: %w", p.Slug, err)
		}

		c.Hops = append(c.Hops, h)
	}

	if err := checkUnmatchedOverrides(overrides, used); err != nil {
		return Catalog{}, err
	}

	slices.SortFunc(c.Hops, func(a, b Hop) int { return strings.Compare(a.Slug, b.Slug) })

	return c, nil
}

func checkUnmatchedOverrides(overrides map[string]Override, used map[string]bool) error {
	var unmatched []string
	for slug := range overrides {
		if !used[slug] {
			unmatched = append(unmatched, slug)
		}
	}

	if len(unmatched) == 0 {
		return nil
	}

	slices.Sort(unmatched)

	errs := make([]error, len(unmatched))
	for i, slug := range unmatched {
		errs[i] = fmt.Errorf("override %s matches no hop", slug)
	}

	return errors.Join(errs...)
}

// flavorNames maps the flavors, lowercased, to their names, checking
// their categories.
func flavorNames(flavors []FlavorRow) (map[string]string, error) {
	categories := make(map[string]bool, len(Categories))
	for _, c := range Categories {
		categories[c.Slug] = true
	}

	names := make(map[string]string, len(flavors))

	for _, f := range flavors {
		if !categories[f.Category] {
			return nil, fmt.Errorf("flavor %s: unknown category %q", f.Name, f.Category)
		}

		if _, dup := names[strings.ToLower(f.Name)]; dup {
			return nil, fmt.Errorf("flavor %s listed twice", f.Name)
		}

		names[strings.ToLower(f.Name)] = f.Name
	}

	return names, nil
}

// firstCountry returns the first origin as ISO 3166-1 alpha-3.
func firstCountry(origin []string) (string, error) {
	if len(origin) == 0 {
		return "", nil
	}

	c, ok := countries[origin[0]]
	if !ok {
		return "", fmt.Errorf("unknown origin %q", origin[0])
	}

	return c, nil
}

func appendNew(values []string, v string) []string {
	if slices.Contains(values, v) {
		return values
	}

	return append(values, v)
}
