// Command yeastgen generates seed/yeast_insert.sql from the yeast table of
// BrewUnited's yeast database, much of it from BeerSmith.
//
// Save the page first:
//
//	curl -o yeast_database.html https://www.brewunited.com/yeast_database.php
//
// Then run, from the repository root:
//
//	go run ./cmd/yeastgen -html yeast_database.html
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	page := flag.String("html", "", "the saved yeast database page")
	out := flag.String("out", "seed/yeast_insert.sql", "SQL file to write")
	flag.Parse()

	if *page == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*page, *out); err != nil {
		fmt.Fprintln(os.Stderr, "yeastgen:", err)
		os.Exit(1)
	}
}

func run(pagePath, outPath string) error {
	page, err := os.ReadFile(pagePath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}

	rows, err := Parse(string(page))
	if err != nil {
		return err
	}

	c, err := Build(rows)
	if err != nil {
		return err
	}

	if len(c.Suffixed) > 0 {
		fmt.Fprintf(os.Stderr, "yeastgen: slugs disambiguated with a suffix: %s\n",
			strings.Join(c.Suffixed, ", "))
	}

	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		return err
	}

	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil { // #nosec G306 -- a seed file in the repository
		return err
	}

	fmt.Fprintf(os.Stderr, "yeastgen: %d rows, %d duplicates dropped, %d yeasts, %d laboratories\n",
		len(rows), c.Duplicates, len(c.Yeasts), len(c.Laboratories))

	return nil
}
