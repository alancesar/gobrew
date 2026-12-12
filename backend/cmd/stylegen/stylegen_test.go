package main

import (
	"strings"
	"testing"
)

const (
	// sample mimics the text of the guidelines: running headers, page markers,
	// a category with entry instructions, a 21B parent with a sub-style, a
	// historical beer and a local style preceded by its Spanish text.
	sample = `<<<PAGE 15>>>
Category Tag Meaning
Strength
session-strength <4% ABV
standard-strength 4-6% ABV
Region of Origin
north-america United States, Canada, Mexico
south-america Argentina, Brazil
<<<PAGE 17>>>
BJCP Beer Style Guidelines – 2021 Edition 1
1. STANDARD AMERICAN BEER
Category text, not stored.
1A. American Light Lager
Overall Impression: A very pale, highly-carbonated, light-
bodied lager.
Aroma: Low malt aroma.
Appearance: Very pale.
Flavor: Neutral.
Mouthfeel: Very light.
Comments: Designed to appeal to the public.
Vital Statistics: OG: 1.028 – 1.040
IBUs: 8 – 12 FG: 0.998 – 1.008
SRM: 2 – 3 ABV: 2.8 – 4.2%
Commercial Examples: Bud Light, Coors Light
<<<PAGE 18>>>
2 BJCP Beer Style Guidelines – 2021 Edition
Tags: session-strength, north-
america
21. IPA
21B. Specialty IPA
Specialty IPA is a competition entry category.
Overall Impression: Recognizable as an IPA.
Aroma: Hops.
Appearance: Varies.
Flavor: Varies.
Mouthfeel: Smooth.
Entry Instructions: Entrant must specify a strength.
Vital Statistics: Variable by type, see individual styles
Strength classifications:
Session – ABV: 3.0 – 5.0%
Specialty IPA: Black IPA
Overall Impression: Dark.
Aroma: Hops.
Appearance: Dark.
Flavor: Roast.
Mouthfeel: Smooth.
Vital Statistics: OG: 1.050 – 1.085
IBUs: 50 – 90 FG: 1.010 – 1.018
SRM: 25 – 40 ABV: 5.5 – 9.0%
Tags: standard-strength
27. HISTORICAL BEER
Category text.
Entry Instructions: The entrant must specify a style.
Historical Beer: Sahti
Overall Impression: Sweet.
Aroma: Banana.
Appearance: Cloudy.
Flavor: Sweet.
Mouthfeel: Thick.
Vital Statistics: OG: 1.076 – 1.120
IBUs: 0 – 15 FG: 1.016 – 1.038
SRM: 4 – 22 ABV: 7.0 – 11.0%
Commercial examples: Now made by several breweries.
Tags: Standard-strength, wild-fermentation.
INTRODUCTION TO SPECIALTY-TYPE BEER
Not part of Sahti.
APPENDIX B: LOCAL STYLES
Argentine Styles
X1. Dorada Pampeana
Suggested style placement: Category 18 (Pale American Beer)
Impresión general: Fácilmente bebible.
Etiquetas: sud-america
Pampas Golden Ale
Overall impression: Easy drinkability.
Aroma: Malty.
Appearance: Gold.
Flavor: Soft.
Mouthfeel: Medium.
Ingredients: Pils malt.
Vital Statistics: OG: 1.042 – 1.054
IBU: 15 – 22 FG: 1.009 – 1.013
SRM: 3 – 5 ABV: 4.3% – 5.5%
Tags: south-america
`
)

func TestParse(t *testing.T) {
	t.Parallel()
	g := parseSample(t)

	if got, want := strings.Join(g.TagReference, ","),
		"session-strength,standard-strength,north-america,south-america"; got != want {
		t.Errorf("TagReference = %s, want %s", got, want)
	}
	if len(g.Categories) != 3 || g.Categories[0] != (Category{ID: 1, Name: "Standard American Beer"}) ||
		g.Categories[1].Name != "IPA" {
		t.Errorf("Categories = %+v", g.Categories)
	}

	var codes []string
	for _, s := range g.Styles {
		codes = append(codes, s.Code+" "+s.Name)
	}
	want := "01A American Light Lager|21B Specialty IPA - Black IPA|27A Sahti|X1 Dorada Pampeana"
	if got := strings.Join(codes, "|"); got != want {
		t.Fatalf("styles = %s, want %s", got, want)
	}

	lager := g.Styles[0]
	if got := lager.Fields[labelOverallImpression]; got != "A very pale, highly-carbonated, light-bodied lager." {
		t.Errorf("joined text = %q", got)
	}
	if got := lager.Fields[labelTags]; got != "session-strength, north-america" {
		t.Errorf("tags across a page break = %q", got)
	}
}

