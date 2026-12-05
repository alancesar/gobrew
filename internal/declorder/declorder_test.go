package declorder_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"gobrew/internal/declorder"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), declorder.Analyzer, "a", "entity", "widget")
}
