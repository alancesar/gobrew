package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

const (
	sampleHTML = `<table>
<thead><tr><th>Fermentable</th><th>Country</th><th>Category</th><th>Type</th><th>Color</th><th>PPG</th><th>Recipes</th></tr></thead>
<tbody>
<tr><td><a href='/fermentables/agrria-pale-ale-malt/'>Agrária - Pale Ale Malt</a></td><td class='desktop-only'><i class="br flag"></i> Brazil </td><td>Grain</td><td class='desktop-only'>Base malt</td><td class='color-cell desktop-only left aligned'>3 &#176;L <div class='batchcolor'></div></td><td>36</td><td style='text-align:right;'>1,740</td></tr>
<tr><td><a href='/fermentables/apricot-(dried)/'>Apricot (dried)</a></td><td class='desktop-only'>  </td><td>Fruit</td><td class='desktop-only'>Fruit</td><td class='color-cell'>0 &#176;L </td><td>17.9</td><td style='text-align:right;'>42</td></tr>
<tr><td><a href='/fermentables/great-western-crystal-40/'>Great Western  - Crystal 40 &amp; Co</a></td><td class='desktop-only'> United States </td><td>Grain</td><td class='desktop-only'>Crystal malt</td><td class='color-cell'>40 &#176;L</td><td>34.5</td><td style='text-align:right;'>15</td></tr>
</tbody>
</table>`
)

func TestParsePagesHTML(t *testing.T) {
	t.Parallel()

	pages, err := ParsePagesHTML(sampleHTML)
	if err != nil {
		t.Fatalf("ParsePagesHTML() error = %v", err)
	}

	want := []Page{
		{
			Slug: "agrria-pale-ale-malt", Name: "Agrária - Pale Ale Malt", Country: "Brazil",
			Category: "Grain", Type: "Base malt", Color: "3", PPG: "36", Recipes: "1740",
		},
		{
			Slug: "apricot-(dried)", Name: "Apricot (dried)", Country: "",
			Category: "Fruit", Type: "Fruit", Color: "0", PPG: "17.9", Recipes: "42",
		},
		{
			Slug: "great-western-crystal-40", Name: "Great Western - Crystal 40 & Co", Country: "United States",
			Category: "Grain", Type: "Crystal malt", Color: "40", PPG: "34.5", Recipes: "15",
		},
	}

	if !slices.Equal(pages, want) {
		t.Errorf("ParsePagesHTML() = %+v, want %+v", pages, want)
	}

	for name, doc := range map[string]string{
		"no table":    "<div>empty</div>",
		"empty tbody": "<table><tbody></tbody></table>",
		"bad cells":   "<table><tbody><tr><td>only one</td></tr></tbody></table>",
		"no link":     "<table><tbody><tr><td>Name</td><td></td><td>Grain</td><td>Base malt</td><td>2 °L</td><td>37</td><td>1</td></tr></tbody></table>",
	} {
		if _, err := ParsePagesHTML(doc); err == nil {
			t.Errorf("ParsePagesHTML(%s) error = nil", name)
		}
	}
}

