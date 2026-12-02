package draw

import (
	"errors"
	"fmt"
	"image"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// HostTarget is what a host's frame is laid on, as the facade has checked it:
// the view is not zero and the format is one the renderer draws on. The two
// kinds of target the public API has, a view that keeps what it holds and a
// texture that is replaced whole, differ in Replace alone.
type HostTarget struct {
	View webgpu.TextureView
	// Format is that of the view when Replace is set; a view that is kept has
	// the format OpenHost was given.
	Format webgpu.TextureFormat
	// Viewport is the rectangle of the view the UI lies in; the zero rectangle
	// is the whole view. It is not looked at when Replace is set.
	Viewport image.Rectangle
	// Replace clears the view to transparent and lays the UI over that.
	Replace bool
}

// OpenHost is a Device on a WebGPU device and queue of a host, in the wgpu-native
// the host loaded from libraryPath, drawing on views of format. The device and
// queue are referenced until Release.
func OpenHost(device webgpu.Device, queue webgpu.Queue, format webgpu.TextureFormat, libraryPath string) (*Device, error) {
	port, err := openHost(device, queue, libraryPath)
	if err != nil {
		return nil, err
	}
	return newEmbeddedDevice(port, format), nil
}

func newEmbeddedDevice(port gpu, format webgpu.TextureFormat) *Device {
	device := newDeviceOn(port, deviceOptions{})
	device.hostFormat = format
	return device
}

// layerState is what the UI layer holds.
type layerState uint8

const (
	// layerNone is no texture: before the first Begin, and after a loss or
	// Release.
	layerNone layerState = iota
	// layerBlank is a transparent texture that no frame has drawn.
	layerBlank
	// layerDrawn holds the UI of the last frame that drew.
	layerDrawn
)

// layer is the texture of offscreenFormat that the UI of an embedded frame is
// drawn on and kept in, and that End lays over the host's view. It takes 4 bytes
// a pixel of the view; look at a layer of the UI's bounds alone when that, or
// laying the whole of it over the view, costs too much.
type layer struct {
	state layerState
	// size and gone, the texture, its view and bind group, are zero in
	// layerNone.
	size image.Point
	gone release
}

// dropLayer forgets the layer and returns what it held, to be released.
func (device *Device) dropLayer() []release {
	if device.layer.state == layerNone {
		return nil
	}
	gone := device.layer.gone
	device.layer = layer{}
	return []release{gone}
}

// makeLayer makes the layer be of the size of the last Resize. A new one is
// blank; the old one is released by the next Begin.
func (device *Device) makeLayer() error {
	if device.layer.state != layerNone && device.layer.size == device.size {
		return nil
	}
	texture, view, err := device.port.newTarget(device.size.X, device.size.Y, offscreenFormat)
	var bind webgpu.BindGroup
	if err == nil {
		if bind, err = device.port.bindGroup(view); err != nil {
			device.port.release(release{texture: texture, view: view})
		}
	}
	if err != nil {
		if device.checkLost(err) {
			return fmt.Errorf("%w: %w", errDeviceLost, err)
		}
		return fmt.Errorf("UI layer of %d by %d pixels: %w", device.size.X, device.size.Y, err)
	}
	device.deferred = append(device.deferred, device.dropLayer()...)
	device.layer = layer{state: layerBlank, size: device.size, gone: release{texture: texture, view: view, bind: bind}}
	return nil
}

// Resize sets the size of the views Begin is given; see wgpurender.Device.Resize.
func (device *Device) Resize(width, height int) error {
	device.use()
	if width < 1 || height < 1 || width > maxTextureSide || height > maxTextureSide {
		return fmt.Errorf("wgpurender: resize to %d by %d pixels: a side is 1 to %d", width, height, maxTextureSide)
	}
	device.size = image.Pt(width, height)
	return nil
}

// Begin starts a frame onto onto, which the facade has checked: refused is why it
// has not, and is reported in the order of the other reasons Begin refuses for.
// See wgpurender.Device.Begin.
func (device *Device) Begin(encoder webgpu.CommandEncoder, onto HostTarget, refused error) (render.Canvas, error) {
	device.use()
	var host hostFrame
	switch {
	case device.frame.phase == phaseOpen:
		refused = errors.New("a frame is open")
	case device.lost:
		refused = errDeviceLost
	case encoder == 0:
		refused = errors.New("no encoder")
	case device.size == image.Point{}:
		refused = errors.New("no size: call Resize first")
	case refused != nil:
	default:
		host, refused = device.hostFrameOf(encoder, onto)
	}
	if refused == nil && device.frame.phase == phaseEncoded {
		refused = device.settle()
	}
	if refused == nil {
		refused = device.makeLayer()
	}
	if refused != nil {
		return nil, fmt.Errorf("wgpurender: begin: %w", refused)
	}
	device.frame.host = host
	made := device.layer.gone
	return device.openFrame(&target{
		kind: targetMain, texture: made.texture, view: made.view, format: offscreenFormat, size: device.layer.size,
	}), nil
}

// hostFrameOf is the host's part of a frame onto a target, or why the target
// cannot be drawn on.
func (device *Device) hostFrameOf(encoder webgpu.CommandEncoder, onto HostTarget) (hostFrame, error) {
	if onto.Replace {
		return hostFrame{encoder: encoder, view: onto.View, format: onto.Format, load: loadClear}, nil
	}
	if err := device.checkViewport(onto.Viewport); err != nil {
		return hostFrame{}, err
	}
	return hostFrame{encoder: encoder, view: onto.View, format: device.hostFormat, viewport: onto.Viewport, load: loadKeep}, nil
}

// checkViewport is whether viewport, which is zero for the whole view, is a
// rectangle of the size of the last Resize inside the largest texture.
func (device *Device) checkViewport(viewport image.Rectangle) error {
	switch {
	case viewport == image.Rectangle{}:
		return nil
	case viewport.Empty() || viewport.Min.X < 0 || viewport.Min.Y < 0 ||
		viewport.Max.X > maxTextureSide || viewport.Max.Y > maxTextureSide:
		return fmt.Errorf("viewport %v is empty or not inside 0 to %d on both axes", viewport, maxTextureSide)
	case viewport.Size() != device.size:
		return fmt.Errorf("viewport %v is of %v, and the last Resize was to %v: "+
			"the UI is laid out for that size, so Resize to the viewport's", viewport, viewport.Size(), device.size)
	}
	return nil
}

// End encodes the frame into the encoder Begin was given; see
// wgpurender.Device.End, which holds what a host has to know of it.
func (device *Device) End(drew bool) error {
	device.use()
	if device.frame.phase != phaseOpen || device.frame.host == (hostFrame{}) {
		return errors.New("wgpurender: end: no frame is open")
	}
	host, main := device.frame.host, device.frame.main
	passes, instances := device.frame.offscreenPasses, device.frame.offscreenInstances
	if drew {
		passes = append(passes, pass{target: main, load: loadClear, first: uint32(len(instances)), runs: device.frame.mainRuns})
		instances = append(instances, device.frame.mainInstances...)
	}
	// A texture is replaced whole, so it is composited even where no UI is: the
	// blank layer clears it to transparent. A view that has nothing to lay over
	// it is left alone.
	composited := drew || device.layer.state == layerDrawn || host.load == loadClear
	if composited {
		over, one := device.composite(host)
		over.first = uint32(len(instances))
		passes, instances = append(passes, over), append(instances, one)
	}
	// touched is whether anything may be in the host's encoder.
	touched := false
	err := device.encode(passes, instances, nil, func(work encodeWork) error {
		if composited {
			// wgpu-native keeps what is wrong with a view in the encoder until it
			// is finished, which only the host does to its own.
			composite := work.passes[len(work.passes)-1]
			commands, err := device.port.tryOut(composite.view, composite.runs[0].pipeline)
			if err != nil {
				return fmt.Errorf("the UI cannot be laid over the view: %w", err)
			}
			// Submitted though it does nothing: the pinned wgpu-native takes a
			// finished command buffer back only then. The epoch and what is
			// deferred stay as they were, for the frame is still to be
			// submitted.
			if err := device.port.submitTrial(commands); err != nil {
				return fmt.Errorf("submit the trial of the view: %w", err)
			}
		}
		touched = true
		return device.port.encodeInto(host.encoder, work)
	})
	device.dropRecorded()
	device.closeFrame()
	device.frame.phase = phaseEncoded
	switch {
	case err != nil && !touched:
		return fmt.Errorf("wgpurender: end: the encoder was not touched: %w", err)
	case err != nil:
		return fmt.Errorf("wgpurender: end: release the encoder unsubmitted: %w", err)
	}
	if drew {
		device.layer.state = layerDrawn
	}
	return nil
}

// composite is the pass that lays the layer on the host's target: one instance
// that draws it as a picture, texel for texel, source-over what the target holds,
// which for a texture that is cleared to transparent is the layer itself. The quad
// is that of the whole layer; the viewport of the pass puts it in the rectangle.
func (device *Device) composite(host hostFrame) (pass, instance) {
	size := device.layer.size
	one, _ := planImage(size, 0, 0, 1, render.FilterNearest)
	one.quad, _ = quadOf(boundsOf(one), image.Rectangle{Max: size}, size)
	// The quad covers the whole view, and the shader draws the pixels of the box,
	// in pixels of the view: so the box, and no viewport of the pass, puts the UI
	// in its rectangle, and one that reaches past the view is cut at its edge.
	one.box[0], one.box[2] = one.box[0]+float32(host.viewport.Min.X), one.box[2]+float32(host.viewport.Min.X)
	one.box[1], one.box[3] = one.box[1]+float32(host.viewport.Min.Y), one.box[3]+float32(host.viewport.Min.Y)
	onto := &target{kind: targetMain, view: host.view, format: host.format, size: size}
	return pass{target: onto, load: host.load, runs: appendRun(nil, &source{bind: device.layer.gone.bind})}, one
}

// Release frees what the Device made and gives back its references on the host's
// device and queue; see wgpurender.Device.Release.
func (device *Device) Release() {
	device.use()
	if device.frame.phase == phaseOpen {
		device.closeFrame()
	}
	device.dropRecorded()
	device.release()
	device.frame.phase = phaseReleased
}
