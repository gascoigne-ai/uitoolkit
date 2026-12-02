package wgpuwindow

import (
	"errors"
	"image"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

func TestEachSystemHonorsItsFeatures(t *testing.T) {
	icon := window.Icon(image.NewNRGBA(image.Rect(0, 0, 16, 16)))
	tests := []struct {
		name   string
		system string
		config window.Config
		// refused is the feature of the *window.UnsupportedError wanted; zero is
		// no error.
		refused window.Feature
	}{
		{"X11 shows an icon", x11Name, window.NewConfig(icon), 0},
		{"X11 honors all four", x11Name, window.NewConfig(window.Resizable(), window.MinSize(10, 10), window.Fullscreen(), icon), 0},
		{"macOS refuses an icon for good", macOSName, window.NewConfig(icon), window.FeatureIcon},
		{"macOS honors the rest", macOSName, window.NewConfig(window.Resizable(), window.MinSize(10, 10), window.Fullscreen()), 0},
		{"a system of no table row honors nothing", "plan9", window.NewConfig(window.Resizable()), window.FeatureResizable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := checkConfig(test.system, test.config)

			if test.refused == 0 {
				if err != nil {
					t.Errorf("checkConfig returned %v, want none", err)
				}
				return
			}
			var unsupported *window.UnsupportedError
			if !errors.As(err, &unsupported) || unsupported.Feature != test.refused ||
				unsupported.Platform != "the wgpu renderer on "+test.system {
				t.Errorf("checkConfig returned %#v, want an UnsupportedError of %v on the wgpu renderer on %s", err, test.refused, test.system)
			}
			if !errors.Is(err, errors.ErrUnsupported) {
				t.Errorf("error %v does not wrap ErrUnsupported", err)
			}
		})
	}
}
