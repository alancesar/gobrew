package main

import (
	"errors"
	"html"
	"regexp"
	"strings"
)

var (
	pageURL     = regexp.MustCompile(`<meta property="og:url" content="https://www\.beer-analytics\.com/yeasts/([a-z-]+)/([a-z0-9-]+)/">`)
	pageTitle   = regexp.MustCompile(`(?s)<h1>(.*?)</h1>`)
	pageProduct = regexp.MustCompile(`(?s)<small[^>]*>(.*?)</small>`)
	pageDetail  = regexp.MustCompile(`(?s)<dt>([^<]+):</dt>\s*<dd[^>]*>(.*?)</dd>`)
	pageProfile = regexp.MustCompile(`(?s)<div class="detail-long-description">(.*?)</div>`)
	pageRange   = regexp.MustCompile(`^(-?[\d.]+) – (-?[\d.]+)°C$`)
	indexItem   = regexp.MustCompile(`(?s)<li data-search-term="([^"]*)">\s*(?:<strong>)?<a href="/yeasts/[a-z-]+/([a-z0-9-]+)/">`)
	htmlTag     = regexp.MustCompile(`<[^>]+>`)
)

type (
	// Page is a yeast page of beer-analytics, its values as the page shows
	// them: Form "Dry", Flocculation "Medium-High", Attenuation and
	// TolerancePercent in percent without the sign, temperatures in °C.
	// Tolerance is a level, or TolerancePercent a percentage: a page shows
	// one or neither. Empty when the page shows no value. AltNames come
	// from the yeast list of the site.
	Page struct {
		Slug             string
		Type             string
		Laboratory       string
		Name             string
		Product          string
		Form             string
		Attenuation      string
		Flocculation     string
		Tolerance        string
		TolerancePercent string
		TemperatureMin   string
		TemperatureMax   string
		AltNames         []string
		Description      string
	}

	// Index holds the search terms of each yeast in the yeast list of the
	// site, by slug.
	Index map[string][]string
)

// AddAltNames sets the alternative names of the page from its search
// terms: the terms in capitals that are neither the product code nor part
// of the name. The other terms are the name without its brand and its
// lowercase spellings.
func (p *Page) AddAltNames(terms []string) {
	name := strings.ToLower(p.Name)

	p.AltNames = nil
	for _, t := range terms {
		if t != strings.ToLower(t) && t != p.Product && !strings.Contains(name, strings.ToLower(t)) {
			p.AltNames = append(p.AltNames, t)
		}
	}
}

// ParsePage reads a saved yeast page of beer-analytics.
func ParsePage(page string) (Page, error) {
	url := pageURL.FindStringSubmatch(page)
	title := pageTitle.FindStringSubmatch(page)

	if url == nil || title == nil {
		return Page{}, errors.New("not a yeast page: no URL or title")
	}

	lab, name, ok := strings.Cut(text(pageProduct.ReplaceAllString(title[1], "")), " · ")
	if !ok {
		return Page{}, errors.New("no laboratory in the title")
	}

	p := Page{Slug: url[2], Type: url[1], Laboratory: lab, Name: name}

	if m := pageProduct.FindStringSubmatch(title[1]); m != nil {
		p.Product = text(m[1])
	}

	for _, m := range pageDetail.FindAllStringSubmatch(page, -1) {
		v := text(m[2])

		switch m[1] {
		case "Form":
			p.Form = v
		case "Attenuation":
			p.Attenuation = strings.TrimSuffix(v, "%")
		case "Flocculation":
			p.Flocculation = v
		case "Tolerance":
			if pct, ok := strings.CutSuffix(v, "%"); ok {
				p.TolerancePercent = pct
			} else {
				p.Tolerance = v
			}
		case "Temperature":
			r := pageRange.FindStringSubmatch(v)
			if r == nil {
				return Page{}, errors.New("temperature " + v + " is not a range in °C")
			}

			p.TemperatureMin, p.TemperatureMax = r[1], r[2]
		}
	}

	if m := pageProfile.FindStringSubmatch(page); m != nil {
		p.Description = text(m[1])
	}

	return p, nil
}

// ParseIndex reads the search terms of the yeast list of beer-analytics.
func ParseIndex(page string) (Index, error) {
	items := indexItem.FindAllStringSubmatch(page, -1)
	if len(items) == 0 {
		return nil, errors.New("not the yeast list: no yeasts")
	}

	index := make(Index, len(items))

	for _, m := range items {
		for t := range strings.SplitSeq(html.UnescapeString(m[1]), ",") {
			if t = strings.TrimSpace(t); t != "" {
				index[m[2]] = append(index[m[2]], t)
			}
		}
	}

	return index, nil
}

// text returns HTML as plain text, its spaces collapsed.
func text(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTag.ReplaceAllString(s, ""))), " ")
}
