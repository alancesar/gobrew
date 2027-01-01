package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	// sampleCSV mimics hops.csv: a hop with two origins and one without.
	sampleCSV = `name;use;origin;substitutes;aromas;alt_names;alt_names_extra
Talus;dual-purpose;USA;;Cream;HBC 692;
Hallertauer Mittelfrüh;aroma;GER,USA;;;;Mittelfruh
Citra;dual-purpose;USA;;;;
Symphony;bittering;;;;;
`

	// sampleFlavors mimics flavors.csv.
	sampleFlavors = `name;category
Grapefruit;citrus
Cream;tropical
Herbal;herbal
`
)

func TestParsePage(t *testing.T) {
	t.Parallel()

	p, err := ParsePage(talusPage())
	if err != nil {
		t.Fatalf("ParsePage() error = %v", err)
	}

	want := Page{
		Slug: "talus", Use: "dual-purpose", Name: "Talus", Purpose: "Dual Purpose", AlphaLevel: "Moderate",
		AlphaAcids: PercentRange{Min: "6.2", Max: "12.5"}, BetaAcids: PercentRange{Min: "1.9", Max: "15.0"},
		AltNames:    []string{"HBC 692", "Victoria’s Secret"},
		Substitutes: []string{"hallertauer-mittelfrueh"},
		Pairings:    []string{"citra", "talus", "hallertauer-mittelfrueh"},
		Flavors:     []string{"Cream", "Grapefruit"},
		Description: `Talus hops, previously "HBC 692", are new. Dank.`,
	}
	if !equalPages(p, want) {
		t.Errorf("ParsePage() = %+v, want %+v", p, want)
	}

	// A page without recipes shows no acids, level nor long profile.
	p, err = ParsePage(page("bittering", "symphony", "Symphony", "Bittering", "", "", "", "<p>Symphony is a hop.</p>"))
	if err != nil || p.AlphaLevel != "" || p.AlphaAcids != (PercentRange{}) || p.Description != "" {
		t.Errorf("ParsePage(no recipes) = %+v, %v", p, err)
	}

	if _, err := ParsePage("<title>Nothing</title>"); err == nil {
		t.Error("ParsePage(not a hop page) error = nil")
	}

	bad := strings.Replace(talusPage(), "6.2", "13.0", 1)
	if _, err := ParsePage(bad); err == nil {
		t.Error("ParsePage(reversed range) error = nil")
	}
}

func TestPages_RoundTrip(t *testing.T) {
	t.Parallel()

	pages := samplePages(t)

	var sb strings.Builder
	if err := WritePages(&sb, pages); err != nil {
		t.Fatalf("WritePages() error = %v", err)
	}

	got, err := ParsePages(strings.NewReader(sb.String()))
	if err != nil {
		t.Fatalf("ParsePages() error = %v", err)
	}

	// WritePages sorts by slug.
	want := []Page{pages[3], pages[1], pages[2], pages[0]}
	if !slices.EqualFunc(got, want, equalPages) {
		t.Errorf("ParsePages(WritePages()) = %+v, want %+v", got, want)
	}

	comma := []Page{{Slug: "a", AltNames: []string{"B, C"}}}
	if err := WritePages(&sb, comma); err == nil {
		t.Error("WritePages(comma in a list item) error = nil")
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	c := build(t, samplePages(t))

	if len(c.Hops) != 4 || len(c.Flavors) != 3 || c.Flavors[0].Name != "Cream" {
		t.Fatalf("Build() = %d hops, flavors %v", len(c.Hops), c.Flavors)
	}

	if !slices.Equal(c.SelfLinks, []string{"talus pairing"}) {
		t.Errorf("Build() self links = %v, want talus pairing", c.SelfLinks)
	}
}

func TestBuild_Hop(t *testing.T) {
	t.Parallel()

	c := build(t, samplePages(t))

	talus := find(t, c, "talus")
	if talus.Country != "USA" || talus.AlphaLevel != "Moderate" ||
		talus.AlphaAcids != (Range{Valid: true, Min: 0.062, Max: 0.125}) ||
		talus.BetaAcids != (Range{Valid: true, Min: 0.019, Max: 0.15}) ||
		!slices.Equal(talus.Purposes, []string{"Aroma", "Bittering"}) ||
		!slices.Equal(talus.Flavors, []string{"Cream", "Grapefruit"}) ||
		!slices.Equal(talus.Substitutes, []string{"hallertauer-mittelfrueh"}) ||
		!slices.Equal(talus.Pairings, []string{"citra", "hallertauer-mittelfrueh"}) {
		t.Errorf("Build() talus = %+v", talus)
	}

	// The first of several origins.
	if h := find(t, c, "hallertauer-mittelfrueh"); h.Country != "DEU" || !slices.Equal(h.Purposes, []string{"Aroma"}) {
		t.Errorf("Build() hallertauer-mittelfrueh = %+v", h)
	}

	if s := find(t, c, "symphony"); s.Country != "" || s.AlphaAcids.Valid || s.Description != "" {
		t.Errorf("Build() symphony = %+v", s)
	}
}

func TestBuild_Errors(t *testing.T) {
	t.Parallel()

	tests := map[string]func(p *Page){
		"unknown link":   func(p *Page) { p.Substitutes = []string{"nowhere"} },
		"unknown flavor": func(p *Page) { p.Flavors = []string{"Garlic"} },
		"purpose":        func(p *Page) { p.Purpose = "Dry Hop" },
		"alpha level":    func(p *Page) { p.AlphaLevel = "Huge" },
		"duplicate":      func(p *Page) { p.Slug = "symphony" },
	}

	for name, edit := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pages := samplePages(t)
			edit(&pages[0])

			flavors, err := ParseFlavors(strings.NewReader(sampleFlavors))
			if err != nil {
				t.Fatal(err)
			}

			origin, err := ParseCSV(strings.NewReader(sampleCSV))
			if err != nil {
				t.Fatal(err)
			}

			if _, err := Build(pages, origin, flavors, nil); err == nil {
				t.Error("Build() error = nil")
			}
		})
	}
}

