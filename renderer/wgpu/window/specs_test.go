package wgpuwindow

import (
	"image"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

func TestSpecsCarryFullscreen(t *testing.T) {
	tests := []struct {
		name   string
		config window.Config
		want   bool
	}{
		{"asked", window.NewConfig(window.Fullscreen()), true},
		{"not asked", window.NewConfig(), false},
		{"asked of a resizable window", window.NewConfig(window.Resizable(), window.Fullscreen()), true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			x11 := x11Spec(test.config, image.Pt(640, 480), image.Point{})
			cocoa := cocoaSpec(test.config)

			if x11.Fullscreen != test.want || cocoa.Fullscreen != test.want {
				t.Errorf("Fullscreen of the X11 spec %v and of the AppKit one %v, want %v both",
					x11.Fullscreen, cocoa.Fullscreen, test.want)
			}
		})
	}
}

func TestSpecsCarryTheRestOfTheConfig(t *testing.T) {
	config := window.NewConfig(window.Title("demo"), window.Size(300, 200), window.MinSize(100, 50), window.Resizable())

	x11 := x11Spec(config, image.Pt(450, 300), image.Pt(150, 75))
	cocoa := cocoaSpec(config)

	if x11.Title != "demo" || x11.Width != 450 || x11.Height != 300 || x11.MinWidth != 150 || x11.MinHeight != 75 || !x11.Resizable {
		t.Errorf("X11 spec %+v, want the title, the physical size and minimum, resizable", x11)
	}
	if cocoa.Title != "demo" || cocoa.Width != 300 || cocoa.Height != 200 || cocoa.MinWidth != 100 || cocoa.MinHeight != 50 || !cocoa.Resizable {
		t.Errorf("AppKit spec %+v, want the title, the size and minimum in points, resizable", cocoa)
	}
}
