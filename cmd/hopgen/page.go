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
	pageURL     = regexp.MustCompile(`<meta property="og:url" content="https://www\.beer-analytics\.com/hops/([a-z-]+)/([a-z0-9-]+)/">`)
	pageName    = regexp.MustCompile(`<h1>(.*?) Hops</h1>`)
	pageAlias   = regexp.MustCompile(`(?s)<p class="detail-alias">(.*?)</p>`)
	pageEm      = regexp.MustCompile(`<em>(.*?)</em>`)
	pagePurpose = regexp.MustCompile(`<dt>Purpose:</dt>\s*<dd>(.*?)</dd>`)
	pageAlpha   = regexp.MustCompile(`<dt>Alpha:</dt>\s*<dd>(.*?)</dd>`)
	pageBadges  = regexp.MustCompile(`(?s)<figcaption>(Substitutes|Pairings|Flavor):</figcaption>(.*?)</figure>`)
	pageHopLink = regexp.MustCompile(`href="/hops/(?:aroma|bittering|dual-purpose)/([a-z0-9-]+)/"`)
	pageFlavor  = regexp.MustCompile(`href="/hops/flavors/[a-z0-9-]+/"[^>]*>([^<]+)</a>`)
	pageAcid    = regexp.MustCompile(`>(Alpha|Beta) Acid</h3></div>\s*<div class="card-body">\s*([\d.]+)\s*&lt; <strong>[\d.]+</strong>\s*&lt; ([\d.]+)`)
	pageProfile = regexp.MustCompile(`(?s)<div class="detail-long-description">(.*?)</div>`)
	htmlTag     = regexp.MustCompile(`<[^>]+>`)
)

type (
	// Page is a hop page of beer-analytics. Acids are in percent, as the
	// page shows them: the range of the recipes that use the hop, without
	// the 2% at each end; empty when the page shows none. Substitutes and
	// Pairings are the slugs of the linked pages, pairings in the page's
	// order. Description is the long profile, empty when the page has only
	// a sentence built from the numbers.
	Page struct {
		Slug        string
		Use         string
		Name        string
		Purpose     string
		AlphaLevel  string
		AlphaAcids  PercentRange
		BetaAcids   PercentRange
		AltNames    []string
		Substitutes []string
		Pairings    []string
		Flavors     []string
		Description string
	}

	// PercentRange is a range in percent, as text; empty when unknown.
	PercentRange struct {
		Min, Max string
	}
)

// Range returns the range as decimal fractions with four decimals, as the
// hop table stores them; not Valid when empty.
func (r PercentRange) Range() (Range, error) {
	if r.Min == "" && r.Max == "" {
		return Range{}, nil
	}

	lo, err := strconv.ParseFloat(r.Min, 64)
	if err != nil {
		return Range{}, err
	}

	hi, err := strconv.ParseFloat(r.Max, 64)
	if err != nil {
		return Range{}, err
	}

	if lo < 0 || hi > 100 || lo > hi {
		return Range{}, fmt.Errorf("invalid range %s to %s%%", r.Min, r.Max)
	}

	return Range{Valid: true, Min: fraction(lo), Max: fraction(hi)}, nil
}

// ParsePage reads a saved hop page of beer-analytics.
func ParsePage(page string) (Page, error) {
	url := pageURL.FindStringSubmatch(page)
	name := pageName.FindStringSubmatch(page)

	if url == nil || name == nil {
		return Page{}, errors.New("not a hop page: no URL or name")
	}

	p := Page{
		Slug:        url[2],
		Use:         url[1],
		Name:        text(name[1]),
		Purpose:     submatch(pagePurpose, page),
		AlphaLevel:  submatch(pageAlpha, page),
		Description: profile(page),
	}

	if m := pageAlias.FindStringSubmatch(page); m != nil {
		for _, em := range pageEm.FindAllStringSubmatch(m[1], -1) {
			p.AltNames = append(p.AltNames, text(em[1]))
		}
	}

	for _, m := range pageBadges.FindAllStringSubmatch(page, -1) {
		switch m[1] {
		case "Substitutes":
			p.Substitutes = links(m[2])
		case "Pairings":
			p.Pairings = links(m[2])
		default:
			for _, f := range pageFlavor.FindAllStringSubmatch(m[2], -1) {
				p.Flavors = append(p.Flavors, text(f[1]))
			}
		}
	}

	for _, m := range pageAcid.FindAllStringSubmatch(page, -1) {
		r := PercentRange{Min: m[2], Max: m[3]}
		if _, err := r.Range(); err != nil {
			return Page{}, fmt.Errorf("%s: %s acid: %w", p.Slug, strings.ToLower(m[1]), err)
		}

		if m[1] == "Alpha" {
			p.AlphaAcids = r
		} else {
			p.BetaAcids = r
		}
	}

	return p, nil
}

// fraction converts a percentage to a decimal fraction with four decimals.
func fraction(percent float64) float64 {
	return math.Round(percent*100) / 10000
}

// links returns the slugs of the hop pages linked, in order.
func links(s string) []string {
	var slugs []string
	for _, m := range pageHopLink.FindAllStringSubmatch(s, -1) {
		slugs = append(slugs, m[1])
	}

	return slugs
}

func submatch(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return text(m[1])
	}

	return ""
}

// profile returns the long profile of the page as plain text, its
// paragraphs joined into one.
func profile(page string) string {
	if m := pageProfile.FindStringSubmatch(page); m != nil {
		return text(m[1])
	}

	return ""
}

// text returns HTML as plain text, its spaces collapsed.
func text(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTag.ReplaceAllString(s, ""))), " ")
}
