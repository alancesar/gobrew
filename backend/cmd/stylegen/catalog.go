package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

var (
	// tagFixes maps tag spellings found in some styles to the names of the
	// "Style Tag Reference" table.
	tagFixes = map[string]string{
		"specialty-family":  "specialty-beer",
		"wild-fermentation": "wild-fermented",
	}

	// exampleFixes replaces BJCP 2021 Commercial Examples fields that contain
	// prose sentences instead of (or in addition to) commercial beer names.
	exampleFixes = map[string]string{
		"Cantillon Grand Cru Bruocsella. In the Brussels area, many specialty cafés " +
			"have draught lambic from Boon, De Cam, Cantillon, Drie Fonteinen, " +
			"Lindemans, Timmermans, Girardin and others.": "Cantillon Grand Cru Bruocsella",
		"Now made year-round by several breweries in Finland.":                              "",
		"Rarely found, as this style is typically the base for other Specialty-Type Beers.": "",
	}

	// requiredFields must be present in every style.
	requiredFields = []string{
		labelOverallImpression, labelAroma, labelAppearance, labelFlavor,
		labelMouthfeel, labelVitalStatistics, labelTags,
	}
)

type (
	// Override holds what the guidelines do not give: a stable slug, the
	// country of origin, the recommended glass and the target carbonation
	// range in volumes of CO₂.
	Override struct {
		Slug        string
		Country     string
		Glassware   string
		Carbonation *Range
	}

	// Row is a style ready to be written as SQL.
	Row struct {
		Style
		Override
		Stats              Stats
		CommercialExamples []string
		Tags               []string
	}

	// Catalog is everything the SQL file holds.
	Catalog struct {
		Categories []Category
		Rows       []Row
		// Tags lists every tag name, sorted: the reference table plus any tag
		// used by a style but missing from it.
		Tags []string
		// Unlisted are the tags used by styles but missing from the reference
		// table.
		Unlisted []string
	}

	// overrideKey identifies a style by its code and name, since 21B and 27A
	// group several styles under one code.
	overrideKey struct{ Code, Name string }
)

// ReadOverrides reads the CSV with the columns bjcp_id, name, slug, country,
// glassware, carbonation_min and carbonation_max.
func ReadOverrides(r io.Reader) (map[overrideKey]Override, error) {
	records, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("overrides: %w", err)
	}
	want := []string{"bjcp_id", "name", "slug", "country", "glassware", "carbonation_min", "carbonation_max"}
	if len(records) == 0 || !slices.Equal(records[0], want) {
		return nil, fmt.Errorf("overrides: header must be %s", strings.Join(want, ","))
	}
	out := map[overrideKey]Override{}
	for _, rec := range records[1:] {
		k := overrideKey{Code: rec[0], Name: rec[1]}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("overrides: %s %s appears twice", k.Code, k.Name)
		}
		carb, err := parseCarbonation(rec[5], rec[6])
		if err != nil {
			return nil, fmt.Errorf("overrides: %s %s: %w", k.Code, k.Name, err)
		}
		out[k] = Override{Slug: rec[2], Country: rec[3], Glassware: rec[4], Carbonation: carb}
	}
	return out, nil
}

// Build joins the guidelines with the overrides. Every style must have an
// override and every override a style.
func Build(g Guidelines, overrides map[overrideKey]Override) (Catalog, error) {
	c := Catalog{Categories: g.Categories}
	reference := map[string]bool{}
	for _, t := range g.TagReference {
		reference[t] = true
	}
	used := map[overrideKey]bool{}
	var errs []error
	for _, s := range g.Styles {
		k := overrideKey{Code: s.Code, Name: s.Name}
		o, ok := overrides[k]
		if !ok {
			errs = append(errs, fmt.Errorf("no override for %s %s", s.Code, s.Name))
			continue
		}
		used[k] = true
		row, err := buildRow(s, o)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s: %w", s.Code, s.Name, err))
			continue
		}
		c.Rows = append(c.Rows, row)
	}
	for k := range overrides {
		if !used[k] {
			errs = append(errs, fmt.Errorf("override %s %s matches no style", k.Code, k.Name))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return c, err
	}

	all := map[string]bool{}
	for _, t := range g.TagReference {
		all[t] = true
	}
	for _, r := range c.Rows {
		for _, t := range r.Tags {
			if !reference[t] && !slices.Contains(c.Unlisted, t) {
				c.Unlisted = append(c.Unlisted, t)
			}
			all[t] = true
		}
	}
	for t := range all {
		c.Tags = append(c.Tags, t)
	}
	slices.Sort(c.Tags)
	slices.Sort(c.Unlisted)
	return c, nil
}

func buildRow(s Style, o Override) (Row, error) {
	for _, f := range requiredFields {
		if s.Fields[f] == "" {
			return Row{}, fmt.Errorf("missing %q", f)
		}
	}
	stats, err := ParseStats(s.Fields[labelVitalStatistics])
	if err != nil {
		return Row{}, err
	}
	return Row{
		Style:              s,
		Override:           o,
		Stats:              stats,
		CommercialExamples: splitExamples(s.Fields[labelCommercialExamples]),
		Tags:               splitTags(s.Fields[labelTags]),
	}, nil
}

// splitExamples splits the commercial examples into beer names, dropping
// prose-only fields and "None" placeholders and stripping leading variant
// labels ("Dark Versions –", "Pale –", "American –", "Märzen –") from each
// semicolon-delimited group.
func splitExamples(text string) []string {
	text = strings.TrimSpace(text)
	if fixed, ok := exampleFixes[text]; ok {
		text = fixed
	}
	trimmed := strings.TrimSuffix(text, ".")
	if trimmed == "" || strings.EqualFold(trimmed, "none") {
		return nil
	}
	var out []string
	for group := range strings.SplitSeq(text, ";") {
		group = stripVariantLabel(strings.TrimSpace(group))
		for e := range strings.SplitSeq(group, ",") {
			e = strings.TrimSuffix(strings.TrimSpace(e), ".")
			if e != "" {
				out = append(out, e)
			}
		}
	}
	return out
}

// stripVariantLabel removes a leading "<Variant> –" prefix from a
// semicolon-delimited example group when the en-dash precedes any comma.
func stripVariantLabel(group string) string {
	first, _, _ := strings.Cut(group, ",")
	if before, after, ok := strings.Cut(group, " –"); ok && strings.Contains(first, " –") && before != "" {
		return strings.TrimSpace(after)
	}
	return group
}

// splitTags splits the tags, lower-cases them and fixes known variants.
func splitTags(text string) []string {
	var out []string
	for t := range strings.SplitSeq(text, ",") {
		t = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(t), "."))
		if fixed, ok := tagFixes[t]; ok {
			t = fixed
		}
		if t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func parseCarbonation(minText, maxText string) (*Range, error) {
	if minText == "" && maxText == "" {
		return nil, nil //nolint:nilnil // blank columns mean no range
	}
	if minText == "" || maxText == "" {
		return nil, fmt.Errorf("carbonation needs both bounds, got %q–%q", minText, maxText)
	}
	lo, err1 := strconv.ParseFloat(minText, 64)
	hi, err2 := strconv.ParseFloat(maxText, 64)
	if err1 != nil || err2 != nil || lo <= 0 || hi <= 0 || lo > hi {
		return nil, fmt.Errorf("bad carbonation range %q–%q", minText, maxText)
	}
	return &Range{Min: lo, Max: hi}, nil
}
