package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Field labels of a style description, as printed in the guidelines.
const (
	labelOverallImpression   = "Overall Impression"
	labelAroma               = "Aroma"
	labelAppearance          = "Appearance"
	labelFlavor              = "Flavor"
	labelMouthfeel           = "Mouthfeel"
	labelComments            = "Comments"
	labelHistory             = "History"
	labelIngredients         = "Characteristic Ingredients"
	labelShortIngredients    = "Ingredients"
	labelStyleComparison     = "Style Comparison"
	labelEntryInstructions   = "Entry Instructions"
	labelDefinedTypes        = "Currently Defined Types"
	labelVitalStatistics     = "Vital Statistics"
	labelStrengthClasses     = "Strength classifications"
	labelCommercialExamples  = "Commercial Examples"
	labelTags                = "Tags"
	labelSuggestedPlacement  = "Suggested style placement"
	runningHeader            = "BJCP Beer Style Guidelines – 2021 Edition"
	firstCategoryHeader      = "1. STANDARD AMERICAN BEER"
	specialtyIPAParent       = "21B"
	specialtyIPAPrefix       = "Specialty IPA"
	historicalBeerCategory   = 27
	historicalBeerCode       = "27A"
	historicalBeerPrefix     = "Historical Beer"
	tagReferenceStart        = "Category Tag Meaning"
	appendixLocalStylesTitle = "APPENDIX B: LOCAL STYLES"
)

var (
	// labels lists every field label; a line that starts with one of them
	// followed by a colon starts that field. Matching ignores case, because a
	// few styles write "Overall impression" or "Commercial examples".
	labels = []string{
		labelOverallImpression, labelAroma, labelAppearance, labelFlavor,
		labelMouthfeel, labelComments, labelHistory, labelIngredients,
		labelShortIngredients, labelStyleComparison, labelEntryInstructions,
		labelDefinedTypes, labelVitalStatistics, labelStrengthClasses,
		labelCommercialExamples, labelTags, labelSuggestedPlacement,
	}

	// foreignLabels open the Spanish or Portuguese text that precedes the
	// English description of some local styles (Appendix B).
	foreignLabels = []string{"Impresión general:", "Impressão Geral:"}

	pageMarker      = regexp.MustCompile(`^<<<PAGE \d+>>>$`)
	categoryHeader  = regexp.MustCompile(`^(\d{1,2})\. ([A-Z][A-Z ,&'-]+)$`)
	styleHeader     = regexp.MustCompile(`^(\d{1,2})([A-G])\. (.+)$`)
	localHeader     = regexp.MustCompile(`^X(\d)\. (.+)$`)
	subStyleHeader  = regexp.MustCompile(`^(` + specialtyIPAPrefix + `|` + historicalBeerPrefix + `): ([A-Z][\w -]+)$`)
	localGroup      = regexp.MustCompile(`^[A-Z][a-z]+( [A-Z][a-z]+)? Styles$`)
	sectionBreak    = regexp.MustCompile(`^(INTRODUCTION TO |APPENDIX [A-Z]:)`)
	placementNumber = regexp.MustCompile(`Category (\d{1,2})`)
	tagName         = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)
	pageNumber      = regexp.MustCompile(`^(\d+|[ivxlc]+)$`)
)

type (
	// Category is a BJCP category, numbered 1 to 34.
	Category struct {
		ID   int
		Name string
	}

	// Style is one style description from the guidelines.
	Style struct {
		// Code is the BJCP code, zero-padded ("01A") or a local style ("X4").
		Code string
		// CategoryID is 0 for the local styles of Appendix B.
		CategoryID int
		// SuggestedCategoryID is where a local style is entered in
		// competitions; 0 when the guidelines give none.
		SuggestedCategoryID int
		Name                string
		Introduction        string
		// Fields holds the text of each field, keyed by its label.
		Fields map[string]string
	}

	// Guidelines is the parsed content of the guidelines.
	Guidelines struct {
		Categories []Category
		Styles     []Style
		// TagReference lists the tags of the "Style Tag Reference" table.
		TagReference []string
	}

	// block is the raw text of a style or a category: its header and lines.
	block struct {
		style    *Style
		category int
		lines    []string
	}

	// splitter cuts the lines into one block per category introduction and per
	// style.
	splitter struct {
		blocks     []block
		categories []Category
		cur        *block
		category   int // -1 outside the categories
		appendixB  bool
	}
)

func (sp *splitter) flush() {
	if sp.cur != nil {
		sp.blocks = append(sp.blocks, *sp.cur)
		sp.cur = nil
	}
}

func (sp *splitter) start(b block) {
	sp.flush()
	sp.cur = &b
}

func (sp *splitter) add(l string) {
	if sp.cur != nil {
		sp.cur.lines = append(sp.cur.lines, l)
	}
}

