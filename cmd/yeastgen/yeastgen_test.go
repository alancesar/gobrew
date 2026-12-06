package main

import (
	"strings"
	"testing"
)

const (
	// samplePage mimics BrewUnited's page: a header row, codes before and
	// after the name, Danstar and Lalvin names, a row without notes and a
	// laboratory missing from yeasts.csv.
	samplePage = `<table>
<tr class="headrow"><td><b>Name</b></td><td><b>Lab</b></td><td><b>Type</b></td><td><b>Form</b></td><td><b>Temp</b></td><td><b>Attenuation</b></td><td><b>Flocculation</b></td><td><b>Notes</b></td></tr>
<tr class="row1" valign="top"><td>WLP001 California Ale</td><td><a href = "http://www.whitelabs.com/" target="_blank">White Labs</a></td><td>Ale</td><td>Liquid</td><td>68&deg;F - 73&deg;F</td><td>76.5%</td><td>High</td><td>Very clean flavor.  Accentuates hop flavor
Versatile.<br><br><b>Best for:</b> American Style Ales, Pale Ales<br><br></td></tr>
<tr class="row2" valign="top"><td>Nottingham Ale Yeast</td><td>White Labs</td><td>Ale</td><td>Liquid</td><td>32&deg;F - 32&deg;F</td><td>77.5%</td><td></td><td><br><br></td></tr>
<tr class="row1" valign="top"><td>Array Northeast Ale ECY29</td><td>East Coast Yeast</td><td>Ale</td><td>Liquid</td><td>65&deg;F - 70&deg;F</td><td>82.0%</td><td>Medium Hig</td><td>Hazy.<br><br></td></tr>
<tr class="row2" valign="top"><td>D-47 Lalvin D-47</td><td>Lallemand - Lal</td><td>Wine</td><td>Dry</td><td>50&deg;F - 86&deg;F</td><td>75.0%</td><td>High</td><td>White wines.<br><br></td></tr>
<tr class="row1" valign="top"><td>- Nottingham</td><td>Danstar</td><td>Ale</td><td>Dry</td><td>57&deg;F - 70&deg;F</td><td>75.0%</td><td>High</td><td>Neutral.<br><br></td></tr>
<tr class="row2" valign="top"><td>CL-0010 American Microbrewery Ale #1</td><td>Brewtek</td><td>Ale</td><td>Liquid</td><td>56&deg;F - 72&deg;F</td><td>74.5%</td><td>Medium</td><td>Gone.<br><br></td></tr>
</table>`

	// sampleCSV mimics yeasts.csv: a brand, alternative names, a code in
	// the name, a tolerance in percent and invalid values.
	sampleCSV = `name;alt_names;alt_names_extra;lab;alt_lab;brand;alt_brand;product_id;alt_product_id;type;form;tolerance;tolerance_percent;flocculation;attenuation;min_temperature;max_temperature
California Ale;;;White Labs;White Lab;;;WLP001;;ale;liquid;high;;medium;76.5;20;23
Northeast Ale;;;East Coast Yeast;ECY;;;ECY29;;ale;liquid;;;high ;81;18;21
Lalvin ICV D47;;;Lallemand;;Lalvin;;;;wine-cider;liquid;high;;medium;95;15;30
Nottingham Ale;Nottingham High Performance Ale Yeast;Nottingham, Nottingham Yeast;Lallemand;Danstar;LalBrew;;;;ale;dry;medium;;high;80;10;22
English Ale;;;Fermentis;;Safale;Saf Ale;S-04;;ale;dry;;9.75;medium-high;75;12;25
Premium Bitter Ale;;;White Labs;White Lab;;;WLP026;;ale;liquid;medium;;medium;72.5;19;16
Lactobacillus brevis;;;The Yeast Bay;TYB;;;WLP4681;;brett-bacteria;liquid;;;;4;21;32
Kölsch;;;Wyeast;;;;2565;;ale;liquid;;;low;75;13;21
`
)

