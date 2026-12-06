package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	// sampleBase mimics seed/hop_base.csv: country variants, trademarks, a
	// hop without acids and a quote in a description.
	sampleBase = `slug,name,country,alpha_acids_min,alpha_acids_max,beta_acids_min,beta_acids_max,purposes,characteristics,substitutes,description
amarillo-vgxp01,Amarillo™ VGXP01,USA,0.08,0.11,0.06,0.07,Aroma,Orange,,Orange citrus.
cascade-new-zealand,Cascade (New Zealand),NZL,0.06,0.08,0.05,0.055,Aroma,Citrus,,From Nelson.
cascade-us,Cascade (US),USA,0.045,0.07,0.045,0.07,"Aroma, Bittering","Citrus, Floral",amarillo-vgxp01,The classic.
fuggle,Fuggle,GBR,0.03,0.056,0.02,0.031,Aroma,"Earthy, Woody",,Kent's own.
fuggle-us,Fuggle (US),USA,0.04,0.055,0.015,0.03,Aroma,Earthy,,
polaris,Polaris Hop,,,,,,,,,A high alpha hop.
summit,Summit™,USA,0.16,0.19,0.04,0.06,Bittering,,,Dwarf.
`

	// sampleCSV mimics hops.csv: matches by trademark-free name, variant and
	// alias, new hops, substitutes cited by hops of several countries and a
	// second row for a hop already matched.
	sampleCSV = `name;use;origin;substitutes;aromas;alt_names;alt_names_extra
Amarillo;aroma;USA;Cascade;Apricot, Orange;;Amarilo
Cascade;dual-purpose;USA;Fuggle, Nowhere;Grapefruit, Pine, Fresh;;Casade
Motueka;aroma;NZL;Cascade, Saaz;Lime, Tropical Fruits;B Saaz;
Strata;aroma;USA;Fuggle, Amarillo;Cannabis, Passion Fruit, Strawberry, Musty;X-331;
Bramling;aroma;GBR;Fuggle;Black Currant;;
Polaris;dual-purpose;GER;;Mint, Ice Wine;;
Summit;bittering;USA;;Tea, Garlic;;
Cascade (US);aroma;USA;;;;
`
)

func TestParseCSV(t *testing.T) {
	t.Parallel()

	rows, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatalf("ParseCSV() error = %v", err)
	}

	if len(rows) != 8 {
		t.Fatalf("ParseCSV() = %d rows, want 8", len(rows))
	}

	m := rows[2]
	if m.Name != "Motueka" || m.Use != "aroma" || !slices.Equal(m.Origin, []string{"NZL"}) ||
		!slices.Equal(m.Substitutes, []string{"Cascade", "Saaz"}) || !slices.Equal(m.AltNames, []string{"B Saaz"}) {
		t.Errorf("ParseCSV() row = %+v", m)
	}

	if _, err := ParseCSV(strings.NewReader("name;use\nA;aroma\n")); err == nil {
		t.Error("ParseCSV(wrong header) error = nil")
	}
}

func TestParseBase(t *testing.T) {
	t.Parallel()

	hops, err := ParseBase(strings.NewReader(sampleBase))
	if err != nil {
		t.Fatalf("ParseBase() error = %v", err)
	}

	c := hops[2]
	if c.Slug != "cascade-us" || c.AlphaAcids != (Range{Valid: true, Min: 0.045, Max: 0.07}) ||
		!slices.Equal(c.Purposes, []string{"Aroma", "Bittering"}) || !slices.Equal(c.Substitutes, []string{"amarillo-vgxp01"}) {
		t.Errorf("ParseBase() cascade-us = %+v", c)
	}

	if p := hops[5]; p.AlphaAcids.Valid || p.Country != "" || p.Purposes != nil {
		t.Errorf("ParseBase() polaris = %+v, want no acids, country or purposes", p)
	}

	bad := strings.Replace(sampleBase, "0.16,0.19", "0.19,0.16", 1)
	if _, err := ParseBase(strings.NewReader(bad)); err == nil {
		t.Error("ParseBase(reversed range) error = nil")
	}
}