// line handles a line of categories 1 to 34.
func (sp *splitter) line(l string) {
	if m := categoryHeader.FindStringSubmatch(l); m != nil {
		sp.category, _ = strconv.Atoi(m[1])
		sp.categories = append(sp.categories, Category{ID: sp.category, Name: titleCase(m[2])})
		sp.start(block{category: sp.category})
		return
	}
	if sp.category <= 0 {
		return
	}
	if m := styleHeader.FindStringSubmatch(l); m != nil {
		code := fmt.Sprintf("%02s%s", m[1], m[2])
		sp.start(block{category: sp.category, style: &Style{Code: code, CategoryID: sp.category, Name: m[3]}})
		return
	}
	if m := subStyleHeader.FindStringSubmatch(l); m != nil {
		s := &Style{Code: historicalBeerCode, CategoryID: sp.category, Name: m[2]}
		if m[1] == specialtyIPAPrefix {
			s.Code, s.Name = specialtyIPAParent, specialtyIPAPrefix+" - "+m[2]
		}
		sp.start(block{category: sp.category, style: s})
		return
	}
	sp.add(l)
}

// localLine handles a line of Appendix B.
func (sp *splitter) localLine(l string) {
	m := localHeader.FindStringSubmatch(l)
	if m == nil {
		sp.add(l)
		return
	}
	code := "X" + m[1]
	if sp.cur != nil && sp.cur.style != nil && sp.cur.style.Code == code {
		return // the header is repeated with the translated text
	}
	sp.start(block{style: &Style{Code: code, Name: m[2]}})
}

// Parse reads the text of the guidelines, as written by tools/pdftext.py.
func Parse(text string) (Guidelines, error) {
	lines := cleanLines(text)

	var g Guidelines
	tags, err := parseTagReference(lines)
	if err != nil {
		return g, err
	}
	g.TagReference = tags

	start := indexOf(lines, firstCategoryHeader)
	if start < 0 {
		return g, fmt.Errorf("parse: %q not found", firstCategoryHeader)
	}
	blocks, categories := splitBlocks(lines[start:])
	g.Categories = categories

	categoryEntry := map[int]string{}
	for _, b := range blocks {
		if b.style == nil {
			fields, _, err := splitFields(b.lines)
			if err != nil {
				return g, fmt.Errorf("parse: category %d: %w", b.category, err)
			}
			categoryEntry[b.category] = fields[labelEntryInstructions]
		}
	}

	var parent *Style
	for _, b := range blocks {
		if b.style == nil {
			continue
		}
		s, err := buildStyle(b)
		if err != nil {
			return g, fmt.Errorf("parse: %s %s: %w", b.style.Code, b.style.Name, err)
		}
		if s.Code == specialtyIPAParent && s.Name == specialtyIPAPrefix {
			parent = &s
			continue
		}
		inherit(&s, parent, categoryEntry)
		g.Styles = append(g.Styles, s)
	}
	return g, nil
}

// inherit gives the sub-styles of 21B the introduction and entry
// instructions of the 21B entry, and the historical beers the entry
// instructions of category 27, when they have none of their own.
func inherit(s, parent *Style, categoryEntry map[int]string) {
	if s.Fields[labelEntryInstructions] != "" {
		return
	}
	switch {
	case s.Code == specialtyIPAParent && parent != nil:
		s.Fields[labelEntryInstructions] = parent.Fields[labelEntryInstructions]
		if s.Introduction == "" {
			s.Introduction = parent.Introduction
		}
	case s.Code == historicalBeerCode:
		s.Fields[labelEntryInstructions] = categoryEntry[historicalBeerCategory]
	}
}

// cleanLines splits the text into lines with single spaces and drops page
// markers, running headers and empty lines. Some extractors put the page number on a
// line of its own next to the running header; that line is dropped too.
func cleanLines(text string) []string {
	var (
		out        []string
		afterTitle bool
	)
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.Join(strings.Fields(strings.ReplaceAll(line, "\uFFFC", "")), " ")
		if line == "" || pageMarker.MatchString(line) {
			continue
		}
		if strings.Contains(line, runningHeader) {
			if n := len(out); line == runningHeader && n > 0 && pageNumber.MatchString(out[n-1]) {
				out = out[:n-1]
			}
			afterTitle = line == runningHeader
			continue
		}
		if afterTitle && pageNumber.MatchString(line) {
			afterTitle = false
			continue
		}
		afterTitle = false
		out = append(out, line)
	}
	return out
}

func indexOf(lines []string, s string) int {
	for i, l := range lines {
		if l == s {
			return i
		}
	}
	return -1
}

// parseTagReference reads the tag names of the "Style Tag Reference" table.
// The table comes either one row per line ("pale-color straw to gold") or
// one cell per line, with the header split into "Category", "Tag" and
// "Meaning"; then only a line that holds a single name is a tag.
func parseTagReference(lines []string) ([]string, error) {
	start := indexOf(lines, tagReferenceStart)
	cells := false
	if start < 0 {
		start = indexOf(lines, "Category")
		cells = start >= 0 && start+2 < len(lines) && lines[start+1] == "Tag" && lines[start+2] == "Meaning"
		if !cells {
			start = -1
		}
	}
	end := indexOf(lines, firstCategoryHeader)
	if start < 0 || end < start {
		return nil, errors.New("parse: style tag reference not found")
	}
	var tags []string
	for _, l := range lines[start:end] {
		name, rest, _ := strings.Cut(l, " ")
		if tagName.MatchString(name) && (!cells || rest == "") {
			tags = append(tags, name)
		}
	}
	return tags, nil
}

