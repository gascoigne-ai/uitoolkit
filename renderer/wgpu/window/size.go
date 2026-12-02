package wgpuwindow

import (
	"fmt"
	"image"
	"math"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// supportedFeatures are the options of the neutral window this renderer honors,
// on every system. Icon is refused by Check: X11 until backlog task
// 019y-wgpu-x11-icon, macOS for good, as its windows have none of their own.
var supportedFeatures = []window.Feature{window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen}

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

// checkConfig is Check of the config for this renderer on this system.
func checkConfig(config window.Config) error {
	return config.Check("the wgpu renderer on "+systemName, supportedFeatures...)
}