func TestParse_Inheritance(t *testing.T) {
	t.Parallel()
	g := parseSample(t)

	black, sahti := g.Styles[1], g.Styles[2]
	if black.Introduction != "Specialty IPA is a competition entry category." {
		t.Errorf("21B introduction = %q", black.Introduction)
	}
	if black.Fields[labelEntryInstructions] != "Entrant must specify a strength." {
		t.Errorf("21B entry instructions = %q", black.Fields[labelEntryInstructions])
	}
	if sahti.Fields[labelEntryInstructions] != "The entrant must specify a style." {
		t.Errorf("27A entry instructions = %q", sahti.Fields[labelEntryInstructions])
	}
	if got := sahti.Fields[labelTags]; got != "Standard-strength, wild-fermentation." {
		t.Errorf("section break leaked into Sahti: %q", got)
	}
}

func TestParse_LocalStyle(t *testing.T) {
	t.Parallel()
	x1 := parseSample(t).Styles[3]

	if x1.CategoryID != 0 || x1.SuggestedCategoryID != 18 {
		t.Errorf("category = %d, suggested = %d", x1.CategoryID, x1.SuggestedCategoryID)
	}
	if x1.Introduction != "" {
		t.Errorf("introduction = %q, want none", x1.Introduction)
	}
	if got := x1.Fields[labelOverallImpression]; got != "Easy drinkability." {
		t.Errorf("overall impression = %q, want the English text", got)
	}
	if got := x1.Fields[labelIngredients]; got != "Pils malt." {
		t.Errorf("ingredients = %q", got)
	}
}

func TestParseStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, text string
		want       map[string]Range
		notes      string
	}{
		{
			name: "ranges",
			text: "OG: 1.028 – 1.040 IBUs: 8 – 12 FG: 0.998 – 1.008 SRM: 2 – 3 ABV: 2.8 – 4.2%",
			want: map[string]Range{
				statOG: {Min: 1.028, Max: 1.040}, statFG: {Min: 0.998, Max: 1.008},
				statIBU: {Min: 8, Max: 12}, statSRM: {Min: 2, Max: 3}, statABV: {Min: 2.8, Max: 4.2},
			},
		},
		{
			name: "percent on both limits",
			text: "OG: 1.042 – 1.054 IBU: 15 – 22 FG: 1.009 – 1.013 SRM: 3 – 5 ABV: 4.3% – 5.5%",
			want: map[string]Range{
				statOG: {Min: 1.042, Max: 1.054}, statFG: {Min: 1.009, Max: 1.013},
				statIBU: {Min: 15, Max: 22}, statSRM: {Min: 3, Max: 5}, statABV: {Min: 4.3, Max: 5.5},
			},
		},
		{
			name: "variants (25B Saison)",
			text: "OG: 1.048 – 1.065 (standard) IBUs: 20 – 35 FG: 1.002 – 1.008 (standard) " +
				"SRM: 5 – 14 (pale) ABV: 3.5 – 5.0% (table) 15 – 22 (dark) 5.0 – 7.0% (standard) " +
				"7.0 – 9.5% (super)",
			want: map[string]Range{
				statOG: {Min: 1.048, Max: 1.065}, statFG: {Min: 1.002, Max: 1.008},
				statIBU: {Min: 20, Max: 35}, statSRM: {Min: 5, Max: 22}, statABV: {Min: 3.5, Max: 9.5},
			},
			notes: "ABV: 3.5 – 5.0% (table), 5.0 – 7.0% (standard), 7.0 – 9.5% (super); " +
				"OG: 1.048 – 1.065 (standard); FG: 1.002 – 1.008 (standard); " +
				"SRM: 5 – 14 (pale), 15 – 22 (dark)",
		},
		{
			name:  "text only",
			text:  "OG: varies with base style FG: varies with base style.",
			notes: "OG: varies with base style; FG: varies with base style",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseStats(tt.text)
			if err != nil {
				t.Fatalf("ParseStats: %v", err)
			}
			if got.Notes != tt.notes {
				t.Errorf("Notes = %q, want %q", got.Notes, tt.notes)
			}
			if len(got.Ranges) != len(tt.want) {
				t.Fatalf("Ranges = %+v, want %+v", got.Ranges, tt.want)
			}
			for name, w := range tt.want {
				if r := got.Ranges[name]; r.Min != w.Min || r.Max != w.Max {
					t.Errorf("%s = %v – %v, want %v – %v", name, r.Min, r.Max, w.Min, w.Max)
				}
			}
		})
	}
}

