package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var (
	slugSeparator = regexp.MustCompile(`[^a-z0-9]+`)
	nonAlnum      = regexp.MustCompile(`[^a-z0-9]+`)
	qualifier     = regexp.MustCompile(`\s*\([^)]*\)$`)

	// accents spells letters without their accents.
	accents = strings.NewReplacer(
		"ä", "a", "à", "a", "á", "a", "å", "a", "ą", "a", "é", "e", "è", "e", "ę", "e", "ö", "o",
		"ó", "o", "ü", "u", "ú", "u", "ž", "z", "ż", "z", "č", "c", "š", "s", "ł", "l", "ß", "ss",
	)

	// marks are left out of the names compared: trademarks and apostrophes.
	marks = strings.NewReplacer("™", "", "®", "", "'", "", "’", "")

	// countries maps the origins of hops.csv to ISO 3166-1 alpha-3.
	countries = map[string]string{
		"ARG": "ARG", "AUS": "AUS", "AUT": "AUT", "BEL": "BEL", "CAN": "CAN", "CHN": "CHN", "CZH": "CZE",
		"DNK": "DNK", "FRA": "FRA", "RUS": "RUS",
		"GBR": "GBR", "GER": "DEU", "JPN": "JPN", "NZL": "NZL", "POL": "POL", "SER": "SRB",
		"SLO": "SVN", "SWE": "SWE", "UKR": "UKR", "USA": "USA", "ZAF": "ZAF",
	}

	// purposes maps the uses of hops.csv to hop purposes.
	purposes = map[string][]string{
		"":             nil,
		"aroma":        {"Aroma"},
		"bittering":    {"Bittering"},
		"dual-purpose": {"Aroma", "Bittering"},
	}

	// aliases are the hops.csv names that the matching by name misses,
	// with the slug of the catalog hop they are.
	aliases = map[string]string{
		"amarillo":               "amarillo-vgxp01",
		"hallertauer mittelfruh": "hallertau",
		"lublin":                 "lubelska",
	}

	// defaults are the variants that a name shared by several takes when
	// no country tells them apart: the original variety, or the one
	// hops.csv describes.
	defaults = map[string]string{
		"cascade":         "cascade-us",
		"cluster":         "cluster-us",
		"golding":         "golding-us",
		"northern brewer": "northern-brewer-uk",
	}

	// Characteristics is the controlled vocabulary of hop_characteristic.
	Characteristics = []string{
		"Berry", "Citrus", "Clean", "Continental", "Earthy", "English", "Floral", "Fruity",
		"Grapefruit", "Grassy", "Herbal", "Lemon", "Lime", "Melon", "Mint", "Neutral", "Noble",
		"Orange", "Pepper", "Pine", "Resinous", "Spicy", "Stone Fruit", "Sweet", "Tea",
		"Tropical Fruit", "White Wine", "Woody",
	}

	// aromas maps the aroma terms of hops.csv, lowercased, to
	// Characteristics. Terms that only qualify the aroma (fresh, mild,
	// pleasant) are left out.
	aromas = invert(map[string][]string{
		"Berry": {
			"berry", "berries", "strawberry", "raspberry", "blackberry", "blueberry", "currant",
			"black currant", "red currant", "white currant", "cassis", "loganberry", "boysenberry",
			"elderberry", "red berries",
		},
		"Citrus":     {"citrus", "zesty", "zest", "tangy", "bergamot", "yuzu", "kumquat"},
		"Clean":      {"clean", "crisp"},
		"Earthy":     {"earthy", "musty"},
		"Floral":     {"floral", "rose", "lavender", "geranium", "jasmine", "lilac", "magnolia", "elderflower", "chamomile", "wildflower", "calendula"},
		"Fruity":     {"fruity", "pear", "light pear", "apple", "fig", "quince", "ripe fruit", "red fruit", "red fruits", "green fruit", "dried fruit", "pomegranate", "juicy"},
		"Grapefruit": {"grapefruit"},
		"Grassy":     {"grassy", "hay", "green", "vegetal", "alfalfa", "nettle", "cress"},
		"Herbal": {
			"herbal", "sage", "thyme", "basil", "tarragon", "marjoram", "rosemary", "oregano", "dill",
			"fennel", "coriander", "anise", "aniseed", "licorice", "liquorice",
		},
		"Lemon":          {"lemon", "lemongrass", "lemon zest", "candied lemon", "lemonade"},
		"Lime":           {"lime", "lime zest", "candied lime"},
		"Melon":          {"melon", "watermelon", "honeydew", "cantaloupe"},
		"Mint":           {"mint", "spearmint", "menthol", "mojito", "eucalyptus"},
		"Noble":          {"noble"},
		"Orange":         {"orange", "tangerine", "mandarin", "clementine", "marmalade"},
		"Pepper":         {"pepper", "black pepper", "white pepper"},
		"Pine":           {"pine", "evergreen", "juniper"},
		"Resinous":       {"resinous", "resin", "dank", "cannabis"},
		"Spicy":          {"spicy", "spice", "clove", "cinnamon", "ginger", "nutmeg", "allspice", "curry", "chilies"},
		"Stone Fruit":    {"stone fruit", "peach", "apricot", "nectarine", "plum", "cherry", "mirabelle"},
		"Sweet":          {"sweet", "candy", "bubblegum", "honey", "caramel", "vanilla", "toffee", "nougat", "molasses"},
		"Tea":            {"tea", "green tea", "black tea", "mate tea"},
		"Tropical Fruit": {"tropical fruits", "tropical fruit", "tropical", "mango", "pineapple", "ananas", "passion fruit", "guava", "papaya", "lychee", "coconut", "banana", "kiwi", "exotic"},
		"White Wine":     {"white wine", "grapes", "white grape", "whitegrape", "candied grapes", "ice wine", "gooseberry"},
		"Woody":          {"woody", "cedar", "cedarwood", "oak", "tobacco", "leather"},
	})
)

