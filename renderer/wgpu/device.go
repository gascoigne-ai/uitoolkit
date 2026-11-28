package wgpurender

import (
	"fmt"
	"image"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/render/text"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// defaultReadTimeout bounds the wait of ReadPixels for the GPU. It is long
// because a software adapter under emulation is slow.
const defaultReadTimeout = 2 * time.Minute

// deviceOptions are the settings of a device; zero values are the defaults.
type deviceOptions struct {
	readTimeout time.Duration
}

// Device is the render.Device of the wgpu renderer. It and its canvases are
// used by one goroutine at a time.
type Device struct {
	port        gpu
	pipelines   pipelineCache
	frame       frame
	readTimeout time.Duration
	// buffer holds the instances; it is zero until the first draw.
	buffer   webgpu.Buffer
	capacity uint64
	// deferred is what is released after the next submit that leaves no pass
	// recorded: a recorded pass never names a view that is gone.
	deferred []release
}

var _ render.Device = (*Device)(nil)

func newDeviceOn(port gpu, options deviceOptions) *Device {
	if options.readTimeout == 0 {
		options.readTimeout = defaultReadTimeout
	}
	return &Device{port: port, pipelines: pipelineCache{}, readTimeout: options.readTimeout}
}

// release frees what the device made. The device and queue it draws with stay
// their owner's.
func (device *Device) release() {
	device.releaseDeferred()
	if device.buffer != 0 {
		device.port.release(release{buffer: device.buffer})
		device.buffer, device.capacity = 0, 0
	}
	device.port.close()
}

// NewFontSource implements render.Device.
func (device *Device) NewFontSource(data []byte) (render.FontSource, error) {
	source, err := text.NewFontSource(data)
	if err != nil {
		return nil, err
	}
	return source, nil
}

// NewOffscreen implements render.Device. It panics when a side is below one or
// the GPU makes no texture.
func (device *Device) NewOffscreen(width, height int) render.Offscreen {
	if width < 1 || height < 1 {
		panic(fmt.Sprintf("wgpurender: offscreen of %d by %d pixels", width, height))
	}
	texture, view, err := device.port.newTarget(width, height, offscreenFormat)
	if err != nil {
		panic(fmt.Errorf("wgpurender: offscreen of %d by %d pixels: %w", width, height, err))
	}
	made := &target{texture: texture, view: view, format: offscreenFormat, size: image.Pt(width, height)}
	return &offscreen{canvas: canvas{device: device, target: made, clip: image.Rect(0, 0, width, height)}}
}

// NewImage implements render.Device.
func (device *Device) NewImage(image.Image) render.Image {
	panic("wgpurender: images come with task 013")
}
