package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

var (
	// csvHeader is the header of beer-analytics' hops.csv.
	csvHeader = []string{"name", "use", "origin", "substitutes", "aromas", "alt_names", "alt_names_extra"}

	// baseHeader is the header of seed/hop_base.csv.
	baseHeader = []string{
		"slug", "name", "country", "alpha_acids_min", "alpha_acids_max", "beta_acids_min",
		"beta_acids_max", "purposes", "characteristics", "substitutes", "description",
	}
)

type (
	// CSVRow is one row of hops.csv, its fields trimmed.
	CSVRow struct {
		Name string
		// Use is aroma, bittering, dual-purpose or empty.
		Use string
		// Origin holds the countries as hops.csv spells them (GER, CZH).
		Origin      []string
		Substitutes []string
		Aromas      []string
		AltNames    []string
		// Page is the hop's page, attached by AttachPages.
		Page Page
	}
)

// ParseCSV reads the rows of hops.csv, a ";"-separated file with a header.
func ParseCSV(r io.Reader) ([]CSVRow, error) {
	records, err := readAll(r, ';', csvHeader)
	if err != nil {
		return nil, err
	}

	rows := make([]CSVRow, 0, len(records))

	for _, rec := range records {
		rows = append(rows, CSVRow{
			Name:        rec[0],
			Use:         rec[1],
			Origin:      list(rec[2]),
			Substitutes: list(rec[3]),
			Aromas:      list(rec[4]),
			AltNames:    list(rec[5], rec[6]),
		})
	}

	return rows, nil
}

// ParseBase reads seed/hop_base.csv, the hops kept from the earlier catalog.
// Its lists are comma-separated; acids are decimal fractions, empty when
// unknown.
func ParseBase(r io.Reader) ([]Hop, error) {
	records, err := readAll(r, ',', baseHeader)
	if err != nil {
		return nil, err
	}

	hops := make([]Hop, 0, len(records))

	for _, rec := range records {
		alpha, err := parseRange(rec[3], rec[4])
		if err != nil {
			return nil, fmt.Errorf("%s: alpha acids: %w", rec[0], err)
		}

		beta, err := parseRange(rec[5], rec[6])
		if err != nil {
			return nil, fmt.Errorf("%s: beta acids: %w", rec[0], err)
		}

		hops = append(hops, Hop{
			Slug:            rec[0],
			Name:            rec[1],
			Country:         rec[2],
			AlphaAcids:      alpha,
			BetaAcids:       beta,
			Purposes:        list(rec[7]),
			Characteristics: list(rec[8]),
			Substitutes:     list(rec[9]),
			Description:     rec[10],
		})
	}

	return hops, nil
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

func parseRange(low, high string) (Range, error) {
	if low == "" && high == "" {
		return Range{}, nil
	}

	lo, err := strconv.ParseFloat(low, 64)
	if err != nil {
		return Range{}, err
	}

	hi, err := strconv.ParseFloat(high, 64)
	if err != nil {
		return Range{}, err
	}

	if lo < 0 || hi > 1 || lo > hi {
		return Range{}, fmt.Errorf("invalid range %s to %s", low, high)
	}

	return Range{Valid: true, Min: lo, Max: hi}, nil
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
