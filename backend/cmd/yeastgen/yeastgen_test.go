package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	// sampleIndex mimics the yeast list: a popular yeast, whose first term
	// is its name without the brand, an alternative name and a yeast without
	// a product code.
	sampleIndex = `<ul>
<li data-search-term="American Ale, american ale, US-05">
    <strong><a href="/yeasts/ale/fermentis-safale-american-ale-us-05/">Safale American Ale</a></strong>
</li>
<li data-search-term="UK Dark Ale, Newcastle Dark Ale Yeast, uk dark ale, M03">
    <a href="/yeasts/ale/mangrove-jacks-uk-dark-ale-m03/">UK Dark Ale</a>
    <small class="text-muted">(M03)</small>
</li>
<li data-search-term="Kölsch, koelsch, kolsch">
    <a href="/yeasts/ale/wyeast-koelsch/">Kölsch</a>
</li>
</ul>`
)

func TestParsePage(t *testing.T) {
	t.Parallel()

	p, err := ParsePage(us05Page())
	if err != nil {
		t.Fatalf("ParsePage() error = %v", err)
	}

	want := Page{
		Slug: "fermentis-safale-american-ale-us-05", Type: "ale", Laboratory: "Fermentis",
		Name: "Safale American Ale", Product: "US-05", Form: "Dry", Attenuation: "81.0",
		Flocculation: "Medium", Tolerance: "Low", TemperatureMin: "12.0", TemperatureMax: "25.0",
		Description: "The Safale US-05 is a dry yeast. It suits IPAs.",
	}
	if !equalPages(p, want) {
		t.Errorf("ParsePage() = %+v, want %+v", p, want)
	}

	// No product, a tolerance in percent, no attenuation nor flocculation, and
	// a reversed range kept as the page shows it.
	p, err = ParsePage(page("brett-bacteria", "lab-sour", "Lab · Sour",
		detail("Form", "Liquid")+detail("Tolerance", "10.5%")+temperature("25.0", "-18.0"), ""))
	if err != nil {
		t.Fatalf("ParsePage() error = %v", err)
	}

	want = Page{
		Slug: "lab-sour", Type: "brett-bacteria", Laboratory: "Lab", Name: "Sour", Form: "Liquid",
		TolerancePercent: "10.5", TemperatureMin: "25.0", TemperatureMax: "-18.0",
	}
	if !equalPages(p, want) {
		t.Errorf("ParsePage() = %+v, want %+v", p, want)
	}

	for name, html := range map[string]string{
		"not a yeast page": "<title>Nothing</title>",
		"no laboratory":    page("ale", "sour", "Sour", "", ""),
		"bad temperature":  page("ale", "lab-sour", "Lab · Sour", detail("Temperature", "warm"), ""),
	} {
		if _, err := ParsePage(html); err == nil {
			t.Errorf("ParsePage(%s) error = nil", name)
		}
	}
}

func TestParseIndex(t *testing.T) {
	t.Parallel()

	index, err := ParseIndex(sampleIndex)
	if err != nil {
		t.Fatalf("ParseIndex() error = %v", err)
	}

	want := Index{
		"fermentis-safale-american-ale-us-05": {"American Ale", "american ale", "US-05"},
		"mangrove-jacks-uk-dark-ale-m03":      {"UK Dark Ale", "Newcastle Dark Ale Yeast", "uk dark ale", "M03"},
		"wyeast-koelsch":                      {"Kölsch", "koelsch", "kolsch"},
	}
	for slug, terms := range want {
		if !slices.Equal(index[slug], terms) {
			t.Errorf("ParseIndex()[%s] = %q, want %q", slug, index[slug], terms)
		}
	}

	if _, err := ParseIndex("<ul></ul>"); err == nil {
		t.Error("ParseIndex(no yeasts) error = nil")
	}
}

func TestPage_AddAltNames(t *testing.T) {
	t.Parallel()

	index, err := ParseIndex(sampleIndex)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		page Page
		want []string
	}{
		{Page{Slug: "fermentis-safale-american-ale-us-05", Name: "Safale American Ale", Product: "US-05"}, nil},
		{Page{Slug: "mangrove-jacks-uk-dark-ale-m03", Name: "UK Dark Ale", Product: "M03"},
			[]string{"Newcastle Dark Ale Yeast"}},
		{Page{Slug: "wyeast-koelsch", Name: "Kölsch"}, nil},
	}

	for _, tt := range tests {
		tt.page.AddAltNames(index[tt.page.Slug])
		if !slices.Equal(tt.page.AltNames, tt.want) {
			t.Errorf("AddAltNames(%s) = %q, want %q", tt.page.Slug, tt.page.AltNames, tt.want)
		}
	}
}

