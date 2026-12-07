package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"
)

var (
	// pagesHeader is the header of seed/fermentable_pages.csv.
	pagesHeader = []string{"slug", "name", "country", "category", "type", "color", "ppg", "recipes"}
)

// ParsePages reads seed/fermentable_pages.csv, written by WritePages.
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
			Slug:     rec[0],
			Name:     rec[1],
			Country:  rec[2],
			Category: rec[3],
			Type:     rec[4],
			Color:    rec[5],
			PPG:      rec[6],
			Recipes:  rec[7],
		}
	}

	return pages, nil
}

// WritePages writes the pages as seed/fermentable_pages.csv, sorted by slug.
func WritePages(w io.Writer, pages []Page) error {
	sorted := slices.Clone(pages)
	slices.SortFunc(sorted, func(a, b Page) int { return strings.Compare(a.Slug, b.Slug) })

	cw := csv.NewWriter(w)
	if err := cw.Write(pagesHeader); err != nil {
		return err
	}

	for _, p := range sorted {
		if err := cw.Write([]string{
			p.Slug, p.Name, p.Country, p.Category, p.Type, p.Color, p.PPG, p.Recipes,
		}); err != nil {
			return err
		}
	}

	cw.Flush()

	return cw.Error()
}
