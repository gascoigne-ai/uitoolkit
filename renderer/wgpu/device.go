package wgpurender

import (
	"fmt"
	"image"
	"slices"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/render/text"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/glyphmask"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// defaultReadTimeout bounds the wait of ReadPixels for the GPU. It is long
// because a software adapter under emulation is slow.
const defaultReadTimeout = 2 * time.Minute

// deviceOptions are the settings of a device; zero values are the defaults.
type deviceOptions struct {
	readTimeout time.Duration
	// libraryPath is where NewDevice finds the loaded wgpu-native.
	libraryPath string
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
	paths    pathCache
	atlas    glyphAtlas
	lines    lineCache
	// masks rasterizes the glyphs the atlas misses, and outline is the scratch
	// they are read into.
	masks   glyphmask.Rasterizer
	outline []text.OutlineSegment
	// collected is the textures of the pictures the garbage collector took.
	collected collector
	// lost is whether the GPU device is gone: nothing is made or submitted
	// then, and every submit fails with errDeviceLost.
	lost bool

	// hostFormat is the format of the views Begin is given.
	hostFormat webgpu.TextureFormat
	// size is that of the last Resize; zero until the first.
	size  image.Point
	layer layer
}

var _ render.Device = (*Device)(nil)

func newDeviceOn(port gpu, options deviceOptions) *Device {
	if options.readTimeout == 0 {
		options.readTimeout = defaultReadTimeout
	}
	return &Device{port: port, pipelines: pipelineCache{}, readTimeout: options.readTimeout}
}

// use panics when the device may no longer be used.
func (device *Device) use() {
	if device.frame.phase == phaseReleased {
		panic("wgpurender: the device is released")
	}
}

// release frees what the device made, and gives back what it holds of the
// device and queue of a host.
func (device *Device) release() {
	device.deferred = append(device.deferred, device.dropLayer()...)
	device.deferred = append(device.deferred, device.paths.drop()...)
	device.deferred = append(device.deferred, device.atlas.drop()...)
	device.lines.drop()
	device.deferred = append(device.deferred, device.collected.take()...)
	device.releaseDeferred()
	if device.buffer != 0 {
		device.port.release(release{buffer: device.buffer})
		device.buffer, device.capacity = 0, 0
	}
	device.port.close()
	device.port.disown()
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
	device.use()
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

// checkLost reports whether err says that the GPU device is lost. The first time
// it does, what the device made to draw with is dropped: the path masks and
// the pages of the glyph atlas, with their bind groups, the UI layer and the
// pipelines. One
// Device draws on one GPU device, so no mask outlives it.
func (device *Device) checkLost(err error) bool {
	if !isLoss(err) {
		return false
	}
	if !device.lost {
		device.lost = true
		device.deferred = append(device.deferred, device.dropLayer()...)
		device.deferred = append(device.deferred, device.paths.drop()...)
		device.deferred = append(device.deferred, device.atlas.drop()...)
		// Nothing is submitted from now on, so no recorded pass is left to
		// name what goes.
		device.releaseDeferred()
		clear(device.pipelines)
		device.port.close()
	}
	return true
}

// isLoss reports whether any of the errors err holds is the loss of a device;
// errors.As would look at the first one the device reported alone.
func isLoss(err error) bool {
	switch found := err.(type) {
	case webgpu.DeviceError:
		return found.Lost
	case interface{ Unwrap() []error }:
		return slices.ContainsFunc(found.Unwrap(), isLoss)
	case interface{ Unwrap() error }:
		return isLoss(found.Unwrap())
	}
	return false
}
