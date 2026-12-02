package wgpurender

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// TestExportedAPINamesNoForeignType holds the exported API of this module,
// window included, to the toolkit's own types: a host that calls it imports no
// Ebitengine, purego or webgpu package, and never a uintptr. The exceptions are
// listed in .harness/architecture/toolkit.md and must match them.
func TestExportedAPINamesNoForeignType(t *testing.T) {
	rendertest.CheckAPI(t, ".", []string{
		"github.com/hajimehoshi/ebiten/v2",
		"github.com/ebitengine/purego",
	}, map[string]string{
		"NewNative": "the one place a host hands in the raw C pointer of a handle it made with its own binding",
	})
}
