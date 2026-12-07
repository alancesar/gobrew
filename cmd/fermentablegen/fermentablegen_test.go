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
