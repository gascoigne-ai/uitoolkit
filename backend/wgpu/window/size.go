package wgpuwindow

import (
	"fmt"
	"image"
	"math"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// The window systems by the name Check says them, and the key of
// featuresBySystem.
const (
	x11Name   = "X11"
	macOSName = "macOS"
)

// featuresBySystem are the options of the neutral window this renderer honors,
// by window system. A system outside the table honors none, as the table of
// featuresByOS of the Ebitengine renderer does; Check then refuses the first
// option asked. macOS has no window icon: the Dock icon is
// desktop.SetDockIcon, so Icon is refused there for good.
var featuresBySystem = map[string][]window.Feature{
	x11Name:   {window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen, window.FeatureIcon},
	macOSName: {window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen},
}

// physicalSizes returns the size and the smallest size of the window in
// physical pixels at scale. The size is at least 1 a side; a minimum side of 0
// stays 0, which is no minimum. It fails when a side of the size is past
// maxSide.
func physicalSizes(config window.Config, scale float64) (size, minimum image.Point, err error) {
	scaled := func(logical int) int { return int(math.Round(float64(logical) * scale)) }
	width, height := config.Size()
	size = image.Pt(max(scaled(width), 1), max(scaled(height), 1))
	if size.X > maxSide || size.Y > maxSide {
		return image.Point{}, image.Point{}, fmt.Errorf("a size of %d by %d pixels at scale %v: each side is at most %d",
			size.X, size.Y, scale, maxSide)
	}
	minWidth, minHeight := config.MinSize()
	return size, image.Pt(scaled(minWidth), scaled(minHeight)), nil
}

// checkConfig is Check of the config for this renderer on system, one of the
// names above or any other, which honors nothing.
func checkConfig(system string, config window.Config) error {
	return config.Check("the wgpu renderer on "+system, featuresBySystem[system]...)
}
