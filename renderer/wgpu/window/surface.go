package wgpuwindow

import (
	"fmt"
	"slices"

	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// surfaceChoice is how the surface of the window is configured. viewFormat is
// what its textures are drawn through, never sRGB: the renderer blends the
// colors as they are. drawFormat is the viewFormat as the renderer names it.
type surfaceChoice struct {
	format, viewFormat webgpu.TextureFormat
	drawFormat         wgpurender.Format
	alpha              webgpu.CompositeAlphaMode
}

// surfaceFormats are the formats a surface may have, the preferred first, each
// with the format of its views, in wgpu-native's value and the renderer's. The
// slice is scanned once; the order is the point of it. The renderer's format is
// a column here and not a conversion of the view format, for the toolkit's Format
// is not wgpu-native's number.
var surfaceFormats = []struct {
	format, view webgpu.TextureFormat
	draw         wgpurender.Format
}{
	{webgpu.TextureFormatBGRA8Unorm, webgpu.TextureFormatBGRA8Unorm, wgpurender.FormatBGRA8Unorm},
	{webgpu.TextureFormatRGBA8Unorm, webgpu.TextureFormatRGBA8Unorm, wgpurender.FormatRGBA8Unorm},
	{webgpu.TextureFormatBGRA8UnormSrgb, webgpu.TextureFormatBGRA8Unorm, wgpurender.FormatBGRA8Unorm},
	{webgpu.TextureFormatRGBA8UnormSrgb, webgpu.TextureFormatRGBA8Unorm, wgpurender.FormatRGBA8Unorm},
}

// chooseSurface picks the configuration from what the surface takes: the first
// of surfaceFormats it lists, and an opaque window where it can be one. A
// surface whose window is gone lists no format.
func chooseSurface(capabilities webgpu.SurfaceCapabilities) (surfaceChoice, error) {
	for _, one := range surfaceFormats {
		if !slices.Contains(capabilities.Formats, one.format) {
			continue
		}
		choice := surfaceChoice{format: one.format, viewFormat: one.view, drawFormat: one.draw, alpha: webgpu.CompositeAlphaModeAuto}
		if slices.Contains(capabilities.AlphaModes, webgpu.CompositeAlphaModeOpaque) {
			choice.alpha = webgpu.CompositeAlphaModeOpaque
		}
		return choice, nil
	}
	if len(capabilities.Formats) == 0 {
		return surfaceChoice{}, fmt.Errorf("the surface lists no format: its window is gone, or the adapter cannot show it")
	}
	return surfaceChoice{}, fmt.Errorf("the surface lists no format the renderer draws, only %v", capabilities.Formats)
}
