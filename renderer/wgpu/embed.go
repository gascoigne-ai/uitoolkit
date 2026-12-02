// The API for a program that draws with wgpu-native itself and has the toolkit
// draw its UI over what it drew.

package wgpurender

import (
	"errors"
	"fmt"
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// Format is a format of the views the renderer can draw on, the toolkit's own
// enum: it reaches wgpu-native only through wgpuFormats. The zero value is none
// and is refused.
//
// A host whose texture is sRGB makes a view of it that is not, by listing the
// unorm format in the viewFormats of the texture, and gives that format: the
// colors are blended as they are, so a view that converts would show them
// wrong.
type Format uint8

const (
	// FormatRGBA8Unorm is WGPUTextureFormat_RGBA8Unorm.
	FormatRGBA8Unorm Format = iota + 1
	// FormatBGRA8Unorm is WGPUTextureFormat_BGRA8Unorm.
	FormatBGRA8Unorm
)

// wgpuFormats is the value of wgpu-native for each Format, by its number. It is
// the only conversion from a Format: a cast of one to a webgpu.TextureFormat
// would take the order of the constants for the headers' numbers. Revisit at a
// third format.
var wgpuFormats = [...]webgpu.TextureFormat{
	FormatRGBA8Unorm: webgpu.TextureFormatRGBA8Unorm,
	FormatBGRA8Unorm: webgpu.TextureFormatBGRA8Unorm,
}

// textureFormat is the value of wgpu-native for the format, or why there is
// none: the format is none, or no constant of Format.
func (format Format) textureFormat() (webgpu.TextureFormat, error) {
	if format == 0 || int(format) >= len(wgpuFormats) {
		return 0, fmt.Errorf("format %d is neither FormatRGBA8Unorm nor FormatBGRA8Unorm", format)
	}
	return wgpuFormats[format], nil
}

// Target is what a frame is laid on: a ViewTarget, or a TextureTarget. The
// interface is sealed, for the two differ in what End does to what is under the
// UI, and a third would need a say in that.
type Target interface{ isTarget() }

// ViewTarget is a view of the host's that End lays the UI over, keeping what the
// view holds. A view of another size than the last Resize shows the UI stretched
// over it; the renderer cannot ask a view its size.
//
// Viewport is the rectangle of the view the UI lies in, in pixels of the view; the
// zero rectangle is the whole view. The canvas has the origin at Viewport.Min, so
// a point of the host's, a pixel of the view, is the canvas' when Viewport.Min is
// taken from it: that is the whole of the input a host with a viewport has to
// translate. Begin refuses a non-zero Viewport whose size is not that of the last
// Resize: a UI laid out for one size and shown at another would be scaled, and a
// host that wants that resizes the Device instead. A Viewport that reaches past
// the view is no error, for the renderer cannot ask the view its size and the
// pinned wgpu-native does not check it: the part past the edge is cut, as when a
// UI is dragged over the edge of the host's window.
type ViewTarget struct {
	View     NativeView
	Viewport image.Rectangle
}

// TextureTarget is a texture of the host's, seen through View, that End replaces
// whole: it clears it to transparent and lays the UI over that, so a pixel
// where no UI is, is transparent, and that holds for a frame that does not draw
// too (End(false)), which lays the kept UI, or nothing before the first frame that
// drew. The host samples the texture later as it likes. A host that wants what the
// texture held kept, or a part of it, uses a ViewTarget.
//
// The texture is of Format, FormatRGBA8Unorm or FormatBGRA8Unorm (a view of an
// sRGB one that is not, as for NewDevice), has the usage RenderAttachment, one
// mip level and one sample, and the size of the last Resize: another size shows
// the UI stretched, as for a view. The host owns the texture and the view; the
// renderer draws into it from Begin to End, after which the host submits.
type TextureTarget struct {
	View   NativeView
	Format Format
}

func (ViewTarget) isTarget()    {}
func (TextureTarget) isTarget() {}

// Option is a setting of NewDevice.
type Option func(*deviceOptions)

// LibraryPath is the file the host loaded wgpu-native from. Without it the
// library is looked for by the platform's name of it (libwgpu_native.so or
// libwgpu_native.dylib), which need not find one the host loaded by a path: a
// host that did gives the path.
func LibraryPath(path string) Option {
	return func(options *deviceOptions) { options.libraryPath = path }
}

// NewDevice is a Device that draws on a WebGPU device and queue of the host's,
// into the host's encoders and views of format (Begin and End). It makes no
// window and presents nothing, and a frame goes into the host's encoder, which
// the host submits. The submits it makes of its own are of what offscreens need
// (ReadPixels, and Begin) and of one empty pass on the view for each frame that
// lays the UI over it (End).
//
// The handles are made with NewNative. They mean something only to the copy of
// wgpu-native that made them, so the host has loaded the library already and the
// renderer loads none. It is the release the renderer was written against
// (v29.0.1.1); Dawn and a wgpu-native linked into the program are not supported. The handles cannot be checked past
// being non-zero, which is none: one that is not what its type says crashes in C.
//
// The device and queue are referenced until Release, so the host may release its
// own references before that. One goroutine at a time uses the Device, and the
// host does not use the WebGPU device while a call into the Device runs. Such a
// call may poll the WebGPU device, which runs callbacks the host has pending on
// it.
//
// The loss of the device is reported to the host, which asked for it: after
// one, Release the Device and make another.
func NewDevice(device NativeDevice, queue NativeQueue, format Format, opts ...Option) (*Device, error) {
	var options deviceOptions
	for _, option := range opts {
		option(&options)
	}
	hostFormat, err := checkHost(device, queue, format)
	if err != nil {
		return nil, fmt.Errorf("wgpurender: new device: %w", err)
	}
	port, err := openHost(device, queue, options.libraryPath)
	if err != nil {
		return nil, fmt.Errorf("wgpurender: new device: %w", err)
	}
	return newEmbeddedDevice(port, hostFormat), nil
}

// checkHost is the format of wgpu-native for format, or why the device, the
// queue or the format cannot be used.
func checkHost(device NativeDevice, queue NativeQueue, format Format) (webgpu.TextureFormat, error) {
	if device == (NativeDevice{}) {
		return 0, errors.New("no device")
	}
	if queue == (NativeQueue{}) {
		return 0, errors.New("no queue")
	}
	return format.textureFormat()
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

// Resize sets the size in pixels of the views Begin will be given, 1 to 8192 a
// side, as render.Host's Layout returns it. It takes effect at the next Begin,
// which makes a new, blank UI layer when the size has changed: until a frame
// draws, End shows no UI. A view cannot be asked its size, so one of another
// size than this shows the UI stretched over it.
//
// It panics after Release.
func (device *Device) Resize(width, height int) error {
	device.use()
	if width < 1 || height < 1 || width > maxTextureSide || height > maxTextureSide {
		return fmt.Errorf("wgpurender: resize to %d by %d pixels: a side is 1 to %d", width, height, maxTextureSide)
	}
	device.size = image.Pt(width, height)
	return nil
}

// Begin starts a frame that End will encode into encoder, onto the target, a
// ViewTarget or a TextureTarget, and returns the canvas of the UI, of the size of
// the last Resize. The canvas draws on a layer of the renderer's own, which keeps
// the UI from frame to frame, and not on the target. Encoder and the target's view
// are borrowed until End and are not touched before it. The canvas may be used
// until End.
//
// The encoder of the frame before has been submitted or released by now: there
// is one frame in flight. What was drawn on offscreens since then and not yet
// read is submitted by Begin, by the renderer itself.
//
// It fails while a frame is open, before the first Resize, once the device is
// lost and for a target it cannot draw on (no target, no view, a Viewport that is
// empty, negative or not of the size of the last Resize, a texture of a format
// that is not FormatRGBA8Unorm or FormatBGRA8Unorm), and panics after Release.
// A refused Begin changes nothing.
func (device *Device) Begin(encoder NativeEncoder, onto Target) (render.Canvas, error) {
	device.use()
	var refused error
	var host hostFrame
	switch {
	case device.frame.phase == phaseOpen:
		refused = errors.New("a frame is open")
	case device.lost:
		refused = errDeviceLost
	case encoder == (NativeEncoder{}):
		refused = errors.New("no encoder")
	case device.size == image.Point{}:
		refused = errors.New("no size: call Resize first")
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
func (device *Device) hostFrameOf(encoder NativeEncoder, onto Target) (hostFrame, error) {
	host := hostFrame{encoder: webgpu.CommandEncoder(encoder.raw)}
	switch kind := onto.(type) {
	case ViewTarget:
		if kind.View == (NativeView{}) {
			return hostFrame{}, errors.New("no view")
		}
		if err := device.checkViewport(kind.Viewport); err != nil {
			return hostFrame{}, err
		}
		host.view, host.format, host.viewport, host.load = webgpu.TextureView(kind.View.raw), device.hostFormat, kind.Viewport, loadKeep
	case TextureTarget:
		if kind.View == (NativeView{}) {
			return hostFrame{}, errors.New("no view")
		}
		format, err := kind.Format.textureFormat()
		if err != nil {
			return hostFrame{}, err
		}
		host.view, host.format, host.load = webgpu.TextureView(kind.View.raw), format, loadClear
	default:
		return hostFrame{}, errors.New("no target")
	}
	return host, nil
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

// End encodes the frame into the encoder Begin was given: what was drawn on
// offscreens, then the UI, then a pass that lays the UI over the view, keeping
// what the view holds. The host then finishes and submits the encoder, and
// releases it. The renderer submits none of the frame's work.
//
// Drew is what render.Host's Draw returned. True replaces the UI with what was
// drawn on the canvas, which clears the layer first, so a frame that draws
// repaints all of the UI; painting a part of it over the last one is not
// supported. False drops what was drawn on the canvas and lays the last UI over
// the view again, so a UI stays over content of the host's that changes; before
// the first frame that drew, the view is not touched. A host with nothing new of
// its own may leave a whole frame out: call neither Begin nor End and present
// nothing.
//
// A frame that lays the UI over the view is first tried out: a pass on that view
// which loads and stores it, sets the pipeline of the composite and draws
// nothing, in an encoder of the renderer's own. That is how a view of another
// format than NewDevice was told, one of more than one sample or of a texture
// that is no render attachment is reported by End; wgpu-native would else keep
// such an error in the host's encoder until the host finishes it. A frame with
// no composite, before the first frame that drew, is not tried out and does not
// look at the view. Neither shows a view of another size than Resize was given.
//
// So each composited frame makes one submit of the renderer's own, ahead of the
// host's: the trial that passed, which changes no pixel. It is submitted, and
// not dropped, because the pinned wgpu-native does not take back a command
// buffer that is finished and not submitted (a Metal device is lost after about
// 2000). Like every submit it carries out the writes then waiting on the queue,
// the host's own too, which would else have gone with the host's next submit;
// they still come before every command the host submits afterwards. A trial that
// is refused is not submitted, and the pinned release keeps about 1 KiB for each:
// after End has refused a view, do not try that view again every frame.
//
// The host submits the encoder, or releases it, before the next Begin; one it
// will not submit it releases unfinished, for the reason above. After any error
// of End the frame is over, none of its work is encoded or submitted for the GPU
// to run, the UI layer holds what it did before, and what was drawn on
// offscreens and not yet submitted is lost. So after a failed End(true) the
// program draws again, and redraws those offscreens. What ReadPixels submitted
// during the frame has run, and a trial that passed before the encoding failed
// has too. Releasing the encoder, unfinished, is always right. What more the
// host may do the error says:
//
//   - "the encoder was not touched": End put nothing in it, as when the view is
//     refused. It holds what the host recorded, and the host may go on with it,
//     finishing and submitting it if its own commands are good.
//   - "release the encoder unsubmitted": wgpu-native refused the encoding, as
//     it does into an encoder with a pass still open. The host releases it
//     without finishing or submitting it: wgpu-native ends the process on a
//     submit of commands that failed to encode.
//
// Until the host has submitted, ReadPixels of an offscreen the frame drew does
// not see what the frame drew on it, for it is submitted first.
//
// It fails when no frame is open, and panics after Release.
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

// Release frees what the Device made, the UI layer among it, and gives back its
// references on the host's device and queue. A frame that is open is dropped.
// Release the offscreens first: after this, every call on the Device but
// NewFontSource, and every call on a canvas or offscreen of it, panics.
//
// The host may still hold an unsubmitted encoder of the last frame: it keeps
// what it reads.
func (device *Device) Release() {
	device.use()
	if device.frame.phase == phaseOpen {
		device.closeFrame()
	}
	device.dropRecorded()
	device.release()
	device.frame.phase = phaseReleased
}
