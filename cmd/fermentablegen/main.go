// Command fermentablegen generates seed/fermentable_insert.sql from Brewer's
// Friend's fermentables table, extracted into seed/fermentable_pages.csv.
//
// To take a new snapshot of the table, save the page as HTML and extract it:
//
//	go run ./cmd/fermentablegen extract -html fermentables.html
//
// Then run, from the repository root:
//
//	go run ./cmd/fermentablegen
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "extract" {
		err = extract(os.Args[2:])
	} else {
		err = generate(os.Args[1:])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "fermentablegen:", err)
		os.Exit(1)
	}
}

// extract parses the saved HTML page into seed/fermentable_pages.csv.
func extract(args []string) error {
	fs := flag.NewFlagSet("extract", flag.ExitOnError)
	htmlPath := fs.String("html", "", "saved Brewer's Friend fermentables HTML page")
	out := fs.String("out", "seed/fermentable_pages.csv", "CSV file to write")
	_ = fs.Parse(args)

	if *htmlPath == "" {
		fs.Usage()
		os.Exit(2)
	}

	raw, err := os.ReadFile(*htmlPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}

	pages, err := ParsePagesHTML(string(raw))
	if err != nil {
		return fmt.Errorf("%s: %w", *htmlPath, err)
	}

	var buf bytes.Buffer
	if err := WritePages(&buf, pages); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "fermentablegen: %d fermentables\n", len(pages))

	return os.WriteFile(*out, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

// generate writes seed/fermentable_insert.sql.
func generate(args []string) error {
	fs := flag.NewFlagSet("fermentablegen", flag.ExitOnError)
	pagesPath := fs.String("pages", "seed/fermentable_pages.csv", "the fermentables table, extracted")
	out := fs.String("out", "seed/fermentable_insert.sql", "SQL file to write")
	_ = fs.Parse(args)

	f, err := os.Open(*pagesPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}

	pages, err := ParsePages(f)
	_ = f.Close()

	if err != nil {
		return fmt.Errorf("%s: %w", *pagesPath, err)
	}

	c, err := Build(pages)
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

func report(c Catalog) {
	fmt.Fprintf(os.Stderr, "fermentablegen: %d fermentables (%d dropped)\n", len(c.Fermentables), len(c.Dropped))
	for _, d := range c.Dropped {
		fmt.Fprintf(os.Stderr, "fermentablegen: dropped: %s\n", d)
	}
}
