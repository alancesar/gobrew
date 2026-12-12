package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Statistic names, in the order the SQL columns use them.
const (
	statABV = "ABV"
	statOG  = "OG"
	statFG  = "FG"
	statIBU = "IBUs"
	statSRM = "SRM"
)

var (
	statNames = []string{statABV, statOG, statFG, statIBU, statSRM}

	// statToken matches a statistic label ("IBUs:" or "IBU:") or a range with an
	// optional percent sign and qualifier ("3.5 – 5.0% (table)").
	statToken = regexp.MustCompile(
		`(?P<label>OG|FG|IBUs?|SRM|ABV):` +
			`|(?P<min>\d+(?:\.\d+)?)%?\s*[–-]\s*(?P<max>\d+(?:\.\d+)?)(?P<pct>%)?` +
			`(?:\s*\((?P<qual>[a-z]+)\))?`)

	// textLabel matches a statistic label that follows other text.
	textLabel = regexp.MustCompile(`\s+(OG|FG|IBUs?|SRM|ABV):`)
)

type (
	// Range is an inclusive interval of a statistic.
	Range struct {
		Min, Max float64
		// Text is the range as printed ("5.0 – 7.0%").
		Text string
		// Qualifier names the variant the range applies to ("pale"), if any.
		Qualifier string
	}

	// Stats are the vital statistics of a style. Ranges is empty when the
	// guidelines give them as text only; Notes then holds that text.
	Stats struct {
		Ranges map[string]Range
		Notes  string
	}
)

// ParseStats reads the "Vital Statistics" text. Each statistic must have
// at least one range, or none of them may have one. When a statistic has
// ranges per variant (25B Saison), the range is their envelope and Notes
// lists the variants.
func ParseStats(text string) (Stats, error) {
	byStat, err := tokenizeStats(text)
	if err != nil {
		return Stats{}, err
	}
	if len(byStat) == 0 {
		return Stats{Notes: textNotes(text)}, nil
	}

	s := Stats{Ranges: map[string]Range{}}
	var notes []string
	for _, name := range statNames {
		rs := byStat[name]
		if len(rs) == 0 {
			return Stats{}, fmt.Errorf("stats: no %s range in %q", name, text)
		}
		env := Range{Min: rs[0].Min, Max: rs[0].Max}
		qualified := false
		for _, r := range rs {
			env.Min, env.Max = min(env.Min, r.Min), max(env.Max, r.Max)
			qualified = qualified || r.Qualifier != ""
		}
		s.Ranges[name] = env
		if qualified {
			notes = append(notes, name+": "+describe(rs))
		}
	}
	if len(notes) > 0 {
		s.Notes = strings.Join(notes, "; ")
	}
	return s, nil
}

// tokenizeStats assigns each range to its statistic. The layout can put the
// variant ranges of a statistic after the next label ("SRM: 5 – 14 (pale)
// ABV: 3.5 – 5.0% (table) 15 – 22 (dark)"), so a range with a percent sign
// belongs to ABV and one without it to the last other label.
func tokenizeStats(text string) (map[string][]Range, error) {
	byStat := map[string][]Range{}
	var label, lastNonABV string
	for _, m := range statToken.FindAllStringSubmatch(text, -1) {
		get := func(name string) string { return m[statToken.SubexpIndex(name)] }
		if l := get("label"); l != "" {
			label = strings.TrimSuffix(l, "s")
			if label == "IBU" {
				label = statIBU
			}
			if label != statABV {
				lastNonABV = label
			}
			continue
		}
		if label == "" {
			continue
		}
		lo, err1 := strconv.ParseFloat(get("min"), 64)
		hi, err2 := strconv.ParseFloat(get("max"), 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("stats: bad range %q", m[0])
		}
		target := label
		if label == statABV && get("pct") == "" && lastNonABV != "" {
			target = lastNonABV
		}
		r := Range{Min: lo, Max: hi, Qualifier: get("qual")}
		r.Text = get("min") + " – " + get("max") + get("pct")
		if target == statABV && r.Text[len(r.Text)-1] != '%' {
			r.Text += "%"
		}
		byStat[target] = append(byStat[target], r)
	}
	return byStat, nil
}

// textNotes returns statistics given as text, with the statistics
// separated by semicolons ("OG: varies ...; FG: varies ...").
func textNotes(text string) string {
	text = strings.TrimSuffix(text, ".")
	return textLabel.ReplaceAllString(text, "; $1:")
}

func describe(rs []Range) string {
	parts := make([]string, len(rs))
	for i, r := range rs {
		parts[i] = r.Text
		if r.Qualifier != "" {
			parts[i] += " (" + r.Qualifier + ")"
		}
	}
	return strings.Join(parts, ", ")
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
