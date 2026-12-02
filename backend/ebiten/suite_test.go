package ebitenrender_test

import (
	"flag"
	"path/filepath"
	"testing"

	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

var update = flag.Bool("update", false, "rewrite the goldens of internal/rendertest")

// Ebitengine is the reference of the suite: it draws the goldens, so it passes
// them with no tolerance.
func TestSuite(t *testing.T) {
	var options []rendertest.SuiteOption
	if *update {
		options = append(options, rendertest.WriteGoldens(filepath.Join("..", "..", "internal", "rendertest", "testdata", "golden")))
	}
	rendertest.RunSuite(t, ebitenrender.NewDevice(), rendertest.Tolerance{}, options...)
}
