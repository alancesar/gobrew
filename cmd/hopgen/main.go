// Command hopgen generates seed/hop_insert.sql from seed/hop_base.csv, the
// earlier hop catalog, and hops.csv of beer-analytics.
//
// Save hops.csv first:
//
//	curl -LO https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/hops.csv
//
// Then run, from the repository root:
//
//	go run ./cmd/hopgen -csv hops.csv
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

func main() {
	csvPath := flag.String("csv", "", "hops.csv of beer-analytics")
	basePath := flag.String("base", "seed/hop_base.csv", "the hops kept from the earlier catalog")
	out := flag.String("out", "seed/hop_insert.sql", "SQL file to write")
	flag.Parse()

	if *csvPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*csvPath, *basePath, *out); err != nil {
		fmt.Fprintln(os.Stderr, "hopgen:", err)
		os.Exit(1)
	}
}

func run(csvPath, basePath, outPath string) error {
	rows, err := parseFile(csvPath, ParseCSV)
	if err != nil {
		return err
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

	fmt.Fprintf(os.Stderr, "hopgen: %d hops, %d from the base catalog, %d added; %d unresolved substitutes\n",
		len(c.Hops), base, c.Added, len(c.Unresolved))
}
