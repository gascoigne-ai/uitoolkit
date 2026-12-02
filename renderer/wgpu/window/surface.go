package wgpuwindow

import (
	"fmt"
	"slices"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// surfaceChoice is how the surface of the window is configured. viewFormat is
// what its textures are drawn through, never sRGB: the renderer blends the
// colors as they are.
type surfaceChoice struct {
	format, viewFormat webgpu.TextureFormat
	alpha              webgpu.CompositeAlphaMode
}

// surfaceFormats are the formats a surface may have, the preferred first, each
// with the format of its views. The slice is scanned once; the order is the
// point of it.
var surfaceFormats = []struct{ format, view webgpu.TextureFormat }{
	{webgpu.TextureFormatBGRA8Unorm, webgpu.TextureFormatBGRA8Unorm},
	{webgpu.TextureFormatRGBA8Unorm, webgpu.TextureFormatRGBA8Unorm},
	{webgpu.TextureFormatBGRA8UnormSrgb, webgpu.TextureFormatBGRA8Unorm},
	{webgpu.TextureFormatRGBA8UnormSrgb, webgpu.TextureFormatRGBA8Unorm},
}

// chooseSurface picks the configuration from what the surface takes: the first
// of surfaceFormats it lists, and an opaque window where it can be one. A
// surface whose window is gone lists no format.
func chooseSurface(capabilities webgpu.SurfaceCapabilities) (surfaceChoice, error) {
	for _, one := range surfaceFormats {
		if !slices.Contains(capabilities.Formats, one.format) {
			continue
		}
		choice := surfaceChoice{format: one.format, viewFormat: one.view, alpha: webgpu.CompositeAlphaModeAuto}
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
