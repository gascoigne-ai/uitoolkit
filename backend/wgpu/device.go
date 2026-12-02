package wgpurender

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/draw"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// Device is the render.Device of the wgpu renderer. It and its canvases are
// used by one goroutine at a time.
type Device struct{ engine *draw.Device }

var _ render.Device = (*Device)(nil)

// NewFontSource implements render.Device.
func (device *Device) NewFontSource(data []byte) (render.FontSource, error) {
	return device.engine.NewFontSource(data)
}

// NewOffscreen implements render.Device. It panics when a side is below one or
// the GPU makes no texture.
func (device *Device) NewOffscreen(width, height int) render.Offscreen {
	return device.engine.NewOffscreen(width, height)
}

// NewImage implements render.Device. It panics when the picture is empty or has
// a side past maxTextureSide, or the GPU makes no texture.
func (device *Device) NewImage(img image.Image) render.Image {
	return device.engine.NewImage(img)
}