func TestPagesCSV(t *testing.T) {
	t.Parallel()

	in := []Page{
		{Slug: "b-malt", Name: "B Malt", Country: "Spain", Category: "Grain", Type: "Base malt", Color: "3", PPG: "37", Recipes: "10"},
		{Slug: "a-malt", Name: "A's Malt", Country: "", Category: "Sugar", Type: "Sugar", Color: "0", PPG: "45", Recipes: "2"},
	}

	var buf bytes.Buffer
	if err := WritePages(&buf, in); err != nil {
		t.Fatalf("WritePages() error = %v", err)
	}

	got, err := ParsePages(&buf)
	if err != nil {
		t.Fatalf("ParsePages() error = %v", err)
	}

	want := []Page{in[1], in[0]}
	if !slices.Equal(got, want) {
		t.Errorf("round-trip = %+v, want %+v", got, want)
	}

	if _, err := ParsePages(strings.NewReader("wrong,header\n")); err == nil {
		t.Error("ParsePages(wrong header) error = nil")
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	pages := []Page{
		{
			Slug: "apricot-(dried)", Name: "Apricot (dried)", Country: "",
			Category: "Fruit", Type: "Fruit", Color: "0", PPG: "17.9",
		},
		{
			Slug: "coopers-pale-ale-kit", Name: "Coopers - Pale Ale kit", Country: "Australia",
			Category: "", Type: "Base malt", Color: "4", PPG: "35",
		},
		{
			Slug: "ny-red-winter-wheat", Name: "NY Red Winter Wheat", Country: "United States",
			Category: "Grain", Type: "Base malt", Color: "2", PPG: "35.499",
		},
		{
			Slug: "thai-ginger", Name: "Thai Ginger", Country: "United States",
			Category: "Sugar", Type: "Sugar", Color: "7", PPG: "1.032",
		},
		{
			Slug: "tomato", Name: "Tomato", Country: "",
			Category: "Fruit", Type: "Fruit", Color: "0", PPG: "1.25",
		},
	}

	c, err := Build(pages)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	want := []Fermentable{
		{Slug: "apricot-dried", Name: "Apricot (dried)", Category: "Fruit", Type: "Fruit", Country: "", Color: 0, PPG: 17.9},
		{Slug: "coopers-pale-ale-kit", Name: "Coopers - Pale Ale kit", Category: "Liquid Extract", Type: "Extract", Country: "AUS", Color: 4, PPG: 35},
		{Slug: "ny-red-winter-wheat", Name: "NY Red Winter Wheat", Category: "Grain", Type: "Base malt", Country: "USA", Color: 2, PPG: 35.5},
		{Slug: "tomato", Name: "Tomato", Category: "Fruit", Type: "Fruit", Country: "", Color: 0, PPG: 1.25},
	}

	if !slices.Equal(c.Fermentables, want) {
		t.Errorf("Build().Fermentables = %+v, want %+v", c.Fermentables, want)
	}

	if len(c.Dropped) != 1 || !strings.Contains(c.Dropped[0], "thai-ginger") {
		t.Errorf("Build().Dropped = %q, want thai-ginger", c.Dropped)
	}
}

func TestBuild_AccentedSlugs(t *testing.T) {
	t.Parallel()

	pages := []Page{
		{
			Slug: "agrria-pale-ale-malt", Name: "Agrária - Pale Ale Malt", Country: "Brazil",
			Category: "Grain", Type: "Base malt", Color: "3", PPG: "36",
		},
		{
			Slug: "canada-malting-qubcoise-malt", Name: "Canada Malting - QUÉBÉCOISE MALT", Country: "Canada",
			Category: "Grain", Type: "Base malt", Color: "2", PPG: "37",
		},
		{
			Slug: "candi-syrup-belgian-candi-syrup-brun-fonc-", Name: "Candi Syrup - Belgian Candi Syrup - Brun Foncé", Country: "Belgium",
			Category: "Sugar", Type: "Sugar", Color: "12", PPG: "32",
		},
		{
			Slug: "candi-syrup-belgian-candi-syrup-brun-l-ger", Name: "Candi Syrup - Belgian Candi Syrup - Brun Léger", Country: "Belgium",
			Category: "Sugar", Type: "Sugar", Color: "5", PPG: "32",
		},
		{
			Slug: "castle-malting-ch-teau-abbey", Name: "Castle Malting - Château Abbey", Country: "Belgium",
			Category: "Grain", Type: "Crystal malt", Color: "18", PPG: "33",
		},
		{
			Slug: "castle-malting-ch-teau-cara-gold", Name: "Castle Malting - Château Cara Gold", Country: "Belgium",
			Category: "Grain", Type: "Crystal malt", Color: "45", PPG: "34",
		},
		{
			Slug: "castle-malting-chateau-cara-gold", Name: "Castle Malting - Chateau Cara Gold", Country: "Belgium",
			Category: "Fruit", Type: "Crystal malt", Color: "45", PPG: "35.8",
		},
		{
			Slug: "castle-malting-chteau-biscuit", Name: "Castle Malting - Château Biscuit", Country: "Belgium",
			Category: "Grain", Type: "Specialty malt", Color: "17", PPG: "35",
		},
		{
			Slug: "german-k-lsch", Name: "Kölsch", Country: "Germany",
			Category: "Grain", Type: "Base malt", Color: "4", PPG: "37",
		},
		{
			Slug: "innomalt-ble-rouge-malt-(red-wheat-malt)", Name: "Innomalt - Ble Rouge Malté (Red Wheat Malt)", Country: "Canada",
			Category: "Grain", Type: "Base malt", Color: "3", PPG: "36",
		},
		{
			Slug: "les-maltiers-malt-de-bl", Name: "Les Maltiers - Malt de Blé", Country: "France",
			Category: "Grain", Type: "Base malt", Color: "2", PPG: "37",
		},
		{
			Slug: "les-maltiers-miserable-fish-malt-mlanodin", Name: "Les Maltiers - Miserable Fish – Malt Mélanoïdin", Country: "France",
			Category: "Grain", Type: "Specialty malt", Color: "30", PPG: "35",
		},
		// Non-ASCII symbols that are not accented letters must not alter existing slugs.
		{
			Slug: "bsg-belgian-candi-sugar-light-(0l)", Name: "BSG - Belgian Candi Sugar - Light (0°L)", Country: "Belgium",
			Category: "Sugar", Type: "Sugar", Color: "0", PPG: "36",
		},
		{
			Slug: "red-shed-biscuit-(18-l)", Name: "Red shed - Biscuit (18 ºL)", Country: "Canada",
			Category: "Grain", Type: "Specialty malt", Color: "18", PPG: "35",
		},
		{
			Slug: "stone-path-malt-noreast-pale", Name: "Stone Path Malt - Nor’East Pale", Country: "United States",
			Category: "Grain", Type: "Base malt", Color: "2", PPG: "37",
		},
	}

	c, err := Build(pages)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	got := make(map[string]string, len(c.Fermentables))
	for _, f := range c.Fermentables {
		got[f.Name] = f.Slug
	}

	want := map[string]string{
		"Agrária - Pale Ale Malt":                         "agraria-pale-ale-malt",
		"Canada Malting - QUÉBÉCOISE MALT":                "canada-malting-quebecoise-malt",
		"Candi Syrup - Belgian Candi Syrup - Brun Foncé":  "candi-syrup-belgian-candi-syrup-brun-fonce",
		"Candi Syrup - Belgian Candi Syrup - Brun Léger":  "candi-syrup-belgian-candi-syrup-brun-leger",
		"Castle Malting - Château Abbey":                  "castle-malting-chateau-abbey",
		"Castle Malting - Château Cara Gold":              "castle-malting-chateau-cara-gold",
		"Castle Malting - Chateau Cara Gold":              "castle-malting-chateau-cara-gold-0",
		"Castle Malting - Château Biscuit":                "castle-malting-chateau-biscuit",
		"Kölsch":                                          "german-kolsch",
		"Innomalt - Ble Rouge Malté (Red Wheat Malt)":     "innomalt-ble-rouge-malte-red-wheat-malt",
		"Les Maltiers - Malt de Blé":                      "les-maltiers-malt-de-ble",
		"Les Maltiers - Miserable Fish – Malt Mélanoïdin": "les-maltiers-miserable-fish-malt-melanoidin",
		"BSG - Belgian Candi Sugar - Light (0°L)":         "bsg-belgian-candi-sugar-light-0l",
		"Red shed - Biscuit (18 ºL)":                      "red-shed-biscuit-18-l",
		"Stone Path Malt - Nor’East Pale":                 "stone-path-malt-noreast-pale",
	}

	for name, wantSlug := range want {
		if got[name] != wantSlug {
			t.Errorf("slug(%q) = %q, want %q", name, got[name], wantSlug)
		}
	}
}

func TestBuild_Errors(t *testing.T) {
	t.Parallel()

	base := Page{
		Slug: "pale-malt", Name: "Pale Malt", Country: "Spain",
		Category: "Grain", Type: "Base malt", Color: "2", PPG: "37",
	}

	cases := map[string][]Page{
		"unknown country":  {{Slug: "a", Name: "A", Country: "Mars", Category: "Grain", Type: "Base malt", Color: "2", PPG: "37"}},
		"unknown category": {{Slug: "a", Name: "A", Country: "Spain", Category: "Herb", Type: "Base malt", Color: "2", PPG: "37"}},
		"unknown type":     {{Slug: "a", Name: "A", Country: "Spain", Category: "Grain", Type: "Magic", Color: "2", PPG: "37"}},
		"negative color":   {{Slug: "a", Name: "A", Country: "Spain", Category: "Grain", Type: "Base malt", Color: "-1", PPG: "37"}},
		"invalid ppg":      {{Slug: "a", Name: "A", Country: "Spain", Category: "Grain", Type: "Base malt", Color: "2", PPG: "bad"}},
		"repeated slug":    {base, base},
		"empty name":       {{Slug: "a", Name: "", Country: "", Category: "Grain", Type: "Base malt", Color: "2", PPG: "37"}},
		"invalid slug":     {{Slug: "---", Name: "A", Country: "Spain", Category: "Grain", Type: "Base malt", Color: "2", PPG: "37"}},
	}

	for name, pages := range cases {
		if _, err := Build(pages); err == nil {
			t.Errorf("Build(%s) error = nil", name)
		}
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	c := Catalog{
		Fermentables: []Fermentable{
			{Slug: "bob-s-oats", Name: "Bob's Oats", Category: "Adjunct", Type: "Raw", Country: "", Color: 1, PPG: 33},
			{Slug: "malta-pilsen", Name: "Malta Pilsen", Category: "Grain", Type: "Base malt", Country: "ESP", Color: 2, PPG: 37},
		},
	}

	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		t.Fatalf("WriteSQL() error = %v", err)
	}

	sql := buf.String()
	for _, want := range []string{
		"BEGIN;",
		"INSERT INTO fermentable (slug, name, category_id, type_id, country, color, ppg) VALUES",
		"('bob-s-oats', 'Bob''s Oats', (SELECT id FROM fermentable_category WHERE name = 'Adjunct'), (SELECT id FROM fermentable_type WHERE name = 'Raw'), NULL, 1, 33),",
		"('malta-pilsen', 'Malta Pilsen', (SELECT id FROM fermentable_category WHERE name = 'Grain'), (SELECT id FROM fermentable_type WHERE name = 'Base malt'), 'ESP', 2, 37);",
		"COMMIT;",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("WriteSQL() missing %q in:\n%s", want, sql)
		}
	}
}
