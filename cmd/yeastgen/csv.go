package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strings"
)

var (
	// csvHeader is the header of beer-analytics' yeasts.csv.
	csvHeader = []string{
		"name", "alt_names", "alt_names_extra", "lab", "alt_lab", "brand", "alt_brand",
		"product_id", "alt_product_id", "type", "form", "tolerance", "tolerance_percent",
		"flocculation", "attenuation", "min_temperature", "max_temperature",
	}
)

type (
	// CSVRow is one row of yeasts.csv, its fields trimmed. Temperatures are
	// in °C, attenuation and tolerance in percent.
	CSVRow struct {
		Name             string
		AltNames         []string
		Laboratory       string
		Brand            string
		Product          string
		AltProduct       string
		Type             string
		Form             string
		Tolerance        string
		TolerancePercent string
		Flocculation     string
		Attenuation      string
		MinTemperature   string
		MaxTemperature   string
	}
)

// ParseCSV reads the rows of yeasts.csv, a ";"-separated file with a header.
func ParseCSV(r io.Reader) ([]CSVRow, error) {
	cr := csv.NewReader(r)
	cr.Comma = ';'
	cr.FieldsPerRecord = len(csvHeader)

	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if len(records) == 0 || !slices.Equal(records[0], csvHeader) {
		return nil, fmt.Errorf("unexpected csv header, want %s", strings.Join(csvHeader, ";"))
	}

	rows := make([]CSVRow, 0, len(records)-1)

	for _, rec := range records[1:] {
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}

		rows = append(rows, CSVRow{
			Name:             rec[0],
			AltNames:         altNames(rec[1], rec[2]),
			Laboratory:       rec[3],
			Brand:            rec[5],
			Product:          rec[7],
			AltProduct:       rec[8],
			Type:             rec[9],
			Form:             rec[10],
			Tolerance:        rec[11],
			TolerancePercent: rec[12],
			Flocculation:     rec[13],
			Attenuation:      rec[14],
			MinTemperature:   rec[15],
			MaxTemperature:   rec[16],
		})
	}

	return rows, nil
}

// altNames splits the comma-separated alternative names.
func altNames(fields ...string) []string {
	var names []string

	for _, f := range fields {
		for n := range strings.SplitSeq(f, ",") {
			if n = strings.TrimSpace(n); n != "" {
				names = append(names, n)
			}
		}
	}

	return names
}