type (
	// Catalog is the hop catalog to insert, its hops sorted by slug.
	Catalog struct {
		Hops []Hop
		// Added are the hops of hops.csv that the base catalog lacked.
		Added int
		// Unmapped counts the aroma terms of hops.csv left out, by term.
		Unmapped map[string]int
		// Unresolved lists the substitutes that name no hop of the catalog.
		Unresolved []string
		// Matched lists the hops.csv rows matched to a base hop of another
		// name, as "row name -> slug".
		Matched []string
		// Conflicts lists the hops.csv rows that matched a catalog hop
		// another row had already taken.
		Conflicts []string
	}

	// Hop is a catalog entry. An empty country is NULL.
	Hop struct {
		Slug       string
		Name       string
		Country    string
		AlphaAcids Range
		BetaAcids  Range
		// Purposes, Characteristics and Substitutes (slugs) are sorted.
		Purposes        []string
		Characteristics []string
		Substitutes     []string
		Description     string
	}

	// Range is an acid content range as decimal fractions; NULL when not
	// Valid.
	Range struct {
		Valid    bool
		Min, Max float64
	}

	// index finds hops by name: the exact name, an alternative name, or the
	// name without its qualifier ("Cascade" for "Cascade (US)").
	index struct {
		names, alts, families map[string][]candidate
	}

	candidate struct {
		slug, country string
	}
)

func newHop(row CSVRow, origin, use, chars []string, slugs map[string]int) Hop {
	h := Hop{
		Name: row.Name, AlphaAcids: row.Page.AlphaAcids, BetaAcids: row.Page.BetaAcids,
		Purposes: slices.Clone(use), Characteristics: chars, Description: row.Page.Description,
	}
	if len(origin) > 0 {
		h.Country = origin[0]
	}

	h.Slug = slugify(row.Name)
	if _, taken := slugs[h.Slug]; taken {
		h.Slug = slugify(row.Name + " " + h.Country)
	}

	return h
}

func newIndex() *index {
	return &index{
		names:    map[string][]candidate{},
		alts:     map[string][]candidate{},
		families: map[string][]candidate{},
	}
}

