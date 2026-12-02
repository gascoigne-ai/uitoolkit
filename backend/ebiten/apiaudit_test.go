package ebitenrender

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// TestExportedAPINamesNoForeignType holds the exported API of this module to the
// toolkit's own types except where it is, by its purpose, a bridge to
// Ebitengine. The exceptions are listed in .harness/architecture/toolkit.md and
// must match them.
func TestExportedAPINamesNoForeignType(t *testing.T) {
	rendertest.CheckAPI(t, ".", []string{
		"github.com/hajimehoshi/ebiten/v2",
		"github.com/ebitengine/purego",
	}, map[string]string{
		"Device.NewCanvas": "a canvas on an *ebiten.Image of the host's own game",
		"KeyFromEbiten":    "the bridge from Ebitengine's keys",
		"KeyToEbiten":      "the bridge to Ebitengine's keys",
	})
}
