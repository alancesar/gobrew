package main

import (
	"strings"
	"testing"
)

const (
	// sample mimics the source page: a header row, codes before and after
	// the name, a placeholder temperature, a Lalvin name, a cut-short
	// flocculation level and two copies of one yeast, one without notes.
	sample = `<table>
<tr class="headrow"><td><b>Name</b></td><td><b>Lab</b></td><td><b>Type</b></td><td><b>Form</b></td><td><b>Temp</b></td><td><b>Attenuation</b></td><td><b>Flocculation</b></td><td><b>Notes</b></td></tr>
<tr class="row1" valign="top"><td>WLP001 California Ale</td><td><a href = "http://www.whitelabs.com/" target="_blank">White Labs</a></td><td>Ale</td><td>Liquid</td><td>68&deg;F - 73&deg;F</td><td>76.5%</td><td>High</td><td>Very clean flavor.  Accentuates hop flavor
Versatile.<br><br><b>Best for:</b> American Style Ales, Pale Ales<br><br></td></tr>
<tr class="row2" valign="top"><td>Nottingham Ale Yeast</td><td>White Labs</td><td>Ale</td><td>Liquid</td><td>32&deg;F - 32&deg;F</td><td>77.5%</td><td></td><td><br><br></td></tr>
<tr class="row1" valign="top"><td>Array Northeast Ale ECY29</td><td>East Coast Yeast</td><td>Ale</td><td>Liquid</td><td>65&deg;F - 70&deg;F</td><td>82.0%</td><td>Medium Hig</td><td><br><br></td></tr>
<tr class="row2" valign="top"><td>K1V-1116 Lalvin - K1V-1116</td><td>Lallemand - Lal</td><td>Wine</td><td>Dry</td><td>59&deg;F - 86&deg;F</td><td>75.0%</td><td>Medium</td><td>Wine.<br><br></td></tr>
<tr class="row1" valign="top"><td>WLP860 Munich Helles</td><td>White Labs</td><td>Ale</td><td>Liquid</td><td>48&deg;F - 52&deg;F</td><td>70.0%</td><td>Medium</td><td><br><br></td></tr>
<tr class="row2" valign="top"><td>1318 London Ale III 1318</td><td>Wyeast</td><td>Ale</td><td>Liquid</td><td>64&deg;F - 74&deg;F</td><td>73.0%</td><td>High</td><td><br><br></td></tr>
<tr class="row1" valign="top"><td>1318 London Ale III</td><td>Wyeast</td><td>Ale</td><td>Liquid</td><td>64&deg;F - 74&deg;F</td><td>73.0%</td><td>High</td><td>Light, fruity.<br><br></td></tr>
<tr class="row2" valign="top"><td>- Munuch</td><td>Lallemand</td><td>Wheat</td><td>Dry</td><td>65&deg;F - 71&deg;F</td><td>70.0%</td><td>Medium</td><td><br><br></td></tr>
</table>`
)

