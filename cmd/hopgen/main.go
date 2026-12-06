// Command hopgen generates seed/hop_insert.sql from seed/hop_base.csv, the
// earlier hop catalog, and hops.csv of beer-analytics, with the acids and
// profiles of the site's hop pages.
//
// Save hops.csv and the pages first:
//
//	curl -LO https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/hops.csv
//	mkdir pages && curl -s https://www.beer-analytics.com/sitemap.xml |
//	  grep -oE 'https://www.beer-analytics.com/hops/(aroma|bittering|dual-purpose)/[^/<]+/' |
//	  while read -r u; do curl -s "$u" -o "pages/$(basename "$u").html"; sleep 1; done
//
// Then run, from the repository root:
//
//	go run ./cmd/hopgen -csv hops.csv -pages pages
//
// Without -pages, the new hops have no acids or description.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	csvPath := flag.String("csv", "", "hops.csv of beer-analytics")
	basePath := flag.String("base", "seed/hop_base.csv", "the hops kept from the earlier catalog")
	pagesDir := flag.String("pages", "", "directory of the saved hop pages, for acids and profiles")
	out := flag.String("out", "seed/hop_insert.sql", "SQL file to write")
	flag.Parse()

	if *csvPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*csvPath, *basePath, *pagesDir, *out); err != nil {
		fmt.Fprintln(os.Stderr, "hopgen:", err)
		os.Exit(1)
	}
}

func run(csvPath, basePath, pagesDir, outPath string) error {
	rows, err := parseFile(csvPath, ParseCSV)
	if err != nil {
		return err
	}

	pages, err := readPages(pagesDir)
	if err != nil {
		return err
	}

	for _, name := range AttachPages(rows, pages) {
		fmt.Fprintln(os.Stderr, "hopgen: page of no hops.csv row:", name)
	}

	base, err := parseFile(basePath, ParseBase)
	if err != nil {
		return err
	}

	c, err := Build(base, rows)
	if err != nil {
		return err
	}

	report(c, len(base))

	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		return err
	}

	return os.WriteFile(outPath, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

func parseFile[T any](path string, parse func(io.Reader) ([]T, error)) ([]T, error) {
	f, err := os.Open(path) // #nosec G304 -- path given by the user
	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	values, err := parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return values, nil
}

// readPages parses the .html files of the directory.
func readPages(dir string) ([]Page, error) {
	if dir == "" {
		return nil, nil
	}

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

func report(c Catalog, base int) {
	for _, s := range c.Matched {
		fmt.Fprintln(os.Stderr, "hopgen: matched", s)
	}

	for _, s := range c.Conflicts {
		fmt.Fprintln(os.Stderr, "hopgen: left out", s)
	}

	for _, s := range c.Unresolved {
		fmt.Fprintln(os.Stderr, "hopgen: unresolved substitute", s)
	}

	terms := slices.Sorted(maps.Keys(c.Unmapped))
	fmt.Fprintf(os.Stderr, "hopgen: unmapped aromas: %s\n", strings.Join(terms, ", "))

	alpha, described := 0, 0

	for _, h := range c.Hops {
		if h.AlphaAcids.Valid {
			alpha++
		}

		if h.Description != "" {
			described++
		}
	}

	fmt.Fprintf(os.Stderr, "hopgen: %d hops, %d from the base catalog, %d added; %d with alpha acids, "+
		"%d with a description; %d unresolved substitutes\n",
		len(c.Hops), base, c.Added, alpha, described, len(c.Unresolved))
}
