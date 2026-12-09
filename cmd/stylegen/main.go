// Command stylegen generates seed/style_insert.sql from the text of the
// BJCP 2021 Style Guidelines and seed/style_overrides.csv.
//
// Extract the text of the guidelines first, with tools/pdftext.py (PyMuPDF).
// uv reads the script's inline metadata and runs it in an isolated
// environment with its dependencies:
//
//	curl -LO https://www.bjcp.org/wp-content/uploads/2025/02/2021_Guidelines_Beer_1.25.pdf
//	uv run tools/pdftext.py 2021_Guidelines_Beer_1.25.pdf guidelines.txt
//
// Or, in a virtual environment kept in the repository:
//
//	uv venv --python 3.14 .venv
//	uv pip install --python .venv "pymupdf~=2.2"
//	.venv/bin/python tools/pdftext.py 2021_Guidelines_Beer_1.25.pdf guidelines.txt
//
// Then run, from the repository root:
//
//	go run ./cmd/stylegen -text guidelines.txt
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	text := flag.String("text", "", "text of the guidelines, from tools/pdftext.py")
	overrides := flag.String("overrides", "seed/style_overrides.csv", "slug, country, glass and carbonation per style")
	out := flag.String("out", "seed/style_insert.sql", "SQL file to write")
	flag.Parse()

	if *text == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*text, *overrides, *out); err != nil {
		fmt.Fprintln(os.Stderr, "stylegen:", err)
		os.Exit(1)
	}
}

func run(textPath, overridesPath, outPath string) error {
	text, err := os.ReadFile(textPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}
	g, err := Parse(string(text))
	if err != nil {
		return err
	}
	f, err := os.Open(overridesPath) // #nosec G304 -- path given by the user
	if err != nil {
		return err
	}
	ov, err := ReadOverrides(f)
	_ = f.Close()
	if err != nil {
		return err
	}
	c, err := Build(g, ov)
	if err != nil {
		return err
	}
	if len(c.Unlisted) > 0 {
		fmt.Fprintf(os.Stderr, "stylegen: tags missing from the reference table: %s\n",
			strings.Join(c.Unlisted, ", "))
	}
	var buf bytes.Buffer
	if err := WriteSQL(&buf, c); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil { // #nosec G306 -- a seed file in the repository
		return err
	}
	fmt.Fprintf(os.Stderr, "stylegen: %d categories, %d styles, %d tags\n",
		len(c.Categories), len(c.Rows), len(c.Tags))
	return nil
}
