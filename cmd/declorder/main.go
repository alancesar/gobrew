// Command declorder runs the declorder analyzer.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"gobrew/internal/declorder"
)

func main() {
	singlechecker.Main(declorder.Analyzer)
}
