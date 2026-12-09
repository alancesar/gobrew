package layout_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"gobrew/internal/layout"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), layout.Analyzer, "a", "entity", "store", "widget")
}