func TestBuild_Report(t *testing.T) {
	t.Parallel()

	c := build(t)

	if c.Added != 4 || len(c.Hops) != 11 {
		t.Errorf("Build() added %d, %d hops, want 4 and 11", c.Added, len(c.Hops))
	}

	if !slices.Equal(c.Conflicts, []string{"cascade-us: Cascade (US), already taken by Cascade"}) {
		t.Errorf("Build() conflicts = %v", c.Conflicts)
	}

	if !slices.Equal(c.Unresolved, []string{"Cascade (US): Nowhere", "Motueka: Saaz"}) {
		t.Errorf("Build() unresolved = %v", c.Unresolved)
	}

	if c.Unmapped["fresh"] != 1 || c.Unmapped["garlic"] != 1 || len(c.Unmapped) != 2 {
		t.Errorf("Build() unmapped = %v, want fresh and garlic", c.Unmapped)
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	c := build(t)

	tests := map[string]Hop{
		// Base values kept; aromas and substitutes added.
		"cascade-us": {
			Country: "USA", Purposes: []string{"Aroma", "Bittering"},
			Characteristics: []string{"Citrus", "Floral", "Grapefruit", "Pine"},
			Substitutes:     []string{"amarillo-vgxp01", "fuggle-us"},
		},
		// Matched by alias, citing the variant of its own country.
		"amarillo-vgxp01": {
			Country: "USA", Purposes: []string{"Aroma"}, Characteristics: []string{"Orange", "Stone Fruit"},
			Substitutes: []string{"cascade-us"},
		},
		// Matched without the trademark.
		"summit": {Country: "USA", Purposes: []string{"Bittering"}, Characteristics: []string{"Tea"}},
		// New, citing the New Zealand Cascade.
		"motueka": {
			Country: "NZL", Purposes: []string{"Aroma"}, Characteristics: []string{"Lime", "Tropical Fruit"},
			Substitutes: []string{"cascade-new-zealand"},
		},
		"strata": {
			Country: "USA", Purposes: []string{"Aroma"},
			Characteristics: []string{"Berry", "Earthy", "Resinous", "Tropical Fruit"},
			Substitutes:     []string{"amarillo-vgxp01", "fuggle-us"},
		},
		"bramling": {Country: "GBR", Purposes: []string{"Aroma"}, Characteristics: []string{"Berry"}, Substitutes: []string{"fuggle"}},
		// Not the base "Polaris Hop": its slug takes the country.
		"polaris-deu": {Country: "DEU", Purposes: []string{"Aroma", "Bittering"}, Characteristics: []string{"Mint", "White Wine"}},
	}

	for slug, want := range tests {
		got := find(t, c, slug)
		if got.Country != want.Country || !slices.Equal(got.Purposes, want.Purposes) ||
			!slices.Equal(got.Characteristics, want.Characteristics) || !slices.Equal(got.Substitutes, want.Substitutes) {
			t.Errorf("Build() %s = %+v, want %+v", slug, got, want)
		}
	}

	if s := find(t, c, "strata"); s.AlphaAcids.Valid || s.Description != "" {
		t.Errorf("Build() strata = %+v, want no acids or description", s)
	}

	if !slices.IsSortedFunc(c.Hops, func(a, b Hop) int { return strings.Compare(a.Slug, b.Slug) }) {
		t.Error("Build() hops are not sorted by slug")
	}
}

func TestBuild_Errors(t *testing.T) {
	t.Parallel()

	base, err := ParseBase(strings.NewReader(sampleBase))
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		base []Hop
		rows []CSVRow
	}{
		"origin":         {rows: []CSVRow{{Name: "A", Origin: []string{"XYZ"}}}},
		"use":            {rows: []CSVRow{{Name: "A", Use: "boil"}}},
		"characteristic": {base: []Hop{{Slug: "a", Characteristics: []string{"Garlic"}}}},
		"purpose":        {base: []Hop{{Slug: "a", Purposes: []string{"Dry hop"}}}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if tt.base == nil {
				tt.base = base
			}

			if _, err := Build(tt.base, tt.rows); err == nil {
				t.Errorf("Build() error = nil")
			}
		})
	}
}

func TestParsePage(t *testing.T) {
	t.Parallel()

	p, err := ParsePage(samplePage("Strata", "10.0", "12.0", "17.0", "2.0", "6.0", "8.8",
		"<p><em>Strata</em> hops, previously &quot;X-331&quot;,\n are new.</p>\n\n<p>Dank.</p>"))
	if err != nil {
		t.Fatalf("ParsePage() error = %v", err)
	}

	want := Page{
		Name:        "Strata",
		AlphaAcids:  Range{Valid: true, Min: 0.1, Max: 0.17},
		BetaAcids:   Range{Valid: true, Min: 0.02, Max: 0.088},
		Description: `Strata hops, previously "X-331", are new. Dank.`,
	}
	if p != want {
		t.Errorf("ParsePage() = %+v, want %+v", p, want)
	}

	// A page without recipes shows no acids nor profile.
	p, err = ParsePage("<title>Falconer&#x27;s Flight Hops: Flavor</title>")
	if err != nil || p != (Page{Name: "Falconer's Flight"}) {
		t.Errorf("ParsePage(empty) = %+v, %v", p, err)
	}

	if _, err := ParsePage("<title>Nothing</title>"); err == nil {
		t.Error("ParsePage(no hop name) error = nil")
	}

	if _, err := ParsePage(samplePage("Bad", "9.0", "8.0", "7.0", "1.0", "1.0", "1.0", "")); err == nil {
		t.Error("ParsePage(reversed range) error = nil")
	}
}

