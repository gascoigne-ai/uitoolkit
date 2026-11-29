package wgpurender

import (
	"fmt"
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

const (
	bytesPerPixel = 4
	// rowAlignment is what WebGPU asks of the bytes of a row in a copy from a
	// texture into a buffer.
	rowAlignment = 256
)

// offscreen is a render.Offscreen: a canvas on a texture of its own.
type offscreen struct {
	canvas
	// readback is made by the first ReadPixels and kept until Release.
	readback webgpu.Buffer
}

var _ render.Offscreen = (*offscreen)(nil)

// Clear implements render.Offscreen.
func (o *offscreen) Clear() {
	o.use()
	o.device.beforeWrite(o.target)
	o.device.frame.clear(o.target)
}

// Release implements render.Offscreen. What was recorded on it before stays
// recorded.
func (o *offscreen) Release() {
	o.use()
	o.target.state = targetReleased
	gone := release{texture: o.target.texture, view: o.target.view, buffer: o.readback}
	if o.target.sampled != nil {
		gone.bind = o.target.sampled.bind
	}
	o.device.deferred = append(o.device.deferred, gone)
}

// ReadPixels implements render.Offscreen. It submits the offscreen passes
// recorded so far and waits for the GPU; the interface has no error, so it
// panics when the device reports one or the wait times out.
func (o *offscreen) ReadPixels() *image.RGBA {
	o.use()
	picture, err := o.read()
	if err != nil {
		panic(fmt.Errorf("wgpurender: read pixels: %w", err))
	}
	return picture
}

func (o *offscreen) read() (*image.RGBA, error) {
	width, height := o.target.size.X, o.target.size.Y
	row := width * bytesPerPixel
	padded := (row + rowAlignment - 1) / rowAlignment * rowAlignment
	size := uint64(padded) * uint64(height)
	if o.readback == 0 {
		buffer, err := o.device.port.newBuffer(size, bufferReadback)
		if err != nil {
			return nil, err
		}
		o.readback = buffer
	}
	copied := &readbackCopy{texture: o.target.texture, buffer: o.readback, width: width, height: height, bytesPerRow: padded}
	if err := o.device.flush(copied); err != nil {
		return nil, err
	}
	data, err := o.device.port.read(o.readback, size, o.device.readTimeout)
	if err != nil {
		return nil, err
	}
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		copy(picture.Pix[y*picture.Stride:], data[y*padded:y*padded+row])
	}
	return picture, nil
}
