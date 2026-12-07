package main

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	tableBody = regexp.MustCompile(`(?is)<table\b[^>]*>.*?<tbody>(.*?)</tbody>`)
	tableRow  = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	tableCell = regexp.MustCompile(`(?is)<td\b[^>]*>(.*?)</td>`)
	cellLink  = regexp.MustCompile(`(?is)<a\b[^>]*href=['"]/fermentables/([^/'"]+)/['"][^>]*>(.*?)</a>`)
	htmlTag   = regexp.MustCompile(`<[^>]+>`)
)

type (
	// Page is a row of the Brewer's Friend fermentables table, its values as
	// shown on the page: Color in °L without the unit, PPG as given, Recipes
	// with commas removed. Country is empty when the page shows none.
	Page struct {
		Slug     string
		Name     string
		Country  string
		Category string
		Type     string
		Color    string
		PPG      string
		Recipes  string
	}
)

// ParsePagesHTML reads the saved Brewer's Friend fermentables HTML page.
func ParsePagesHTML(doc string) ([]Page, error) {
	body := tableBody.FindStringSubmatch(doc)
	if body == nil {
		return nil, errors.New("not a fermentables page: no table body")
	}

	rows := tableRow.FindAllStringSubmatch(body[1], -1)
	if len(rows) == 0 {
		return nil, errors.New("not a fermentables page: no rows")
	}

	pages := make([]Page, 0, len(rows))
	for i, row := range rows {
		cells := tableCell.FindAllStringSubmatch(row[1], -1)
		if len(cells) != 7 {
			return nil, fmt.Errorf("row %d: %d cells, want 7", i+1, len(cells))
		}

		link := cellLink.FindStringSubmatch(cells[0][1])
		if link == nil {
			return nil, fmt.Errorf("row %d: no fermentable link", i+1)
		}

		color := strings.TrimSpace(strings.TrimSuffix(text(cells[4][1]), "°L"))
		recipes := strings.ReplaceAll(text(cells[6][1]), ",", "")

		pages = append(pages, Page{
			Slug:     link[1],
			Name:     text(link[2]),
			Country:  text(cells[1][1]),
			Category: text(cells[2][1]),
			Type:     text(cells[3][1]),
			Color:    color,
			PPG:      text(cells[5][1]),
			Recipes:  recipes,
		})
	}

	return pages, nil
}

// text returns HTML as plain text, its spaces collapsed.
func text(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTag.ReplaceAllString(s, ""))), " ")
}
