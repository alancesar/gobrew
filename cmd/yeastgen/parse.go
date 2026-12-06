package main

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
)

const (
	columns       = 8
	bestForMarker = "<b>Best for:</b>"
)

var (
	// Data rows alternate the row1 and row2 classes; the repeated header
	// rows have the headrow class.
	rowPattern  = regexp.MustCompile(`(?s)<tr class="row[12]"[^>]*>(.*?)</tr>`)
	cellPattern = regexp.MustCompile(`(?s)<td>(.*?)</td>`)
	tagPattern  = regexp.MustCompile(`<[^>]+>`)
)

type (
	// Row is one row of the source table, as plain text. The notes column
	// is split at its "Best for:" line.
	Row struct {
		Name         string
		Laboratory   string
		Type         string
		Form         string
		Temperature  string
		Attenuation  string
		Flocculation string
		Description  string
		BestFor      string
	}
)

// Parse returns the data rows of the yeast table in page, in page order.
func Parse(page string) ([]Row, error) {
	matches := rowPattern.FindAllStringSubmatch(page, -1)
	if len(matches) == 0 {
		return nil, errors.New("no yeast rows found")
	}

	rows := make([]Row, len(matches))

	for i, m := range matches {
		cells := cellPattern.FindAllStringSubmatch(m[1], -1)
		if len(cells) != columns {
			return nil, fmt.Errorf("row %d: %d cells, want %d", i+1, len(cells), columns)
		}

		description, bestFor, _ := strings.Cut(cells[7][1], bestForMarker)
		rows[i] = Row{
			Name:         text(cells[0][1]),
			Laboratory:   text(cells[1][1]),
			Type:         text(cells[2][1]),
			Form:         text(cells[3][1]),
			Temperature:  text(cells[4][1]),
			Attenuation:  text(cells[5][1]),
			Flocculation: text(cells[6][1]),
			Description:  text(description),
			BestFor:      text(bestFor),
		}
	}

	return rows, nil
}

// text returns the cell without markup, entities decoded and white space
// collapsed.
func text(cell string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagPattern.ReplaceAllString(cell, " "))), " ")
}
