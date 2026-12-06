// Command yeastgen generates seed/yeast_insert.sql from yeasts.csv of
// beer-analytics, with the descriptions of BrewUnited's yeast database.
//
// Save both sources first:
//
//	curl -LO https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/yeasts.csv
//	curl -o yeast_database.html https://www.brewunited.com/yeast_database.php
//
// Then run, from the repository root:
//
//	go run ./cmd/yeastgen -csv yeasts.csv -html yeast_database.html
//
// Without -html, the yeasts have no description.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	csvPath := flag.String("csv", "", "yeasts.csv of beer-analytics")
	htmlPath := flag.String("html", "", "the saved BrewUnited yeast database page, for the descriptions")
	out := flag.String("out", "seed/yeast_insert.sql", "SQL file to write")
	flag.Parse()

	if *csvPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*csvPath, *htmlPath, *out); err != nil {
		fmt.Fprintln(os.Stderr, "yeastgen:", err)
		os.Exit(1)
	}
}

func run(csvPath, htmlPath, outPath string) error {
	f, err := os.Open(csvPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}

	rows, err := ParseCSV(f)
	_ = f.Close()

	if err != nil {
		return err
	}

	notes, err := readNotes(htmlPath)
	if err != nil {
		return err
	}

	c, err := Build(rows, notes)
	if err != nil {
		return err
	}

	report(c, len(notes))

	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		return err
	}

	return os.WriteFile(outPath, buf.Bytes(), 0o644) // #nosec G306 -- a seed file in the repository
}

func readNotes(path string) ([]Note, error) {
	if path == "" {
		return nil, nil
	}

	page, err := os.ReadFile(path) // #nosec G304 -- path given by the user
	if err != nil {
		return nil, err
	}

	rows, err := Parse(string(page))
	if err != nil {
		return nil, err
	}

	notes := make([]Note, len(rows))
	for i, row := range rows {
		notes[i] = NewNote(row)
	}

	return notes, nil
}

func report(c Catalog, notes int) {
	for _, d := range c.Dropped {
		fmt.Fprintln(os.Stderr, "yeastgen: dropped", d)
	}

	if len(c.Suffixed) > 0 {
		fmt.Fprintf(os.Stderr, "yeastgen: slugs disambiguated with a suffix: %s\n", strings.Join(c.Suffixed, ", "))
	}

	described := 0

	for _, y := range c.Yeasts {
		if y.Description != "" || y.BestFor != "" {
			described++
		}
	}

	for _, n := range c.Unmatched {
		fmt.Fprintf(os.Stderr, "yeastgen: unmatched note: %s %s %s\n", n.Laboratory, n.Product, n.Name)
	}

	fmt.Fprintf(os.Stderr, "yeastgen: %d yeasts, %d laboratories, %d with a description; %d notes, %d unmatched\n",
		len(c.Yeasts), len(c.Laboratories), described, notes, len(c.Unmatched))
}