func TestParse(t *testing.T) {
	t.Parallel()

	rows, err := Parse(samplePage)
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 6 {
		t.Fatalf("got %d rows, want 6", len(rows))
	}

	want := Row{
		Name:         "WLP001 California Ale",
		Laboratory:   "White Labs",
		Type:         "Ale",
		Form:         "Liquid",
		Temperature:  "68°F - 73°F",
		Attenuation:  "76.5%",
		Flocculation: "High",
		Description:  "Very clean flavor. Accentuates hop flavor Versatile.",
		BestFor:      "American Style Ales, Pale Ales",
	}
	if rows[0] != want {
		t.Errorf("got %+v, want %+v", rows[0], want)
	}
}

func TestNewNote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		row  Row
		want Note
	}{
		{Row{Name: "WLP090 San Diego Super Yeast WLP090", Laboratory: "White Labs"},
			Note{Laboratory: "White Labs", Product: "WLP090", Name: "San Diego Super Yeast"}},
		{Row{Name: "Array Northeast Ale ECY29", Laboratory: "East Coast Yeast"},
			Note{Laboratory: "East Coast Yeast", Product: "ECY29", Name: "Northeast Ale"}},
		{Row{Name: "71B-1122 Lalvin 71B-1122", Laboratory: "Lallemand - Lal"},
			Note{Laboratory: "Lallemand", Product: "71B", Name: "Lalvin"}},
		{Row{Name: "- Munuch", Laboratory: "Lallemand"},
			Note{Laboratory: "Lallemand", Name: "Munich Classic Wheat Beer"}},
		{Row{Name: "1450 Denny's Favorite 50", Laboratory: "Wyeast"},
			Note{Laboratory: "Wyeast", Product: "1450", Name: "Denny's Favorite 50"}},
	}

	for _, tt := range tests {
		if got := NewNote(tt.row); got != tt.want {
			t.Errorf("NewNote(%s) = %+v, want %+v", tt.row.Name, got, tt.want)
		}
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	c := build(t)

	yeasts := make(map[string]Yeast, len(c.Yeasts))
	for _, y := range c.Yeasts {
		yeasts[y.Slug] = y
	}

	tests := []Yeast{
		{
			Slug: "white-labs-wlp001-california-ale", Name: "California Ale", Laboratory: "White Labs",
			Product: "WLP001", Type: "Ale", Form: "liquid", Temperature: Range{Valid: true, Min: 20, Max: 23},
			Attenuation: 0.765, Flocculation: "medium", Tolerance: "high",
			Description: "Very clean flavor. Accentuates hop flavor Versatile.",
			BestFor:     "American Style Ales, Pale Ales",
		},
		{
			Slug: "east-coast-yeast-ecy29-northeast-ale", Name: "Northeast Ale", Laboratory: "East Coast Yeast",
			Product: "ECY29", Type: "Ale", Form: "liquid", Temperature: Range{Valid: true, Min: 18, Max: 21},
			Attenuation: 0.81, Flocculation: "high", Description: "Hazy.",
		},
		{
			Slug: "lallemand-lalvin-icv-d47", Name: "Lalvin ICV D47", Laboratory: "Lallemand", Brand: "Lalvin",
			Type: "Wine & Cider", Form: "liquid", Temperature: Range{Valid: true, Min: 15, Max: 30},
			Attenuation: 0.95, Flocculation: "medium", Tolerance: "high", Description: "White wines.",
		},
		{
			Slug: "lallemand-nottingham-ale", Name: "Nottingham Ale", Laboratory: "Lallemand", Brand: "LalBrew",
			Type: "Ale", Form: "dry", Temperature: Range{Valid: true, Min: 10, Max: 22},
			Attenuation: 0.8, Flocculation: "high", Tolerance: "medium", Description: "Neutral.",
		},
		{
			Slug: "fermentis-s-04-english-ale", Name: "English Ale", Laboratory: "Fermentis", Brand: "Safale",
			Product: "S-04", Type: "Ale", Form: "dry", Temperature: Range{Valid: true, Min: 12, Max: 25},
			Attenuation: 0.75, Flocculation: "medium high", ToleranceABV: 0.0975,
		},
		{
			Slug: "white-labs-wlp026-premium-bitter-ale", Name: "Premium Bitter Ale", Laboratory: "White Labs",
			Product: "WLP026", Type: "Ale", Form: "liquid", Attenuation: 0.725, Flocculation: "medium",
			Tolerance: "medium",
		},
		{
			Slug: "the-yeast-bay-wlp4681-lactobacillus-brevis", Name: "Lactobacillus brevis",
			Laboratory: "The Yeast Bay", Product: "WLP4681", Type: "Brett & Bacteria", Form: "liquid",
			Temperature: Range{Valid: true, Min: 21, Max: 32},
		},
		{
			Slug: "wyeast-2565-kolsch", Name: "Kölsch", Laboratory: "Wyeast", Product: "2565", Type: "Ale",
			Form: "liquid", Temperature: Range{Valid: true, Min: 13, Max: 21}, Attenuation: 0.75,
			Flocculation: "low",
		},
	}

	if len(c.Yeasts) != len(tests) {
		t.Errorf("got %d yeasts, want %d", len(c.Yeasts), len(tests))
	}

	for _, want := range tests {
		if got := yeasts[want.Slug]; got != want {
			t.Errorf("%s:\n got %+v\nwant %+v", want.Slug, got, want)
		}
	}

	if len(c.Dropped) != 2 {
		t.Errorf("dropped: got %v, want the reversed temperature and the 4%% attenuation", c.Dropped)
	}

	// The note without text is skipped; Brewtek is not in yeasts.csv.
	if len(c.Unmatched) != 1 || c.Unmatched[0].Laboratory != "Brewtek" {
		t.Errorf("unmatched: got %+v, want the Brewtek note", c.Unmatched)
	}

	wantTypes := "Ale,Brett & Bacteria,Wine & Cider"
	if got := strings.Join(c.Types, ","); got != wantTypes {
		t.Errorf("types: got %s, want %s", got, wantTypes)
	}
}

