package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"
)

var (
	// csvHeader is the header of beer-analytics' hops.csv.
	csvHeader = []string{"name", "use", "origin", "substitutes", "aromas", "alt_names", "alt_names_extra"}

	// flavorsHeader is the header of beer-analytics' flavors.csv.
	flavorsHeader = []string{"name", "category"}

	// pagesHeader is the header of seed/hop_pages.csv.
	pagesHeader = []string{
		"slug", "use", "name", "purpose", "alpha_level", "alpha_acid_min", "alpha_acid_max",
		"beta_acid_min", "beta_acid_max", "alt_names", "substitutes", "pairings", "flavors", "description",
	}
)

type (
	// Origin is the origin of a hop in hops.csv: its countries, as hops.csv
	// spells them (GER, CZH), by hop name.
	Origin map[string][]string

	// FlavorRow is one row of flavors.csv: a flavor and its category code
	// (citrus, earthy-woody).
	FlavorRow struct {
		Name     string
		Category string
	}
)

// ParseCSV reads the origins of hops.csv, a ";"-separated file with a
// header.
func ParseCSV(r io.Reader) (Origin, error) {
	records, err := readAll(r, ';', csvHeader)
	if err != nil {
		return nil, err
	}

	origin := make(Origin, len(records))
	for _, rec := range records {
		origin[rec[0]] = list(rec[2])
	}

	return origin, nil
}

// ParseFlavors reads flavors.csv, a ";"-separated file with a header.
func ParseFlavors(r io.Reader) ([]FlavorRow, error) {
	records, err := readAll(r, ';', flavorsHeader)
	if err != nil {
		return nil, err
	}

	rows := make([]FlavorRow, len(records))
	for i, rec := range records {
		rows[i] = FlavorRow{Name: rec[0], Category: rec[1]}
	}

	return rows, nil
}

// ParsePages reads seed/hop_pages.csv, written by WritePages.
func ParsePages(r io.Reader) ([]Page, error) {
	records, err := readAll(r, ',', pagesHeader)
	if err != nil {
		return nil, err
	}

	pages := make([]Page, len(records))
	for i, rec := range records {
		pages[i] = Page{
			Slug:        rec[0],
			Use:         rec[1],
			Name:        rec[2],
			Purpose:     rec[3],
			AlphaLevel:  rec[4],
			AlphaAcids:  PercentRange{Min: rec[5], Max: rec[6]},
			BetaAcids:   PercentRange{Min: rec[7], Max: rec[8]},
			AltNames:    list(rec[9]),
			Substitutes: list(rec[10]),
			Pairings:    list(rec[11]),
			Flavors:     list(rec[12]),
			Description: rec[13],
		}
	}

	return pages, nil
}

// WritePages writes the pages as seed/hop_pages.csv: one row per page,
// sorted by slug, lists comma-separated.
func WritePages(w io.Writer, pages []Page) error {
	sorted := slices.Clone(pages)
	slices.SortFunc(sorted, func(a, b Page) int { return strings.Compare(a.Slug, b.Slug) })

	cw := csv.NewWriter(w)
	if err := cw.Write(pagesHeader); err != nil {
		return err
	}

	for _, p := range sorted {
		for _, v := range slices.Concat(p.AltNames, p.Substitutes, p.Pairings, p.Flavors) {
			if strings.Contains(v, ",") {
				return fmt.Errorf("%s: %q has a comma, the list separator", p.Slug, v)
			}
		}

		if err := cw.Write([]string{
			p.Slug, p.Use, p.Name, p.Purpose, p.AlphaLevel, p.AlphaAcids.Min, p.AlphaAcids.Max,
			p.BetaAcids.Min, p.BetaAcids.Max, strings.Join(p.AltNames, ", "),
			strings.Join(p.Substitutes, ", "), strings.Join(p.Pairings, ", "),
			strings.Join(p.Flavors, ", "), p.Description,
		}); err != nil {
			return err
		}
	}

	cw.Flush()

	return cw.Error()
}

// readAll reads the records after the header, trimmed.
func readAll(r io.Reader, comma rune, header []string) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.Comma = comma
	cr.FieldsPerRecord = len(header)

	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if len(records) == 0 || !slices.Equal(records[0], header) {
		return nil, fmt.Errorf("unexpected csv header, want %s", strings.Join(header, string(comma)))
	}

	for _, rec := range records[1:] {
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}
	}

	return records[1:], nil
}

// list splits comma-separated values, dropping empty ones.
func list(fields ...string) []string {
	var values []string

	for _, f := range fields {
		for v := range strings.SplitSeq(f, ",") {
			if v = strings.TrimSpace(v); v != "" {
				values = append(values, v)
			}
		}
	}

	return values
}
