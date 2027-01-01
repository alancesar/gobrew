// Command yeastgen generates seed/yeast_insert.sql from beer-analytics: the
// site's yeast pages, extracted into seed/yeast_pages.csv with the
// alternative names of its yeast list, and laboratory-verified overrides in
// seed/yeast_overrides.csv.
//
// To take a new snapshot of the pages, save them and the yeast list, and
// extract them:
//
//	mkdir pages && curl -s https://www.beer-analytics.com/sitemap.xml |
//	  grep -oE 'https://www.beer-analytics.com/yeasts/(ale|lager|wheat|brett-bacteria|wine-cider)/[^/<]+/' |
//	  while read -r u; do curl -s "$u" -o "pages/$(basename "$u").html"; sleep 1; done
//	curl -s https://www.beer-analytics.com/yeasts/ -o yeasts.html
//	go run ./cmd/yeastgen extract -pages pages -index yeasts.html
//
// Then run, from backend/:
//
//	go run ./cmd/yeastgen
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "extract" {
		err = extract(os.Args[2:])
	} else {
		err = generate(os.Args[1:])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "yeastgen:", err)
		os.Exit(1)
	}
}

// extract parses the saved pages and yeast list into seed/yeast_pages.csv.
func extract(args []string) error {
	fs := flag.NewFlagSet("extract", flag.ExitOnError)
	dir := fs.String("pages", "", "directory of the saved yeast pages")
	indexPath := fs.String("index", "", "the saved yeast list, https://www.beer-analytics.com/yeasts/")
	out := fs.String("out", "seed/yeast_pages.csv", "CSV file to write")
	_ = fs.Parse(args)

	if *dir == "" || *indexPath == "" {
		fs.Usage()
		os.Exit(2)
	}

	list, err := os.ReadFile(*indexPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}

	index, err := ParseIndex(string(list))
	if err != nil {
		return fmt.Errorf("%s: %w", *indexPath, err)
	}

	pages, err := readPages(*dir)
	if err != nil {
		return err
	}

	if len(index) != len(pages) {
		return fmt.Errorf("%d pages, but %d yeasts in the list", len(pages), len(index))
	}

	for i := range pages {
		terms, ok := index[pages[i].Slug]
		if !ok {
			return fmt.Errorf("%s: not in the yeast list", pages[i].Slug)
		}

		pages[i].AddAltNames(terms)
	}

	var buf bytes.Buffer
	if err := WritePages(&buf, pages); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "yeastgen: %d pages\n", len(pages))

	return os.WriteFile(*out, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

// generate writes seed/yeast_insert.sql.
func generate(args []string) error {
	fs := flag.NewFlagSet("yeastgen", flag.ExitOnError)
	pagesPath := fs.String("pages", "seed/yeast_pages.csv", "the yeast pages, extracted")
	overridesPath := fs.String("overrides", "seed/yeast_overrides.csv", "laboratory-verified overrides per yeast")
	out := fs.String("out", "seed/yeast_insert.sql", "SQL file to write")
	_ = fs.Parse(args)

	pages, err := parseFile(*pagesPath, ParsePages)
	if err != nil {
		return err
	}

	overrides, err := parseFile(*overridesPath, ReadOverrides)
	if err != nil {
		return err
	}

	c, err := Build(pages, overrides)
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
	for _, d := range c.Dropped {
		fmt.Fprintln(os.Stderr, "yeastgen: dropped", d)
	}

	var products, aliased, tolerance int

	for _, y := range c.Yeasts {
		if y.Product != "" {
			products++
		}

		if len(y.AltNames) > 0 {
			aliased++
		}

		if y.Tolerance != "" || y.ToleranceABV != 0 {
			tolerance++
		}
	}

	fmt.Fprintf(os.Stderr, "yeastgen: %d yeasts (%d overridden), %d laboratories; %d with a product code, "+
		"%d with an alcohol tolerance, %d with alternative names\n",
		len(c.Yeasts), c.Overridden, len(c.Laboratories), products, tolerance, aliased)
}
