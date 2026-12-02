//go:build linux && (amd64 || arm64)

package wgpuwindow

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// The window manager reads _NET_WM_ICON when it maps a window, so the property
// is there before Run maps it.
func TestTheIconReachesTheWindowManager(t *testing.T) {
	wide := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	wide.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 128})
	wide.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	blue := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	blue.SetNRGBA(0, 0, color.NRGBA{B: 255, A: 255})

	tests := []struct {
		name   string
		config window.Config
		want   []uint64
	}{
		{"two sizes, in order", liveConfig(window.Icon(wide, blue)),
			[]uint64{2, 1, 0x80ff0000, 0xff00ff00, 1, 1, 0xff0000ff}},
		{"a window with no icon has no property", liveConfig(), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			live := openLiveWith(t, test.config)

			got := live.server.Icon(live.id)

			if !slices.Equal(got, test.want) {
				t.Errorf("_NET_WM_ICON %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestNewRefusesAnIconTooLargeForX11(t *testing.T) {
	openLive(t) // skips or fails where no window opens at all
	config := liveConfig(window.Icon(image.NewNRGBA(image.Rect(0, 0, 1025, 1))))

	made, err := New(config)

	if made != nil {
		made.Close()
		t.Fatal("New made a window with an icon X cannot hold")
	}
	var unsupported *window.UnsupportedError
	if err == nil || errors.As(err, &unsupported) || !strings.HasPrefix(err.Error(), "wgpu window: ") ||
		!strings.Contains(err.Error(), "icon 0") {
		t.Errorf("New returned %v, want a plain error that starts with \"wgpu window: \" and names the icon", err)
	}
}