func (x *index) add(h Hop, alts []string) {
	c := candidate{slug: h.Slug, country: h.Country}
	x.names[key(h.Name)] = appendCandidate(x.names[key(h.Name)], c)

	if family := key(qualifier.ReplaceAllString(h.Name, "")); family != key(h.Name) {
		x.families[family] = appendCandidate(x.families[family], c)
	}

	for _, a := range alts {
		x.alts[key(a)] = appendCandidate(x.alts[key(a)], c)
	}
}

// resolve returns the slug of the hop a name refers to. Among the variants
// of a name, the one of the first country listed wins, then the hop named
// exactly so, then the default variant.
func (x *index) resolve(name string, countries []string) (string, bool) {
	k := key(name)
	if slug, ok := aliases[k]; ok {
		return slug, true
	}

	cands := x.names[k]
	for _, c := range x.families[k] {
		cands = appendCandidate(cands, c)
	}

	if len(cands) == 0 {
		cands = x.alts[k]
	}

	switch len(cands) {
	case 0:
		return "", false
	case 1:
		return cands[0].slug, true
	}

	for _, country := range countries {
		var found []candidate

		for _, c := range cands {
			if c.country == country {
				found = append(found, c)
			}
		}

		if len(found) == 1 {
			return found[0].slug, true
		}
	}

	if len(x.names[k]) == 1 {
		return x.names[k][0].slug, true
	}

	slug, ok := defaults[k]

	return slug, ok
}

// mapAromas maps the aroma terms to Characteristics, counting the ones
// left out.
func (c *Catalog) mapAromas(terms []string) []string {
	var chars []string

	for _, t := range terms {
		if ch, ok := aromas[strings.ToLower(t)]; ok {
			chars = append(chars, ch)
		} else {
			c.Unmapped[strings.ToLower(t)]++
		}
	}

	return chars
}

// Build merges hops.csv into the base catalog. A row that names a base hop
// adds its aromas and substitutes, and its country, purposes, acids and
// description (from its page) when the base hop has none; any other row is
// a new hop.
func Build(base []Hop, rows []CSVRow) (Catalog, error) {
	c := Catalog{Unmapped: map[string]int{}}

	for _, h := range base {
		if err := validate(h); err != nil {
			return Catalog{}, err
		}
	}

	hops, rowSlugs, err := mergeRows(&c, base, rows)
	if err != nil {
		return Catalog{}, err
	}

	all := newIndex()
	for i, h := range hops {
		all.add(h, altsOf(rows, rowSlugs, h.Slug))
		hops[i].Characteristics = sorted(h.Characteristics)
	}

	bySlug := make(map[string]int, len(hops))
	for i, h := range hops {
		bySlug[h.Slug] = i
	}

	for r, row := range rows {
		slug := rowSlugs[r]
		if slug == "" {
			continue
		}

		h := &hops[bySlug[slug]]
		for _, name := range row.Substitutes {
			sub, ok := all.resolve(name, countryList(h.Country, row.Origin))
			if !ok {
				c.Unresolved = append(c.Unresolved, fmt.Sprintf("%s: %s", h.Name, name))

				continue
			}

			if sub != h.Slug {
				h.Substitutes = append(h.Substitutes, sub)
			}
		}
	}

	for i := range hops {
		hops[i].Purposes = sorted(hops[i].Purposes)
		hops[i].Substitutes = sorted(hops[i].Substitutes)
	}

	slices.SortFunc(hops, func(a, b Hop) int { return strings.Compare(a.Slug, b.Slug) })
	c.Hops = hops

	return c, nil
}

