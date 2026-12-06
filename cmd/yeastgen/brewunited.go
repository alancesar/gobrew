package main

import (
	"regexp"
	"strings"
)

var (
	// productPattern matches a product code: WLP001, 1056, US-05, W-34/70,
	// CL-0010, 71B-1122. It must also contain a digit.
	productPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9/-]*$`)
	nonAlnum       = regexp.MustCompile(`[^a-z0-9]+`)

	// noteLaboratories maps BrewUnited's laboratories to those of yeasts.csv.
	noteLaboratories = map[string]string{
		"DCL/Fermentis":   "Fermentis",
		"Danstar":         "Lallemand",
		"Lallemand - Lal": "Lallemand",
		"Munton-Fison":    "Muntons",
	}

	// noteProducts maps BrewUnited's product codes to those of yeasts.csv.
	noteProducts = map[string]string{
		"71B-1122": "71B",
		"K1V-1116": "V1116",
	}

	// noteNames maps BrewUnited's names, by laboratory, to those of
	// yeasts.csv where the product was renamed.
	noteNames = map[string]string{
		"Lallemand/London":           "London English-Style Ale", // Danstar London ESB
		"Lallemand/Munich":           "Munich Classic Wheat Beer",
		"Coopers/Cooper Ale":         "Coopers Ale",
		"Red Star/Pasteur Champagne": "Premier Blanc",
	}

	// accents spells letters without their accents, for slugs and names
	// compared.
	accents = strings.NewReplacer(
		"ä", "a", "å", "a", "æ", "ae", "é", "e", "ñ", "n", "ò", "o", "ö", "o", "ø", "o", "ü", "u",
		"ß", "ss", "’", "",
	)

	// spacedProducts are product codes with a space, which the first word
	// of the name does not hold.
	spacedProducts = []string{"RC 212"}

	// typos fixes misspelled names.
	typos = strings.NewReplacer(
		"Munuch", "Munich",
		"Noth-Eastern", "North-Eastern", //nolint:misspell // the typo being fixed
		"Lambucus", "Lambicus",
	)

	// nameNoise are the words left out when names are compared.
	nameNoise = map[string]bool{"yeast": true, "ale": true, "strain": true}
)

type (
	// Note is the description of a yeast on BrewUnited, with the laboratory,
	// product code and name it is matched by.
	Note struct {
		Laboratory  string
		Product     string
		Name        string
		Description string
		BestFor     string
	}
)

// NewNote reads the row of BrewUnited's table: the laboratory as in
// yeasts.csv, the product code split from the name, and the notes.
func NewNote(row Row) Note {
	lab := row.Laboratory
	if renamed, ok := noteLaboratories[lab]; ok {
		lab = renamed
	}

	name := typos.Replace(row.Name)
	name = strings.TrimPrefix(name, "Array ") // a stray word in two names
	name = strings.TrimPrefix(name, "- ")     // a dash where there is no product code
	product, name := splitProduct(name)

	if renamed, ok := noteProducts[product]; ok {
		product = renamed
	}

	if renamed, ok := noteNames[lab+"/"+name]; ok {
		name = renamed
	}

	return Note{
		Laboratory:  lab,
		Product:     product,
		Name:        name,
		Description: row.Description,
		BestFor:     row.BestFor,
	}
}

// splitProduct splits the product code from the name: the first word, or the
// last one when the first is not a code. A code repeated at the end is
// dropped.
func splitProduct(name string) (product, rest string) {
	for _, p := range spacedProducts {
		if after, ok := strings.CutPrefix(name, p+" "); ok {
			return p, after
		}
	}

	words := strings.Fields(name)
	if len(words) < 2 {
		return "", name
	}

	if first := words[0]; isProduct(first) {
		words = words[1:]
		if len(words) > 1 && words[len(words)-1] == first {
			words = words[:len(words)-1]
		}

		return first, strings.Join(words, " ")
	}

	// A code at the end has letters too, unlike "Denny's Favorite 50".
	if last := words[len(words)-1]; isProduct(last) && strings.ContainsAny(last, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return last, strings.Join(words[:len(words)-1], " ")
	}

	return "", name
}

func isProduct(word string) bool {
	return productPattern.MatchString(word) && strings.ContainsAny(word, "0123456789")
}

// productKey compares product codes without case and punctuation: "D-47"
// and "D47" are the same code.
func productKey(lab, product string) string {
	if product == "" {
		return ""
	}

	return "code:" + lab + ":" + nonAlnum.ReplaceAllString(strings.ToLower(product), "")
}

// nameKey compares names without case, punctuation and the words of
// nameNoise: "Nottingham Ale Yeast" and "Nottingham" are the same name.
func nameKey(lab, name string) string {
	var words []string

	for w := range strings.FieldsSeq(nonAlnum.ReplaceAllString(accents.Replace(strings.ToLower(name)), " ")) {
		if !nameNoise[w] {
			words = append(words, w)
		}
	}

	if len(words) == 0 {
		return ""
	}

	return "name:" + lab + ":" + strings.Join(words, " ")
}