// splitBlocks cuts the lines into blocks and returns the categories found.
func splitBlocks(lines []string) ([]block, []Category) {
	var sp splitter
	for _, l := range lines {
		switch {
		case sectionBreak.MatchString(l):
			sp.flush()
			sp.appendixB = l == appendixLocalStylesTitle
			sp.category = -1
		case localGroup.MatchString(l):
			sp.flush()
		case sp.appendixB:
			sp.localLine(l)
		default:
			sp.line(l)
		}
	}
	sp.flush()
	return sp.blocks, sp.categories
}

// buildStyle splits a style block into its fields.
func buildStyle(b block) (Style, error) {
	s := *b.style
	lines := b.lines

	if p, ok := extractField(lines, labelSuggestedPlacement); ok {
		if m := placementNumber.FindStringSubmatch(p); m != nil {
			s.SuggestedCategoryID, _ = strconv.Atoi(m[1])
		}
	}
	if hasForeignText(lines) {
		i := indexOfLabel(lines, labelOverallImpression)
		if i < 0 {
			return s, errors.New("no English description")
		}
		lines = lines[i:]
	}

	fields, intro, err := splitFields(lines)
	if err != nil {
		return s, err
	}
	s.Fields = fields
	s.Introduction = intro
	if s.CategoryID == 0 {
		s.Introduction = "" // what precedes a local style is its name in English
	}
	return s, nil
}

func hasForeignText(lines []string) bool {
	for _, l := range lines {
		for _, f := range foreignLabels {
			if strings.HasPrefix(l, f) {
				return true
			}
		}
	}
	return false
}

// labelOf returns the label that starts the line and the text after it.
func labelOf(line string) (label, rest string, ok bool) {
	for _, lb := range labels {
		if len(line) > len(lb) && strings.EqualFold(line[:len(lb)], lb) && line[len(lb)] == ':' {
			return lb, strings.TrimSpace(line[len(lb)+1:]), true
		}
	}
	return "", "", false
}

func indexOfLabel(lines []string, label string) int {
	for i, l := range lines {
		if lb, _, ok := labelOf(l); ok && lb == label {
			return i
		}
	}
	return -1
}

// extractField returns the joined text of the first field with the label.
func extractField(lines []string, label string) (string, bool) {
	i := indexOfLabel(lines, label)
	if i < 0 {
		return "", false
	}
	_, rest, _ := labelOf(lines[i])
	parts := []string{rest}
	for _, l := range lines[i+1:] {
		if _, _, ok := labelOf(l); ok {
			break
		}
		parts = append(parts, l)
	}
	return joinLines(parts), true
}

// splitFields groups the lines by field. The text before the first label is
// the introduction. A label that appears twice is an error.
func splitFields(lines []string) (fields map[string]string, intro string, err error) {
	fields = map[string]string{}
	var (
		label string
		parts []string
		pre   []string
	)
	flush := func() error {
		if label == "" {
			return nil
		}
		if _, dup := fields[label]; dup {
			return fmt.Errorf("field %q appears twice", label)
		}
		fields[label] = joinLines(parts)
		return nil
	}
	for _, l := range lines {
		if lb, rest, ok := labelOf(l); ok {
			if err := flush(); err != nil {
				return nil, "", err
			}
			label, parts = lb, []string{rest}
			continue
		}
		if label == "" {
			pre = append(pre, l)
		} else {
			parts = append(parts, l)
		}
	}
	if err := flush(); err != nil {
		return nil, "", err
	}
	if v, ok := fields[labelShortIngredients]; ok {
		fields[labelIngredients] = v
		delete(fields, labelShortIngredients)
	}
	return fields, joinLines(pre), nil
}

// joinLines joins wrapped lines with a space. The guidelines do not
// hyphenate words at line ends, so a line that ends with a hyphen after a
// letter was broken inside a compound ("light-" + "bodied",
// "Specialty-" + "Type") and is joined without a space.
func joinLines(parts []string) string {
	var sb strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if sb.Len() > 0 && !endsInCompound(sb.String()) {
			sb.WriteByte(' ')
		}
		sb.WriteString(p)
	}
	return sb.String()
}

func endsInCompound(s string) bool {
	rest, ok := strings.CutSuffix(s, "-")
	if !ok {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(rest)
	return unicode.IsLetter(r)
}

// titleCase turns an upper-case category heading into a name:
// "AMBER AND BROWN AMERICAN BEER" -> "Amber and Brown American Beer".
func titleCase(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		switch w {
		case "ipa":
			words[i] = "IPA"
		case "and", "or", "of":
		default:
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