func TestBuild_Pages(t *testing.T) {
	t.Parallel()

	base, err := ParseBase(strings.NewReader(sampleBase))
	if err != nil {
		t.Fatal(err)
	}

	// Summit lacks its beta acids and description.
	i := slices.IndexFunc(base, func(h Hop) bool { return h.Slug == "summit" })
	base[i].BetaAcids, base[i].Description = Range{}, ""

	rows, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}

	pages := []Page{
		{Name: "Strata", AlphaAcids: Range{Valid: true, Min: 0.1, Max: 0.17}, Description: "Dank."},
		{
			Name: "Summit", AlphaAcids: Range{Valid: true, Min: 0.1, Max: 0.2},
			BetaAcids: Range{Valid: true, Min: 0.03, Max: 0.05}, Description: "From the recipes.",
		},
		{Name: "Nowhere"},
	}

	if unmatched := AttachPages(rows, pages); !slices.Equal(unmatched, []string{"Nowhere"}) {
		t.Errorf("AttachPages() unmatched = %v, want Nowhere", unmatched)
	}

	c, err := Build(base, rows)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	// A new hop takes everything from its page.
	if s := find(t, c, "strata"); s.AlphaAcids != pages[0].AlphaAcids || s.BetaAcids.Valid || s.Description != "Dank." {
		t.Errorf("Build() strata = %+v", s)
	}

	// A base hop keeps its values and fills the missing ones.
	s := find(t, c, "summit")
	if s.AlphaAcids != (Range{Valid: true, Min: 0.16, Max: 0.19}) || s.BetaAcids != pages[1].BetaAcids ||
		s.Description != "From the recipes." {
		t.Errorf("Build() summit = %+v", s)
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	if err := WriteSQL(&sb, build(t)); err != nil {
		t.Fatalf("WriteSQL() error = %v", err)
	}

	got := sb.String()
	for _, want := range []string{
		"    ('fuggle', 'Fuggle', 'GBR', 0.03, 0.056, 0.02, 0.031, 'Kent''s own.'),\n",
		"    ('polaris', 'Polaris Hop', " + nulls(5) + "'A high alpha hop.'),\n",
		"    ('strata', 'Strata', 'USA', " + nulls(4) + "''),\n",
		"    ('summit', 'Summit™', 'USA', 0.16, 0.19, 0.04, 0.06, 'Dwarf.');\n",
		"    ('polaris-deu', 'Bittering'),\n",
		"    ('strata', 'Berry'),\n",
		"    ('motueka', 'cascade-new-zealand'),\n",
		") AS v (slug, substitute_slug)\nJOIN hop h ON h.slug = v.slug\nJOIN hop s ON s.slug = v.substitute_slug;\n",
		"JOIN hop_characteristic e ON e.name = v.name;\n",
		"\nCOMMIT;\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("WriteSQL() lacks %q", want)
		}
	}
}

func TestSlugify(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"Hersbrucker Spät":  "hersbrucker-spat",
		"Puławski":          "pulawski",
		"Hulla Norrgård":    "hulla-norrgard",
		"Książęcy":          "ksiazecy",
		"EXP 2/20":          "exp-2-20",
		"Falconer's Flight": "falconer-s-flight",
	}

	for name, want := range tests {
		if got := slugify(name); got != want {
			t.Errorf("slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func build(t *testing.T) Catalog {
	t.Helper()

	base, err := ParseBase(strings.NewReader(sampleBase))
	if err != nil {
		t.Fatal(err)
	}

	rows, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}

	c, err := Build(base, rows)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	return c
}

// samplePage mimics a hop page of beer-analytics: its title, the acid cards
// (minimum, mean, maximum in percent) and the profile.
func samplePage(name, aMin, aMean, aMax, bMin, bMean, bMax, profile string) string {
	card := func(acid, lo, mean, hi string) string {
		return `<div class="card-header"><h3 class="h5 mb-0">` + acid + ` Acid</h3></div>
                    <div class="card-body">
                        ` + lo + `
                        &lt; <strong>` + mean + `</strong>
                        &lt; ` + hi + ` <small class="text-muted">%</small>
                    </div>`
	}

	return "<title>" + name + " Hops: Flavor, Pairings</title>\n" +
		`<div class="detail-long-description">` + profile + "</div>\n" +
		card("Alpha", aMin, aMean, aMax) + "\n" + card("Beta", bMin, bMean, bMax)
}

// nulls returns n NULL values, each followed by a comma.
func nulls(n int) string {
	return strings.Repeat("NULL, ", n)
}

func find(t *testing.T, c Catalog, slug string) Hop {
	t.Helper()

	i := slices.IndexFunc(c.Hops, func(h Hop) bool { return h.Slug == slug })
	if i < 0 {
		t.Fatalf("Build() has no %s", slug)
	}

	return c.Hops[i]
}