func TestReadOverrides(t *testing.T) {
	t.Parallel()

	input := strings.Join([]string{
		"slug,alpha_level,alpha_acid_min,alpha_acid_max,beta_acid_min,beta_acid_max",
		"citra,,10.0,16.0,3.0,4.5",
		"outeniqua,High,12.0,13.5,4.1,5.1",
		"talus,,,,7.0,11.0",
		"symphony,Low,,,,",
		"  cascade , Moderate , 4.0 , 9.0 , , ",
	}, "\n") + "\n"

	got, err := ReadOverrides(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadOverrides() error = %v", err)
	}

	if len(got) != 5 {
		t.Fatalf("ReadOverrides() = %d overrides, want 5", len(got))
	}

	want := map[string]Override{
		"citra": {
			AlphaAcids: Range{Valid: true, Min: 0.1, Max: 0.16},
			BetaAcids:  Range{Valid: true, Min: 0.03, Max: 0.045},
		},
		"outeniqua": {
			AlphaLevel: "High",
			AlphaAcids: Range{Valid: true, Min: 0.12, Max: 0.135},
			BetaAcids:  Range{Valid: true, Min: 0.041, Max: 0.051},
		},
		"talus": {
			BetaAcids: Range{Valid: true, Min: 0.07, Max: 0.11},
		},
		"symphony": {
			AlphaLevel: "Low",
		},
		"cascade": {
			AlphaLevel: "Moderate",
			AlphaAcids: Range{Valid: true, Min: 0.04, Max: 0.09},
		},
	}

	for slug, w := range want {
		if g, ok := got[slug]; !ok || g != w {
			t.Errorf("ReadOverrides()[%q] = %+v (ok=%v), want %+v", slug, g, ok, w)
		}
	}
}

func TestReadOverrides_Errors(t *testing.T) {
	t.Parallel()

	const hdr = "slug,alpha_level,alpha_acid_min,alpha_acid_max,beta_acid_min,beta_acid_max\n"

	tests := map[string]string{
		"empty file":          "",
		"wrong header":        "slug,alpha_min,alpha_max\ncitra,10,16\n",
		"wrong column count":  hdr + "citra,,10.0,16.0\n",
		"invalid slug":        hdr + "Citra,,10.0,16.0,,\n",
		"empty slug":          hdr + ",,10.0,16.0,,\n",
		"duplicate slug":      hdr + "citra,,10.0,16.0,,\ncitra,,,,3.0,4.5\n",
		"empty override":      hdr + "citra,,,,,\n",
		"unknown alpha level": hdr + "citra,Extreme,10.0,16.0,,\n",
		"unpaired alpha min":  hdr + "citra,,10.0,,,\n",
		"unpaired alpha max":  hdr + "citra,,,16.0,,\n",
		"unpaired beta min":   hdr + "citra,,,,3.0,\n",
		"unpaired beta max":   hdr + "citra,,,,,4.5\n",
		"non-numeric alpha":   hdr + "citra,,abc,16.0,,\n",
		"nan alpha":           hdr + "citra,,NaN,16.0,,\n",
		"inf beta":            hdr + "citra,,,,3.0,+Inf\n",
		"negative alpha":      hdr + "citra,,-1.0,16.0,,\n",
		"over 100 alpha":      hdr + "citra,,10.0,101.0,,\n",
		"reversed alpha":      hdr + "citra,,16.0,10.0,,\n",
		"reversed beta":       hdr + "citra,,,,9.0,3.0\n",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := ReadOverrides(strings.NewReader(input)); err == nil {
				t.Errorf("ReadOverrides(%s) error = nil", name)
			}
		})
	}
}

