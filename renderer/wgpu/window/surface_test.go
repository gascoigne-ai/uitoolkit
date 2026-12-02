package wgpuwindow

import (
	"testing"

	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

func TestChooseSurfacePrefersUnormAndViewsSRGBAsUnorm(t *testing.T) {
	const (
		drawBGRA, drawRGBA = wgpurender.FormatBGRA8Unorm, wgpurender.FormatRGBA8Unorm
		bgra, rgba         = webgpu.TextureFormatBGRA8Unorm, webgpu.TextureFormatRGBA8Unorm
		bgraSRGB, rgbaSRGB = webgpu.TextureFormatBGRA8UnormSrgb, webgpu.TextureFormatRGBA8UnormSrgb
		opaque, auto       = webgpu.CompositeAlphaModeOpaque, webgpu.CompositeAlphaModeAuto
		premultiplied      = webgpu.CompositeAlphaMode(2)
		other              = webgpu.TextureFormatR8Unorm
	)
	tests := []struct {
		name    string
		formats []webgpu.TextureFormat
		alpha   []webgpu.CompositeAlphaMode
		want    surfaceChoice
		refused bool
	}{
		{name: "BGRA over RGBA and sRGB", formats: []webgpu.TextureFormat{bgraSRGB, rgba, bgra},
			alpha: []webgpu.CompositeAlphaMode{premultiplied, opaque}, want: surfaceChoice{bgra, bgra, drawBGRA, opaque}},
		{name: "RGBA over sRGB", formats: []webgpu.TextureFormat{bgraSRGB, rgba},
			alpha: []webgpu.CompositeAlphaMode{opaque}, want: surfaceChoice{rgba, rgba, drawRGBA, opaque}},
		{name: "an sRGB surface is viewed as unorm", formats: []webgpu.TextureFormat{rgbaSRGB, bgraSRGB},
			alpha: []webgpu.CompositeAlphaMode{opaque}, want: surfaceChoice{bgraSRGB, bgra, drawBGRA, opaque}},
		{name: "sRGB RGBA alone", formats: []webgpu.TextureFormat{other, rgbaSRGB},
			alpha: []webgpu.CompositeAlphaMode{premultiplied}, want: surfaceChoice{rgbaSRGB, rgba, drawRGBA, auto}},
		{name: "no format, as for a window that is gone", alpha: []webgpu.CompositeAlphaMode{opaque}, refused: true},
		{name: "no format the renderer draws", formats: []webgpu.TextureFormat{other}, refused: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := chooseSurface(webgpu.SurfaceCapabilities{Formats: test.formats, AlphaModes: test.alpha})

			if (err != nil) != test.refused {
				t.Fatalf("error %v, want refused %v", err, test.refused)
			}
			if got != test.want {
				t.Errorf("chose %+v, want %+v", got, test.want)
			}
		})
	}
}
