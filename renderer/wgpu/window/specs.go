package wgpuwindow

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoa"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// x11Spec is the window of config for X11, at the physical pixels of its size
// and minimum.
func x11Spec(config window.Config, pixels, minimum image.Point) x11.Spec {
	return x11.Spec{Title: config.Title(), Width: pixels.X, Height: pixels.Y,
		MinWidth: minimum.X, MinHeight: minimum.Y, Resizable: config.Resizable(), Fullscreen: config.Fullscreen(),
		Icon: config.Icon()}
}

// cocoaSpec is the window of config for AppKit; a point is a logical pixel.
func cocoaSpec(config window.Config) cocoa.Spec {
	width, height := config.Size()
	minWidth, minHeight := config.MinSize()
	return cocoa.Spec{Title: config.Title(), Width: width, Height: height,
		MinWidth: minWidth, MinHeight: minHeight, Resizable: config.Resizable(), Fullscreen: config.Fullscreen()}
}
