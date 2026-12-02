package ebitenrender_test

import (
	"runtime/debug"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// The report names the renderer and the version of the library it was built
// with, so the system report needs no knowledge of Ebitengine.
func TestReadGraphicsNamesEbitengineAndItsVersion(t *testing.T) {
	g := ebitenrender.ReadGraphics()
	if g.Renderer != "Ebitengine" {
		t.Errorf("Renderer = %q, want Ebitengine", g.Renderer)
	}
	want := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/hajimehoshi/ebiten/v2" {
				want = dep.Version
			}
		}
	}
	if g.RendererVersion != want {
		t.Errorf("RendererVersion = %q, want %q", g.RendererVersion, want)
	}
	if g.Library == "" {
		t.Error("Library is empty, want the graphics library of the run loop")
	}
}

// A window that has drawn nothing reports no frames, though Ebitengine runs one
// at every refresh.
func TestWindowReadGraphicsCountsDrawnFramesNotRefreshes(t *testing.T) {
	win := ebitenrender.NewWindow(window.NewConfig())
	if got := win.ReadGraphics(); got.FPS != 0 || got.Renderer != "Ebitengine" {
		t.Errorf("FPS %v, renderer %q before any frame, want 0 and Ebitengine", got.FPS, got.Renderer)
	}
}