func TestBuild_Overrides(t *testing.T) {
	t.Parallel()

	overrides := map[string]Override{
		// Replace alpha and beta while preserving existing alpha_level ("Moderate").
		"talus": {
			AlphaAcids: Range{Valid: true, Min: 0.05, Max: 0.1},
			BetaAcids:  Range{Valid: true, Min: 0.07, Max: 0.11},
		},
		// Fill a previously missing-alpha hop with alpha_level, alpha, and beta.
		"symphony": {
			AlphaLevel: "High",
			AlphaAcids: Range{Valid: true, Min: 0.12, Max: 0.135},
			BetaAcids:  Range{Valid: true, Min: 0.041, Max: 0.051},
		},
		// Partial override: beta only, preserving source alpha_level ("Low").
		"hallertauer-mittelfrueh": {
			BetaAcids: Range{Valid: true, Min: 0.03, Max: 0.05},
		},
	}

	c := buildWithOverrides(t, samplePages(t), overrides)

	if c.Overridden != 3 {
		t.Errorf("Build() Overridden = %d, want 3", c.Overridden)
	}

	talus := find(t, c, "talus")
	if talus.AlphaLevel != "Moderate" ||
		talus.AlphaAcids != (Range{Valid: true, Min: 0.05, Max: 0.1}) ||
		talus.BetaAcids != (Range{Valid: true, Min: 0.07, Max: 0.11}) {
		t.Errorf("Build() overridden talus = %+v", talus)
	}

	symphony := find(t, c, "symphony")
	if symphony.AlphaLevel != "High" ||
		symphony.AlphaAcids != (Range{Valid: true, Min: 0.12, Max: 0.135}) ||
		symphony.BetaAcids != (Range{Valid: true, Min: 0.041, Max: 0.051}) {
		t.Errorf("Build() overridden symphony = %+v", symphony)
	}

	mittelfrueh := find(t, c, "hallertauer-mittelfrueh")
	if mittelfrueh.AlphaLevel != "Low" ||
		mittelfrueh.AlphaAcids.Valid ||
		mittelfrueh.BetaAcids != (Range{Valid: true, Min: 0.03, Max: 0.05}) {
		t.Errorf("Build() overridden hallertauer-mittelfrueh = %+v", mittelfrueh)
	}
}

func TestBuild_OverrideErrors(t *testing.T) {
	t.Parallel()

	origin, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}

	flavors, err := ParseFlavors(strings.NewReader(sampleFlavors))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unmatched slugs", func(t *testing.T) {
		t.Parallel()

		overrides := map[string]Override{
			"no-such-hop": {AlphaLevel: "Low"},
			"another-hop": {AlphaLevel: "High"},
		}

		_, err := Build(samplePages(t), origin, flavors, overrides)
		if err == nil {
			t.Fatal("Build() error = nil, want unmatched override error")
		}

		if !strings.Contains(err.Error(), "another-hop") || !strings.Contains(err.Error(), "no-such-hop") {
			t.Errorf("Build() error = %v, want both unmatched slugs", err)
		}
	})

	t.Run("missing alpha level when filling alpha acids", func(t *testing.T) {
		t.Parallel()

		overrides := map[string]Override{
			"symphony": {AlphaAcids: Range{Valid: true, Min: 0.1, Max: 0.12}},
		}

		if _, err := Build(samplePages(t), origin, flavors, overrides); err == nil {
			t.Error("Build() error = nil, want missing alpha_level error")
		}
	})
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	if err := WriteSQL(&sb, build(t, samplePages(t))); err != nil {
		t.Fatalf("WriteSQL() error = %v", err)
	}

	got := sb.String()
	for _, want := range []string{
		"    (8, 'cream-caramel', 'Creamy & Caramel'),\n",
		"    (1, 'Cream', 3),\n",
		"    ('talus', 'Talus', 'USA', 'Moderate', 0.062, 0.125, 0.019, 0.15, " +
			"ARRAY['HBC 692', 'Victoria’s Secret'], 'Talus hops, previously \"HBC 692\", are new. Dank.');\n",
		"    ('symphony', 'Symphony', " + nulls(6) + "'{}', NULL),\n",
		"    ('talus', 'Grapefruit')",
		"JOIN hop e ON e.slug = v.value;\n",
		"    ('talus', 'hallertauer-mittelfrueh', 2)\n",
		"JOIN hop p ON p.slug = v.paired_slug;\n",
		"\nCOMMIT;\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("WriteSQL() lacks %q", want)
		}
	}
}