func TestBuild_SuffixesSlugs(t *testing.T) {
	t.Parallel()

	row := CSVRow{Name: "Real Ale", Laboratory: "Crossmyloof Brew", Type: "ale", Form: "dry"}

	c, err := Build([]CSVRow{row, row}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got := strings.Join(c.Suffixed, ","); got != "crossmyloof-brew-real-ale-2" {
		t.Errorf("suffixed: got %s", got)
	}
}

func TestBuild_RejectsUnknownValues(t *testing.T) {
	t.Parallel()

	valid := CSVRow{Name: "California Ale", Laboratory: "White Labs", Type: "ale", Form: "liquid"}

	tests := map[string]func(*CSVRow){
		"type":         func(r *CSVRow) { r.Type = "mead" },
		"form":         func(r *CSVRow) { r.Form = "slurry" },
		"flocculation": func(r *CSVRow) { r.Flocculation = "sticky" },
		"tolerance":    func(r *CSVRow) { r.Tolerance = "huge" },
	}

	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			row := valid
			change(&row)

			if _, err := Build([]CSVRow{row}, nil); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestParseCSV_RejectsHeader(t *testing.T) {
	t.Parallel()

	if _, err := ParseCSV(strings.NewReader("name;lab\nA;B\n")); err == nil {
		t.Error("want an error")
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	c := Catalog{
		Laboratories: []string{"Fermentis"},
		Types:        []string{"Ale"},
		Yeasts: []Yeast{{
			Slug: "fermentis-s-04-english-ale", Name: "English Ale", Laboratory: "Fermentis", Brand: "Safale",
			Product: "S-04", Type: "Ale", Form: "dry", ToleranceABV: 0.0975, Description: "Brewer's yeast.",
		}},
	}

	var sb strings.Builder
	if err := WriteSQL(&sb, c); err != nil {
		t.Fatal(err)
	}

	values := []string{
		"'fermentis-s-04-english-ale'", "'English Ale'", "1", "'Safale'", "'S-04'", "1", "'dry'",
		"NULL", "NULL", "NULL", "NULL", "NULL", "NULL", "0.0975", "'Brewer''s yeast.'", "NULL",
	}

	want := "    (" + strings.Join(values, ", ") + ");\n"
	if !strings.Contains(sb.String(), want) {
		t.Errorf("missing row %q in:\n%s", want, sb.String())
	}
}

func build(t *testing.T) Catalog {
	t.Helper()

	rows, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}

	page, err := Parse(samplePage)
	if err != nil {
		t.Fatal(err)
	}

	notes := make([]Note, len(page))
	for i, r := range page {
		notes[i] = NewNote(r)
	}

	c, err := Build(rows, notes)
	if err != nil {
		t.Fatal(err)
	}

	return c
}
