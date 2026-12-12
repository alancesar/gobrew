package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"
)

var (
	// pagesHeader is the header of seed/yeast_pages.csv.
	pagesHeader = []string{
		"slug", "type", "laboratory", "name", "product", "form", "attenuation", "flocculation",
		"tolerance", "tolerance_percent", "temperature_min_c", "temperature_max_c", "alt_names", "description",
	}
)

// ParsePages reads seed/yeast_pages.csv, written by WritePages.
func ParsePages(r io.Reader) ([]Page, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(pagesHeader)

	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if len(records) == 0 || !slices.Equal(records[0], pagesHeader) {
		return nil, fmt.Errorf("unexpected csv header, want %s", strings.Join(pagesHeader, ","))
	}

	pages := make([]Page, len(records)-1)

	for i, rec := range records[1:] {
		for j := range rec {
			rec[j] = strings.TrimSpace(rec[j])
		}

		pages[i] = Page{
			Slug: rec[0], Type: rec[1], Laboratory: rec[2], Name: rec[3], Product: rec[4], Form: rec[5],
			Attenuation: rec[6], Flocculation: rec[7], Tolerance: rec[8], TolerancePercent: rec[9],
			TemperatureMin: rec[10], TemperatureMax: rec[11], AltNames: list(rec[12]), Description: rec[13],
		}
	}

	return pages, nil
}

// WritePages writes the pages as seed/yeast_pages.csv: one row per page,
// sorted by slug, alternative names comma-separated.
func WritePages(w io.Writer, pages []Page) error {
	sorted := slices.Clone(pages)
	slices.SortFunc(sorted, func(a, b Page) int { return strings.Compare(a.Slug, b.Slug) })

	cw := csv.NewWriter(w)
	if err := cw.Write(pagesHeader); err != nil {
		return err
	}

	for _, p := range sorted {
		for _, n := range p.AltNames {
			if strings.Contains(n, ",") {
				return fmt.Errorf("%s: %q has a comma, the list separator", p.Slug, n)
			}
		}

		if err := cw.Write([]string{
			p.Slug, p.Type, p.Laboratory, p.Name, p.Product, p.Form, p.Attenuation, p.Flocculation,
			p.Tolerance, p.TolerancePercent, p.TemperatureMin, p.TemperatureMax,
			strings.Join(p.AltNames, ", "), p.Description,
		}); err != nil {
			return err
		}
	}

	cw.Flush()

	return cw.Error()
}

// list splits comma-separated values, dropping empty ones.
func list(s string) []string {
	var values []string

	for v := range strings.SplitSeq(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}

	return values
}