func TestParseStats_MissingRange(t *testing.T) {
	t.Parallel()
	if _, err := ParseStats("OG: 1.028 – 1.040 IBUs: 8 – 12"); err == nil {
		t.Error("ParseStats with ranges for two statistics only: want an error")
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()
	g := parseSample(t)
	overrides, err := ReadOverrides(strings.NewReader("bjcp_id,name,slug,country,glassware,carbonation_min,carbonation_max\n" +
		"01A,American Light Lager,american-light-lager,USA,shaker,2.5,2.8\n" +
		"21B,Specialty IPA - Black IPA,specialty-ipa-black-ipa,USA,tulip,2.2,2.7\n" +
		"27A,Sahti,sahti,FIN,,1.5,2.0\n" +
		"X1,Dorada Pampeana,dorada-pampeana,ARG,,2.3,2.7\n"))
	if err != nil {
		t.Fatalf("ReadOverrides: %v", err)
	}
	c, err := Build(g, overrides)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	sahti := c.Rows[2]
	if got := strings.Join(sahti.Tags, ","); got != "standard-strength,wild-fermented" {
		t.Errorf("Sahti tags = %s", got)
	}
	if got := strings.Join(c.Rows[3].Tags, ","); got != "south-america" {
		t.Errorf("X1 tags = %s", got)
	}
	if got := strings.Join(c.Tags, ","); got !=
		"north-america,session-strength,south-america,standard-strength,wild-fermented" {
		t.Errorf("Tags = %s", got)
	}
	if got := strings.Join(c.Unlisted, ","); got != "wild-fermented" {
		t.Errorf("Unlisted = %s", got)
	}
	if got := strings.Join(c.Rows[0].CommercialExamples, "|"); got != "Bud Light|Coors Light" {
		t.Errorf("commercial examples = %s", got)
	}
}

func TestBuild_OverridesMustMatch(t *testing.T) {
	t.Parallel()
	g := parseSample(t)
	overrides, err := ReadOverrides(strings.NewReader("bjcp_id,name,slug,country,glassware,carbonation_min,carbonation_max\n" +
		"01A,American Light Lager,american-light-lager,USA,,2.5,2.8\n" +
		"07C,Pale Kellerbier,pale-kellerbier,DEU,,,\n"))
	if err != nil {
		t.Fatalf("ReadOverrides: %v", err)
	}
	_, err = Build(g, overrides)
	if err == nil {
		t.Fatal("Build: want an error")
	}
	for _, want := range []string{"no override for 27A Sahti", "override 07C Pale Kellerbier matches no style"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestReadOverrides_BadCarbonation(t *testing.T) {
	t.Parallel()
	header := "bjcp_id,name,slug,country,glassware,carbonation_min,carbonation_max\n"
	for _, row := range []string{
		"01A,American Light Lager,american-light-lager,USA,shaker,2.5,\n",
		"01A,American Light Lager,american-light-lager,USA,shaker,,2.8\n",
		"01A,American Light Lager,american-light-lager,USA,shaker,2.8,2.5\n",
		"01A,American Light Lager,american-light-lager,USA,shaker,0,2.5\n",
		"01A,American Light Lager,american-light-lager,USA,shaker,abc,2.5\n",
	} {
		if _, err := ReadOverrides(strings.NewReader(header + row)); err == nil {
			t.Errorf("ReadOverrides(%q): want an error", row)
		}
	}
}

func TestWriteSQL(t *testing.T) {
	t.Parallel()
	g := parseSample(t)
	overrides, err := ReadOverrides(strings.NewReader("bjcp_id,name,slug,country,glassware,carbonation_min,carbonation_max\n" +
		"01A,American Light Lager,american-light-lager,USA,shaker,2.5,2.8\n" +
		"21B,Specialty IPA - Black IPA,specialty-ipa-black-ipa,USA,,,\n" +
		"27A,Sahti,sahti,FIN,,1.5,2.0\n" +
		"X1,Dorada Pampeana,dorada-pampeana,ARG,,2.3,2.7\n"))
	if err != nil {
		t.Fatalf("ReadOverrides: %v", err)
	}
	c, err := Build(g, overrides)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var sb strings.Builder
	if err := WriteSQL(&sb, c); err != nil {
		t.Fatalf("WriteSQL: %v", err)
	}
	sql := sb.String()
	for _, want := range []string{
		"('american-light-lager', '01A', 1, NULL, 'American Light Lager', 'USA', 0.028, 0.042, " +
			"1.028, 1.04, 0.998, 1.008, 8, 12, 2, 3, 2.5, 2.8, NULL, ",
		"25, 40, " + strings.Repeat("NULL, ", 3), // blank carbonation_min, carbonation_max and notes
		"(SELECT id FROM glassware WHERE slug = 'shaker')),",
		"('dorada-pampeana', 'X1', NULL, 18, 'Dorada Pampeana', 'ARG', 0.043, 0.055, ",
		"('sahti', 1, 'Now made by several breweries')\n) AS v (slug, position, name)",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("SQL lacks %q", want)
		}
	}
}

func TestJoinLines(t *testing.T) {
	t.Parallel()
	got := joinLines([]string{"a light-", "bodied, Specialty-", "Type beer, mid-", "2000s", "and more"})
	if want := "a light-bodied, Specialty-Type beer, mid-2000s and more"; got != want {
		t.Errorf("joinLines = %q, want %q", got, want)
	}
}

// TestParse_CellLayout covers extractors that put each table cell and the
// page number on lines of their own, with trailing and repeated spaces.
func TestParse_CellLayout(t *testing.T) {
	t.Parallel()
	text := "Category \nTag \nMeaning \nStrength \n \nsession-strength \n<4% ABV \n" +
		"Color \npale-color \nstraw to gold \nmalty \nmalt-forward  flavor \n" +
		"<<<PAGE 17>>>\n \n1  \nBJCP Beer Style Guidelines – 2021 Edition \n" +
		"1. STANDARD AMERICAN BEER \n1A. American Light Lager \n" +
		"Overall Impression: Very  pale. \nAroma: Low. \nAppearance: Pale. \nFlavor: Neutral. \n" +
		"Mouthfeel: Light. \nVital Statistics: \nOG: 1.028 – 1.040 \nIBUs: 8 – 12 \n" +
		"FG: 0.998 – 1.008 \nSRM: 2 – 3 \nABV: 2.8 – 4.2% \nTags: session-strength, \n" +
		"<<<PAGE 18>>>\nBJCP Beer Style Guidelines – 2021 Edition \n2 \npale-color \n"
	g, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := strings.Join(g.TagReference, ","); got != "session-strength,pale-color,malty" {
		t.Errorf("TagReference = %s", got)
	}
	s := g.Styles[0]
	if got := s.Fields[labelTags]; got != "session-strength, pale-color" {
		t.Errorf("tags = %q, want no page number", got)
	}
	if got := s.Fields[labelOverallImpression]; got != "Very pale." {
		t.Errorf("overall impression = %q", got)
	}
	if _, err := ParseStats(s.Fields[labelVitalStatistics]); err != nil {
		t.Errorf("ParseStats: %v", err)
	}
}

func parseSample(t *testing.T) Guidelines {
	t.Helper()
	g, err := Parse(sample)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return g
}