func TestPages_RoundTrip(t *testing.T) {
	t.Parallel()

	pages := samplePages()

	var sb strings.Builder
	if err := WritePages(&sb, pages); err != nil {
		t.Fatalf("WritePages() error = %v", err)
	}

	got, err := ParsePages(strings.NewReader(sb.String()))
	if err != nil {
		t.Fatalf("ParsePages() error = %v", err)
	}

	// WritePages sorts by slug.
	want := []Page{pages[1], pages[0], pages[2]}
	if !slices.EqualFunc(got, want, equalPages) {
		t.Errorf("ParsePages() = %+v, want %+v", got, want)
	}

	bad := []Page{{Slug: "x", AltNames: []string{"a, b"}}}
	if err := WritePages(&strings.Builder{}, bad); err == nil {
		t.Error("WritePages(comma in a name) error = nil")
	}

	if _, err := ParsePages(strings.NewReader("slug,name\nx,y\n")); err == nil {
		t.Error("ParsePages(wrong header) error = nil")
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	c, err := Build(samplePages(), nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if want := []string{"Fermentis", "Mangrove Jack's", "White Labs"}; !slices.Equal(c.Laboratories, want) {
		t.Errorf("Laboratories = %q, want %q", c.Laboratories, want)
	}

	if want := []string{"Ale", "Brett & Bacteria"}; !slices.Equal(c.Types, want) {
		t.Errorf("Types = %q, want %q", c.Types, want)
	}

	if len(c.Yeasts) != 3 || c.Yeasts[0].Slug != "fermentis-safale-english-ale-s-04" {
		t.Errorf("Yeasts = %+v, want 3 sorted by slug", c.Yeasts)
	}
}

func TestBuild_Yeasts(t *testing.T) {
	t.Parallel()

	c, err := Build(samplePages(), nil)
	if err != nil || len(c.Yeasts) != 3 {
		t.Fatalf("Build() = %+v, %v", c, err)
	}

	s04 := c.Yeasts[0]
	if s04.Form != "dry" || s04.Flocculation != "medium high" || s04.ToleranceABV != 0.098 ||
		s04.Tolerance != "" || s04.Attenuation != (Range{Valid: true, Min: 0.75, Max: 0.75}) ||
		s04.Temperature != (Range{Valid: true, Min: 12, Max: 25}) {
		t.Errorf("Build() S-04 = %+v", s04)
	}

	m03 := c.Yeasts[1]
	if m03.Tolerance != "very high" || !slices.Equal(m03.AltNames, []string{"Newcastle Dark Ale Yeast"}) {
		t.Errorf("Build() M03 = %+v", m03)
	}

	// The reversed range and the attenuation of 4% are left out.
	brevis := c.Yeasts[2]
	if brevis.Temperature.Valid || brevis.Attenuation.Valid || len(c.Dropped) != 2 {
		t.Errorf("Build() brevis = %+v, dropped %q", brevis, c.Dropped)
	}
}

func TestBuild_Errors(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*Page){
		"type":         func(p *Page) { p.Type = "mead" },
		"form":         func(p *Page) { p.Form = "Slant" },
		"flocculation": func(p *Page) { p.Flocculation = "Medium Hig" },
		"tolerance":    func(p *Page) { p.Tolerance = "Extreme" },
	}

	for name, edit := range tests {
		pages := samplePages()
		edit(&pages[0])

		if _, err := Build(pages, nil); err == nil {
			t.Errorf("Build(unknown %s) error = nil", name)
		}
	}

	pages := samplePages()
	pages[1].Slug = pages[0].Slug

	if _, err := Build(pages, nil); err == nil {
		t.Error("Build(repeated slug) error = nil")
	}
}

func TestReadOverrides(t *testing.T) {
	t.Parallel()

	const hdr = "slug,form,temperature_min_c,temperature_max_c,attenuation_min,attenuation_max," +
		"flocculation,alcohol_tolerance,alcohol_tolerance_abv\n"

	validCSV := hdr +
		"white-labs-wlp026,,19,21,70,75,,,\n" +
		"lallemand-lalvin-icv-d47,dry,,,NULL,NULL,,,15\n" +
		"escarpment-labs-spooky-saison,,25,30,,,low,high,\n" +
		"mangrove-jacks-cider-m02,,,,,,,,17.5\n"

	got, err := ReadOverrides(strings.NewReader(validCSV))
	if err != nil {
		t.Fatalf("ReadOverrides() error = %v", err)
	}

	wantWLP026 := Override{
		Temperature: Range{Valid: true, Min: 19, Max: 21},
		Attenuation: Range{Valid: true, Min: 0.7, Max: 0.75},
	}
	if got["white-labs-wlp026"] != wantWLP026 {
		t.Errorf("ReadOverrides()[wlp026] = %+v, want %+v", got["white-labs-wlp026"], wantWLP026)
	}

	wantD47 := Override{Form: "dry", ClearAttenuation: true, ToleranceABV: 0.15}
	if got["lallemand-lalvin-icv-d47"] != wantD47 {
		t.Errorf("ReadOverrides()[d47] = %+v, want %+v", got["lallemand-lalvin-icv-d47"], wantD47)
	}

	wantSpooky := Override{
		Temperature:  Range{Valid: true, Min: 25, Max: 30},
		Flocculation: "low",
		Tolerance:    "high",
	}
	if got["escarpment-labs-spooky-saison"] != wantSpooky {
		t.Errorf("ReadOverrides()[spooky] = %+v, want %+v", got["escarpment-labs-spooky-saison"], wantSpooky)
	}

	if got["mangrove-jacks-cider-m02"].ToleranceABV != 0.175 {
		t.Errorf("ReadOverrides()[m02].ToleranceABV = %v, want 0.175", got["mangrove-jacks-cider-m02"].ToleranceABV)
	}

	invalid := map[string]string{
		"wrong header":           "slug,form\na,dry\n",
		"bad slug":               hdr + "Bad_Slug,dry,,,,,,,\n",
		"duplicate slug":         hdr + "a,dry,,,,,,,\na,liquid,,,,,,,\n",
		"empty row":              hdr + "a,,,,,,,,\n",
		"unknown form":           hdr + "a,slant,,,,,,,\n",
		"unknown flocculation":   hdr + "a,,,,,,medium-high,,\n",
		"unknown tolerance":      hdr + "a,,,,,,,extreme,\n",
		"unpaired temp":          hdr + "a,,19,,,,,,\n",
		"reversed temp":          hdr + "a,,25,18,,,,,\n",
		"temp out of range":      hdr + "a,,-5,20,,,,,\n",
		"unpaired attenuation":   hdr + "a,,,,70,,,,\n",
		"half NULL attenuation":  hdr + "a,,,,NULL,75,,,\n",
		"reversed attenuation":   hdr + "a,,,,80,70,,,\n",
		"attenuation zero":       hdr + "a,,,,0,70,,,\n",
		"attenuation 100":        hdr + "a,,,,70,100,,,\n",
		"attenuation rounds 1.0": hdr + "a,,,,70,99.96,,,\n",
		"abv zero":               hdr + "a,,,,,,,,0\n",
		"abv 100":                hdr + "a,,,,,,,,100\n",
		"abv rounds 1.0":         hdr + "a,,,,,,,,99.96\n",
		"both tolerances":        hdr + "a,,,,,,,high,12\n",
	}

	for name, input := range invalid {
		if _, err := ReadOverrides(strings.NewReader(input)); err == nil {
			t.Errorf("ReadOverrides(%s) error = nil", name)
		}
	}
}

func TestBuild_Overrides(t *testing.T) {
	t.Parallel()

	overrides := map[string]Override{
		"fermentis-safale-english-ale-s-04": {
			Attenuation: Range{Valid: true, Min: 0.72, Max: 0.78},
			Tolerance:   "medium",
		},
		"mangrove-jacks-uk-dark-ale-m03": {
			Form:         "liquid",
			Flocculation: "medium",
			ToleranceABV: 0.09,
		},
		"white-labs-lactobacillus-brevis": {
			Temperature:      Range{Valid: true, Min: 21, Max: 32},
			ClearAttenuation: true,
		},
	}

	c, err := Build(samplePages(), overrides)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if c.Overridden != 3 {
		t.Errorf("Overridden = %d, want 3", c.Overridden)
	}

	if len(c.Dropped) != 0 {
		t.Errorf("Dropped = %q, want empty when invalid source fields are overridden", c.Dropped)
	}

	// Tolerance level override clears source ToleranceABV; attenuation becomes a distinct range.
	s04 := c.Yeasts[0]
	if s04.Attenuation != (Range{Valid: true, Min: 0.72, Max: 0.78}) ||
		s04.Tolerance != "medium" || s04.ToleranceABV != 0 {
		t.Errorf("Build() S-04 = %+v", s04)
	}

	// ToleranceABV override clears source Tolerance level.
	m03 := c.Yeasts[1]
	if m03.Form != "liquid" || m03.Flocculation != "medium" ||
		m03.Tolerance != "" || m03.ToleranceABV != 0.09 {
		t.Errorf("Build() M03 = %+v", m03)
	}

	// Reversed temperature fixed and 4% attenuation explicitly cleared to NULL.
	brevis := c.Yeasts[2]
	if brevis.Temperature != (Range{Valid: true, Min: 21, Max: 32}) || brevis.Attenuation.Valid {
		t.Errorf("Build() brevis = %+v", brevis)
	}

	if _, err := Build(samplePages(), map[string]Override{"no-such-yeast": {Form: "dry"}}); err == nil {
		t.Error("Build(unmatched override) error = nil")
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	c, err := Build(samplePages(), map[string]Override{
		"fermentis-safale-english-ale-s-04": {
			Attenuation: Range{Valid: true, Min: 0.72, Max: 0.78},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var sb strings.Builder
	if err := WriteSQL(&sb, c); err != nil {
		t.Fatalf("WriteSQL() error = %v", err)
	}

	got := sb.String()
	for _, want := range []string{
		"BEGIN;",
		"    (2, 'Mangrove Jack''s'),",
		"    (2, 'Brett & Bacteria');",
		"    ('fermentis-safale-english-ale-s-04', 'Safale English Ale', 1, 'S-04', 1, 'dry', 12, 25, " +
			"0.72, 0.78, 'medium high', NULL, 0.098, '{}', 'Clean.'),",
		"    ('mangrove-jacks-uk-dark-ale-m03', 'UK Dark Ale', 2, 'M03', 1, 'dry', 18, 22, " +
			nulls(3) + "'very high', NULL, ARRAY['Newcastle Dark Ale Yeast'], NULL),",
		"    ('white-labs-lactobacillus-brevis', 'Lactobacillus brevis', 3, NULL, 2, 'liquid', " +
			nulls(7) + "'{}', NULL);",
		"COMMIT;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("WriteSQL() lacks %q", want)
		}
	}
}

// samplePages returns M03, with an alternative name and a tolerance level;
// S-04, with a tolerance in percent; and a bacteria with a reversed range
// and an attenuation of 4%.
func samplePages() []Page {
	return []Page{
		{
			Slug: "mangrove-jacks-uk-dark-ale-m03", Type: "ale", Laboratory: "Mangrove Jack's",
			Name: "UK Dark Ale", Product: "M03", Form: "Dry", Tolerance: "Very High",
			TemperatureMin: "18.0", TemperatureMax: "22.0", AltNames: []string{"Newcastle Dark Ale Yeast"},
		},
		{
			Slug: "fermentis-safale-english-ale-s-04", Type: "ale", Laboratory: "Fermentis",
			Name: "Safale English Ale", Product: "S-04", Form: "Dry", Attenuation: "75.0",
			Flocculation: "Medium-High", TolerancePercent: "9.8", TemperatureMin: "12.0",
			TemperatureMax: "25.0", Description: "Clean.",
		},
		{
			Slug: "white-labs-lactobacillus-brevis", Type: "brett-bacteria", Laboratory: "White Labs",
			Name: "Lactobacillus brevis", Form: "Liquid", Attenuation: "4.0",
			TemperatureMin: "32.0", TemperatureMax: "21.0",
		},
	}
}

func us05Page() string {
	return page("ale", "fermentis-safale-american-ale-us-05",
		`Fermentis · Safale American Ale <small class="text-muted">US-05</small>`,
		detail("Form", "Dry")+detail("Attenuation", "81.0%")+detail("Flocculation", "Medium")+
			detail("Tolerance", "Low")+temperature("12.0", "25.0"),
		`<div class="detail-long-description">
                <p>The <em>Safale US-05</em> is a dry yeast.</p>

<p>It suits <a href="/styles/x/">IPAs</a>.</p>
            </div>`)
}

// page mimics a yeast page of beer-analytics: its URL, title, details and
// profile.
func page(kind, slug, title, details, profile string) string {
	return `<meta property="og:url" content="https://www.beer-analytics.com/yeasts/` + kind + "/" + slug + `/">
<h1>` + title + `</h1>
<dl class="detail-info">
<dt>Recipes:</dt>
<dd>202,767</dd>
` + details + `
</dl>
<section id="profile">` + profile + "</section>\n"
}

func detail(name, value string) string {
	return "<dt>" + name + ":</dt>\n            <dd>" + value + "</dd>\n"
}

func temperature(lo, hi string) string {
	return `<dt>Temperature:</dt>
            <dd class="cursor-help" title="53.5&nbsp;&ndash;&nbsp;77.0°F">
                ` + lo + "&nbsp;&ndash;&nbsp;" + hi + `°C
            </dd>
`
}

// nulls returns n NULL values, each followed by a comma.
func nulls(n int) string {
	return strings.Repeat("NULL, ", n)
}

func equalPages(a, b Page) bool {
	altA, altB := a.AltNames, b.AltNames
	a.AltNames, b.AltNames = nil, nil

	return slices.Equal(altA, altB) && fmt.Sprint(a) == fmt.Sprint(b)
}