func TestParse(t *testing.T) {
	t.Parallel()

	rows, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 8 {
		t.Fatalf("got %d rows, want 8", len(rows))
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

func TestBuild(t *testing.T) {
	t.Parallel()

	rows, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}

	c, err := Build(rows)
	if err != nil {
		t.Fatal(err)
	}

	if c.Duplicates != 1 {
		t.Errorf("got %d duplicates, want 1", c.Duplicates)
	}

	yeasts := make(map[string]Yeast, len(c.Yeasts))
	for _, y := range c.Yeasts {
		yeasts[y.Slug] = y
	}

	tests := []struct {
		slug string
		want Yeast
	}{
		{"white-labs-wlp001-california-ale", Yeast{
			Name: "California Ale", Laboratory: "White Labs", Product: "WLP001", Type: "Ale", Form: "liquid",
			Temperature: Range{Valid: true, Min: 20, Max: 22.8}, Attenuation: 0.765, Flocculation: "high",
			Description: "Very clean flavor. Accentuates hop flavor Versatile.",
			BestFor:     "American Style Ales, Pale Ales",
		}},
		{"white-labs-nottingham-ale-yeast", Yeast{
			Name: "Nottingham Ale Yeast", Laboratory: "White Labs", Type: "Ale", Form: "liquid",
			Attenuation: 0.775,
		}},
		{"east-coast-yeast-ecy29-northeast-ale", Yeast{
			Name: "Northeast Ale", Laboratory: "East Coast Yeast", Product: "ECY29", Type: "Ale", Form: "liquid",
			Temperature: Range{Valid: true, Min: 18.3, Max: 21.1}, Attenuation: 0.82, Flocculation: "medium",
		}},
		{"lalvin-k1v-1116", Yeast{
			Name: "K1V-1116", Laboratory: "Lalvin", Product: "K1V-1116", Type: "Wine", Form: "dry",
			Temperature: Range{Valid: true, Min: 15, Max: 30}, Attenuation: 0.75, Flocculation: "medium",
			Description: "Wine.",
		}},
		{"white-labs-wlp860-munich-helles", Yeast{
			Name: "Munich Helles", Laboratory: "White Labs", Product: "WLP860", Type: "Lager", Form: "liquid",
			Temperature: Range{Valid: true, Min: 8.9, Max: 11.1}, Attenuation: 0.7, Flocculation: "medium",
		}},
		{"wyeast-1318-london-ale-iii", Yeast{
			Name: "London Ale III", Laboratory: "Wyeast", Product: "1318", Type: "Ale", Form: "liquid",
			Temperature: Range{Valid: true, Min: 17.8, Max: 23.3}, Attenuation: 0.73, Flocculation: "high",
			Description: "Light, fruity.",
		}},
		{"lallemand-munich", Yeast{
			Name: "Munich", Laboratory: "Lallemand", Type: "Wheat", Form: "dry",
			Temperature: Range{Valid: true, Min: 18.3, Max: 21.7}, Attenuation: 0.7, Flocculation: "medium",
		}},
	}

	if len(c.Yeasts) != len(tests) {
		t.Errorf("got %d yeasts, want %d", len(c.Yeasts), len(tests))
	}

	for _, tt := range tests {
		tt.want.Slug = tt.slug
		if got := yeasts[tt.slug]; got != tt.want {
			t.Errorf("%s:\n got %+v\nwant %+v", tt.slug, got, tt.want)
		}
	}

	wantLabs := "East Coast Yeast,Lallemand,Lalvin,White Labs,Wyeast"
	if got := strings.Join(c.Laboratories, ","); got != wantLabs {
		t.Errorf("laboratories: got %s, want %s", got, wantLabs)
	}
}

func TestBuild_SuffixesSlugs(t *testing.T) {
	t.Parallel()

	row := Row{
		Name: "Belle Saison", Laboratory: "Danstar", Type: "Ale", Form: "Dry",
		Temperature: "63°F - 77°F", Attenuation: "80.0%", Flocculation: "Low", BestFor: "Saison",
	}
	other := row
	other.Form, other.BestFor = "Liquid", "Saisons and belgians"

	c, err := Build([]Row{row, other})
	if err != nil {
		t.Fatal(err)
	}

	if got := strings.Join(c.Suffixed, ","); got != "danstar-belle-saison-2" {
		t.Errorf("suffixed: got %s", got)
	}
}

func TestBuild_RejectsUnknownValues(t *testing.T) {
	t.Parallel()

	valid := Row{
		Name: "WLP001 California Ale", Laboratory: "White Labs", Type: "Ale", Form: "Liquid",
		Temperature: "68°F - 73°F", Attenuation: "76.5%", Flocculation: "High",
	}

	tests := map[string]func(*Row){
		"form":         func(r *Row) { r.Form = "Slurry" },
		"temperature":  func(r *Row) { r.Temperature = "68 - 73" },
		"reversed":     func(r *Row) { r.Temperature = "73°F - 68°F" },
		"attenuation":  func(r *Row) { r.Attenuation = "high" },
		"flocculation": func(r *Row) { r.Flocculation = "Sticky" },
	}

	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			row := valid
			change(&row)

			if _, err := Build([]Row{row}); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()

	c := Catalog{
		Laboratories: []string{"White Labs"},
		Types:        []string{"Ale"},
		Yeasts: []Yeast{{
			Slug: "white-labs-nottingham-ale-yeast", Name: "Nottingham Ale Yeast", Laboratory: "White Labs",
			Type: "Ale", Form: "liquid", Attenuation: 0.775, Description: "Brewer's yeast.",
		}},
	}

	var sb strings.Builder
	if err := WriteSQL(&sb, c); err != nil {
		t.Fatal(err)
	}

	values := []string{
		"'white-labs-nottingham-ale-yeast'", "'Nottingham Ale Yeast'", "1", "NULL", "1", "'liquid'",
		"NULL", "NULL", "0.775", "0.775", "NULL", "'Brewer''s yeast.'", "NULL",
	}
	want := "    (" + strings.Join(values, ", ") + ");\n"
	if !strings.Contains(sb.String(), want) {
		t.Errorf("missing row %q in:\n%s", want, sb.String())
	}
}
