//go:build darwin && (amd64 || arm64)

package wgpuwindow

import (
	"image"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoatest"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// AppKit enters full screen only after a buffer of the layer has been swapped
// (Ebitengine issue 2599), so the window opens at its size and enters after the
// first presented frame, a fixed window as a resizable one. The test leaves it as
// the green button does. It opens a window over the whole screen of the one who
// runs it, for a moment.
func TestFullscreenEntersAfterTheFirstFrame(t *testing.T) {
	tests := []struct {
		name   string
		config window.Config
	}{
		{"a resizable window", liveConfig(window.Fullscreen())},
		{"a fixed window", window.NewConfig(window.Title("uitoolkit test"), window.Size(320, 240), window.Fullscreen())},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			withConfig(t, test.config, func(window liveWindow) {
				if cocoatest.FullScreen(window.id) {
					t.Error("the window is in full screen before the first frame")
				}
				screen := image.Pt(window.pixelsOf(int(cocoatest.ScreenWidth(window.id))), window.pixelsOf(240))
				host := &liveHost{}
				window.runSteps(host,
					step{"the window enters full screen", func() {},
						func(render.InputState) bool {
							return cocoatest.FullScreen(window.id) && host.size.X == screen.X && host.size.Y > screen.Y
						}},
					// AppKit ignores a toggle while it is still moving to the Space.
					step{"the animation is over", func() {}, settled(60)},
					step{"the user leaves full screen", func() { cocoatest.ToggleFullScreen(window.id) },
						func(render.InputState) bool {
							return !cocoatest.FullScreen(window.id) && host.size == image.Pt(window.pixelsOf(320), window.pixelsOf(240))
						}},
					// DidExitFullScreen comes after the bit is gone, and a window closed in
					// the animation leaves the next one no Space to enter.
					step{"the animation is over again", func() {}, settled(60)},
				)

				if got, want := cocoatest.Resizable(window.id), test.config.Resizable(); got != want {
					t.Errorf("the window is resizable: %v, want %v: the bit added for full screen is taken back", got, want)
				}
				if cocoatest.FullScreen(window.id) {
					t.Error("the window is back in full screen, which is entered once")
				}
			})
		})
	}
}

// settled is true once it has been asked count times.
func settled(count int) func(render.InputState) bool {
	return func(render.InputState) bool {
		count--
		return count <= 0
	}
}
