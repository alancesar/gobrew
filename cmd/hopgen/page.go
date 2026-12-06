package main

import (
	"errors"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	pageTitle   = regexp.MustCompile(`<title>(.*?) Hops:`)
	pageAcid    = regexp.MustCompile(`>(Alpha|Beta) Acid</h3></div>\s*<div class="card-body">\s*([\d.]+)\s*&lt; <strong>[\d.]+</strong>\s*&lt; ([\d.]+)`)
	pageProfile = regexp.MustCompile(`(?s)<div class="detail-long-description">(.*?)</div>`)
	htmlTag     = regexp.MustCompile(`<[^>]+>`)
)

type (
	// Page is what a hop page of beer-analytics adds to hops.csv: the acid
	// ranges of the recipes that use the hop, without the 2% at each end,
	// and its profile text. Zero when the page shows none.
	Page struct {
		Name        string
		AlphaAcids  Range
		BetaAcids   Range
		Description string
	}
)

// ParsePage reads a saved hop page of beer-analytics.
func ParsePage(page string) (Page, error) {
	title := pageTitle.FindStringSubmatch(page)
	if title == nil {
		return Page{}, errors.New("no hop name in the page title")
	}

	p := Page{Name: html.UnescapeString(title[1])}

	for _, m := range pageAcid.FindAllStringSubmatch(page, -1) {
		r, err := percentRange(m[2], m[3])
		if err != nil {
			return Page{}, fmt.Errorf("%s: %s acid: %w", p.Name, strings.ToLower(m[1]), err)
		}

		if m[1] == "Alpha" {
			p.AlphaAcids = r
		} else {
			p.BetaAcids = r
		}
	}

	if m := pageProfile.FindStringSubmatch(page); m != nil {
		p.Description = profileText(m[1])
	}

	return p, nil
}

// AttachPages gives each row the page of the same name. It returns the
// names of the pages no row took.
func AttachPages(rows []CSVRow, pages []Page) []string {
	byName := make(map[string]int, len(rows))
	for i, row := range rows {
		byName[key(row.Name)] = i
	}

	var unmatched []string

	for _, p := range pages {
		i, ok := byName[key(p.Name)]
		if !ok {
			unmatched = append(unmatched, p.Name)

			continue
		}

		rows[i].Page = p
	}

	return unmatched
}

// percentRange reads a range in percent as decimal fractions.
func percentRange(low, high string) (Range, error) {
	lo, err := strconv.ParseFloat(low, 64)
	if err != nil {
		return Range{}, err
	}

	hi, err := strconv.ParseFloat(high, 64)
	if err != nil {
		return Range{}, err
	}

	return parseRange(fraction(lo), fraction(hi))
}

// fraction converts a percentage to a decimal fraction with four decimals,
// as the hop table stores it.
func fraction(percent float64) string {
	return number(math.Round(percent*100) / 10000)
}

// profileText joins the paragraphs of the profile into plain text.
func profileText(s string) string {
	text := html.UnescapeString(htmlTag.ReplaceAllString(s, ""))

	return strings.Join(strings.Fields(text), " ")
}
