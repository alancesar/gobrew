// Command hopgen generates seed/hop_insert.sql from beer-analytics: the
// site's hop pages, extracted into seed/hop_pages.csv, with the countries of
// hops.csv, the flavor categories of flavors.csv, and grower-verified acid
// overrides in seed/hop_overrides.csv.
//
// To take a new snapshot of the pages, save them and extract them:
//
//	mkdir pages && curl -s https://www.beer-analytics.com/sitemap.xml |
//	  grep -oE 'https://www.beer-analytics.com/hops/(aroma|bittering|dual-purpose)/[^/<]+/' |
//	  while read -r u; do curl -s "$u" -o "pages/$(basename "$u").html"; sleep 1; done
//	go run ./cmd/hopgen extract -pages pages
//
// Then, with hops.csv and flavors.csv saved, run from backend/:
//
//	curl -LO https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/hops.csv
//	curl -LO https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/flavors.csv
//	go run ./cmd/hopgen -csv hops.csv -flavors flavors.csv
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "extract" {
		err = extract(os.Args[2:])
	} else {
		err = generate(os.Args[1:])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "hopgen:", err)
		os.Exit(1)
	}
}

// extract parses the saved pages into seed/hop_pages.csv.
func extract(args []string) error {
	fs := flag.NewFlagSet("extract", flag.ExitOnError)
	dir := fs.String("pages", "", "directory of the saved hop pages")
	out := fs.String("out", "seed/hop_pages.csv", "CSV file to write")
	_ = fs.Parse(args)

	if *dir == "" {
		fs.Usage()
		os.Exit(2)
	}

	pages, err := readPages(*dir)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := WritePages(&buf, pages); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "hopgen: %d pages\n", len(pages))

	return os.WriteFile(*out, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

// generate writes seed/hop_insert.sql.
func generate(args []string) error {
	fs := flag.NewFlagSet("hopgen", flag.ExitOnError)
	csvPath := fs.String("csv", "", "hops.csv of beer-analytics, for the countries")
	flavorsPath := fs.String("flavors", "", "flavors.csv of beer-analytics, for the flavor categories")
	pagesPath := fs.String("pages", "seed/hop_pages.csv", "the hop pages, extracted")
	overridesPath := fs.String("overrides", "seed/hop_overrides.csv", "grower acid overrides per hop")
	out := fs.String("out", "seed/hop_insert.sql", "SQL file to write")
	_ = fs.Parse(args)

	if *csvPath == "" || *flavorsPath == "" {
		fs.Usage()
		os.Exit(2)
	}

	origin, err := parseFile(*csvPath, ParseCSV)
	if err != nil {
		return err
	}

	flavors, err := parseFile(*flavorsPath, ParseFlavors)
	if err != nil {
		return err
	}

	pages, err := parseFile(*pagesPath, ParsePages)
	if err != nil {
		return err
	}

	overrides, err := parseFile(*overridesPath, ReadOverrides)
	if err != nil {
		return err
	}

	c, err := Build(pages, origin, flavors, overrides)
	if err != nil {
		return err
	}

	report(c)

	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		return err
	}

	return os.WriteFile(*out, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

func parseFile[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	var zero T

	f, err := os.Open(path) // #nosec G304 -- path given by the user
	if err != nil {
		return zero, err
	}

	defer func() { _ = f.Close() }()

	values, err := parse(f)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", path, err)
	}

	return values, nil
}

// readPages parses the .html files of the directory.
func readPages(dir string) ([]Page, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var pages []Page

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".html" {
			continue
		}

		b, err := os.ReadFile(filepath.Join(dir, e.Name())) // #nosec G304 -- directory given by the user
		if err != nil {
			return nil, err
		}

		p, err := ParsePage(string(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}

		pages = append(pages, p)
	}

	return pages, nil
}

func report(c Catalog) {
	if len(c.SelfLinks) > 0 {
		fmt.Fprintf(os.Stderr, "hopgen: links to the page itself left out: %s\n", strings.Join(c.SelfLinks, ", "))
	}

	var alpha, beta, described, aliased, pairings int

	for _, h := range c.Hops {
		if h.AlphaAcids.Valid {
			alpha++
		}

		if h.BetaAcids.Valid {
			beta++
		}

		if h.Description != "" {
			described++
		}

		if len(h.AltNames) > 0 {
			aliased++
		}

		pairings += len(h.Pairings)
	}

	fmt.Fprintf(os.Stderr, "hopgen: %d hops (%d overridden), %d flavors; %d with alpha acids, %d with beta acids, "+
		"%d with a description, %d with alternative names; %d pairings\n",
		len(c.Hops), c.Overridden, len(c.Flavors), alpha, beta, described, aliased, pairings)
}