// mergeRows matches each row to a base hop, or adds it. It returns the
// hops and, by row, the slug of its hop ("" for a row left out).
func mergeRows(c *Catalog, base []Hop, rows []CSVRow) ([]Hop, []string, error) {
	hops := slices.Clone(base)
	byBase := newIndex()
	slugs := make(map[string]int, len(hops))

	for i, h := range hops {
		byBase.add(h, nil)
		slugs[h.Slug] = i
	}

	rowSlugs := make([]string, len(rows))
	taken := map[string]string{}

	for r, row := range rows {
		origin, err := isoCountries(row.Origin)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", row.Name, err)
		}

		use, ok := purposes[row.Use]
		if !ok {
			return nil, nil, fmt.Errorf("%s: unknown use %q", row.Name, row.Use)
		}

		chars := c.mapAromas(row.Aromas)

		slug, ok := match(byBase, row, origin)
		if !ok {
			h := newHop(row, origin, use, chars, slugs)
			slugs[h.Slug] = len(hops)
			hops = append(hops, h)
			rowSlugs[r] = h.Slug
			c.Added++

			continue
		}

		if prev, dup := taken[slug]; dup {
			c.Conflicts = append(c.Conflicts, fmt.Sprintf("%s: %s, already taken by %s", slug, row.Name, prev))

			continue
		}

		taken[slug] = row.Name
		if key(row.Name) != key(hops[slugs[slug]].Name) {
			c.Matched = append(c.Matched, row.Name+" -> "+slug)
		}

		rowSlugs[r] = slug
		merge(&hops[slugs[slug]], row.Page, origin, use, chars)
	}

	return hops, rowSlugs, nil
}

// match finds the base hop of a row, by its name or an alternative name.
func match(x *index, row CSVRow, origin []string) (string, bool) {
	for _, name := range append([]string{row.Name}, row.AltNames...) {
		if slug, ok := x.resolve(name, origin); ok {
			return slug, true
		}
	}

	return "", false
}

func merge(h *Hop, page Page, origin, use, chars []string) {
	if !h.AlphaAcids.Valid {
		h.AlphaAcids = page.AlphaAcids
	}

	if !h.BetaAcids.Valid {
		h.BetaAcids = page.BetaAcids
	}

	if h.Description == "" {
		h.Description = page.Description
	}

	if h.Country == "" && len(origin) > 0 {
		h.Country = origin[0]
	}

	if len(h.Purposes) == 0 {
		h.Purposes = slices.Clone(use)
	}

	h.Characteristics = append(h.Characteristics, chars...)
}

func validate(h Hop) error {
	for _, ch := range h.Characteristics {
		if !slices.Contains(Characteristics, ch) {
			return fmt.Errorf("%s: unknown characteristic %q", h.Slug, ch)
		}
	}

	for _, p := range h.Purposes {
		if p != "Aroma" && p != "Bittering" {
			return fmt.Errorf("%s: unknown purpose %q", h.Slug, p)
		}
	}

	return nil
}

// altsOf returns the names of the rows that became the hop, with their
// alternative names.
func altsOf(rows []CSVRow, rowSlugs []string, slug string) []string {
	var names []string

	for r, s := range rowSlugs {
		if s == slug {
			names = append(names, rows[r].Name)
			names = append(names, rows[r].AltNames...)
		}
	}

	return names
}

func isoCountries(origin []string) ([]string, error) {
	iso := make([]string, 0, len(origin))

	for _, o := range origin {
		c, ok := countries[o]
		if !ok {
			return nil, fmt.Errorf("unknown origin %q", o)
		}

		iso = append(iso, c)
	}

	return iso, nil
}

// countryList puts the hop's own country first.
func countryList(country string, origin []string) []string {
	iso, _ := isoCountries(origin)
	if country == "" {
		return iso
	}

	return append([]string{country}, iso...)
}

// key is the name as compared: lowercase, without accents, marks or
// punctuation.
func key(name string) string {
	s := nonAlnum.ReplaceAllString(accents.Replace(marks.Replace(strings.ToLower(name))), " ")

	return strings.Join(strings.Fields(s), " ")
}

func slugify(name string) string {
	s := accents.Replace(strings.ReplaceAll(strings.ToLower(name), "™", ""))

	return strings.Trim(slugSeparator.ReplaceAllString(s, "-"), "-")
}

func appendCandidate(cands []candidate, c candidate) []candidate {
	if slices.Contains(cands, c) {
		return cands
	}

	return append(cands, c)
}

// sorted returns the values sorted, without duplicates.
func sorted(values []string) []string {
	set := make(map[string]bool, len(values))
	for _, v := range values {
		set[v] = true
	}

	return slices.Sorted(maps.Keys(set))
}

func invert(m map[string][]string) map[string]string {
	out := map[string]string{}

	for ch, terms := range m {
		for _, t := range terms {
			out[t] = ch
		}
	}

	return out
}
