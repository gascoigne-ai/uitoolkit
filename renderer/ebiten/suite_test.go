package ebitenrender_test

import (
	"flag"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render/rendertest"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
)

var update = flag.Bool("update", false, "rewrite the goldens of render/rendertest")

// Ebitengine is the reference of the suite: it draws the goldens, so it passes
// them with no tolerance.
func TestSuite(t *testing.T) {
	var options []rendertest.SuiteOption
	if *update {
		options = append(options, rendertest.WriteGoldens(filepath.Join("..", "..", "render", "rendertest", "testdata", "golden")))
	}
	rendertest.RunSuite(t, ebitenrender.NewDevice(), rendertest.Tolerance{}, options...)
}