// samplePages returns Talus, linking to Hallertauer Mittelfrüh, Citra and
// itself, and three pages without recipes.
func samplePages(t *testing.T) []Page {
	t.Helper()

	var pages []Page

	for _, html := range []string{
		talusPage(),
		page("aroma", "hallertauer-mittelfrueh", "Hallertauer Mittelfrüh", "Aroma", "Low", "", "", ""),
		page("bittering", "symphony", "Symphony", "Bittering", "", "", "", ""),
		page("dual-purpose", "citra", "Citra", "Dual Purpose", "", "", "", ""),
	} {
		p, err := ParsePage(html)
		if err != nil {
			t.Fatal(err)
		}

		pages = append(pages, p)
	}

	return pages
}

func build(t *testing.T, pages []Page) Catalog {
	t.Helper()

	return buildWithOverrides(t, pages, nil)
}

func buildWithOverrides(t *testing.T, pages []Page, overrides map[string]Override) Catalog {
	t.Helper()

	origin, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}

	flavors, err := ParseFlavors(strings.NewReader(sampleFlavors))
	if err != nil {
		t.Fatal(err)
	}

	c, err := Build(pages, origin, flavors, overrides)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	return c
}

func talusPage() string {
	return page("dual-purpose", "talus", "Talus", "Dual Purpose", "Moderate",
		acidCard("Alpha", "6.2", "8.7", "12.5")+acidCard("Beta", "1.9", "9.0", "15.0"),
		`<p class="detail-alias">
                    Also known as:
                    <em>HBC 692</em>, <em>Victoria’s Secret</em></p>`+
			`<figure class="badge-list"><figcaption>Substitutes:</figcaption><ul>`+
			`<li><a href="/hops/aroma/hallertauer-mittelfrueh/" class="badge">Hallertauer Mittelfrüh</a></li></ul></figure>`+
			`<figure class="badge-list"><figcaption>Pairings:</figcaption><ol>`+
			`<li><a href="/hops/dual-purpose/citra/" class="badge">Citra</a></li>`+
			`<li><a href="/hops/dual-purpose/talus/" class="badge">Talus</a></li>`+
			`<li><a href="/hops/aroma/hallertauer-mittelfrueh/" class="badge">Hallertauer Mittelfrüh</a></li>`+
			`<li><a href="#hop-pairings">See Dosage</a></li></ol></figure>`+
			`<figure class="badge-list"><figcaption>Flavor:</figcaption><ul>`+
			`<li><a href="/hops/flavors/cream/" class="badge">Cream</a></li>`+
			`<li><a href="/hops/flavors/grapefruit/" class="badge">Grapefruit</a></li></ul></figure>`,
		`<div class="detail-long-description"><p><em>Talus</em> hops, previously &quot;HBC 692&quot;,
 are new.</p>

<p>Dank.</p></div>`)
}

// page mimics a hop page of beer-analytics: its URL, name, header, profile
// and acid cards.
func page(use, slug, name, purpose, alphaLevel, cards, head, profile string) string {
	s := `<meta property="og:url" content="https://www.beer-analytics.com/hops/` + use + "/" + slug + `/">
<h1>` + name + ` Hops</h1>` + head + `
<dl class="detail-info">
<dt>Recipes:</dt>
<dd>771</dd>
<dt>Purpose:</dt>
<dd>` + purpose + `</dd>`
	if alphaLevel != "" {
		s += "\n<dt>Alpha:</dt>\n<dd>" + alphaLevel + "</dd>"
	}

	return s + "\n</dl>\n" + `<section id="profile">` + profile + "</section>\n" + cards
}

func acidCard(acid, lo, mean, hi string) string {
	return `<div class="card-header"><h3 class="h5 mb-0">` + acid + ` Acid</h3></div>
                    <div class="card-body">
                        ` + lo + `
                        &lt; <strong>` + mean + `</strong>
                        &lt; ` + hi + ` <small class="text-muted">%</small>
                    </div>`
}

func equalPages(a, b Page) bool {
	return a.Slug == b.Slug && a.Use == b.Use && a.Name == b.Name && a.Purpose == b.Purpose &&
		a.AlphaLevel == b.AlphaLevel && a.AlphaAcids == b.AlphaAcids && a.BetaAcids == b.BetaAcids &&
		slices.Equal(a.AltNames, b.AltNames) && slices.Equal(a.Substitutes, b.Substitutes) &&
		slices.Equal(a.Pairings, b.Pairings) && slices.Equal(a.Flavors, b.Flavors) && a.Description == b.Description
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
