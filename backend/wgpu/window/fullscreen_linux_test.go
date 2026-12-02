//go:build linux && (amd64 || arm64)

package wgpuwindow

import (
	"errors"
	"image"
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// The window manager reads _NET_WM_STATE when it maps a window, so the state is
// there before Run maps it. The server of the test has no window manager: the
// window is still 320 by 240 when it is shown, drawn and run in.
func TestFullscreenIsAskedOfTheWindowManagerBeforeMap(t *testing.T) {
	fixed := window.NewConfig(window.Title("live test"), window.Size(320, 240), window.Fullscreen())
	tests := []struct {
		name       string
		config     window.Config
		wantStates []string
		limits     [4]int
	}{
		{"a resizable window", liveConfig(window.Fullscreen()), []string{"_NET_WM_STATE_FULLSCREEN"}, [4]int{}},
		{"a fixed window has no size limits to keep", fixed, []string{"_NET_WM_STATE_FULLSCREEN"}, [4]int{}},
		{"a window that is not asked", liveConfig(), nil, [4]int{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			window := openLiveWith(t, test.config)

			states := window.server.States(window.id)
			minWidth, minHeight, maxWidth, maxHeight := window.server.SizeLimits(window.id)

			if !slices.Equal(states, test.wantStates) {
				t.Errorf("_NET_WM_STATE %v before Run, want %v", states, test.wantStates)
			}
			if limits := [4]int{minWidth, minHeight, maxWidth, maxHeight}; limits != test.limits {
				t.Errorf("size limits %v, want %v", limits, test.limits)
			}
		})
	}
}

func TestAFullscreenWindowWithNoWindowManagerRunsAtItsSize(t *testing.T) {
	live := openLiveWith(t, liveConfig(window.Fullscreen()))
	host := &liveHost{}
	host.update = func() error {
		if host.draws > 2 {
			return errDone
		}
		return nil
	}

	if err := live.Run(host); !errors.Is(err, errDone) {
		t.Fatalf("Run: %v", err)
	}

	if width, height := live.server.Size(live.id); image.Pt(width, height) != image.Pt(320, 240) || host.size != image.Pt(320, 240) {
		t.Errorf("the window is %dx%d and the canvas %v, want 320x240 both", width, height, host.size)
	}
}
