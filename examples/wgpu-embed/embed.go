//go:build (darwin || linux) && (amd64 || arm64)

// The program's frames: its own pass and the toolkit's UI in one encoder.

package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/core"
	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/theming"
)

// The colors of the program's own drawing.
var (
	backgroundColor = color.RGBA{16, 16, 24, 255}
	triangleColor   = color.RGBA{30, 200, 90, 255}
)

// triangleShader turns the triangle by 6 degrees a frame: the frame's number
// comes as the first instance, so it needs no buffer. Its corners lie 0.8 of
// half the height from the centre.
const triangleShader = `
@vertex fn vertex_main(@builtin(vertex_index) corner: u32, @builtin(instance_index) frame: u32) -> @builtin(position) vec4f {
	let angle = radians(90.0 + 120.0 * f32(corner) + 6.0 * f32(frame % 60u));
	return vec4f(0.8 * cos(angle) * 240.0 / 320.0, 0.8 * sin(angle), 0.0, 1.0);
}

@fragment fn fragment_main() -> @location(0) vec4f {
	return vec4f(30.0 / 255.0, 200.0 / 255.0, 90.0 / 255.0, 1.0);
}
`

// rowBytes is the bytes of a row of the view; 320 pixels make a multiple of the
// 256 a copy into a buffer asks for.
const rowBytes = viewWidth * 4

// app is the program on its own device: what it draws itself, and the
// toolkit's renderer on the same device and library.
type app struct {
	library                          *wgpu
	instance, adapter, device, queue uintptr
	texture, view, pipeline, module  uintptr
	renderer                         *wgpurender.Device
	shown                            *program
}

// newApp makes the program's device, its target and the renderer on them, from
// the wgpu-native at path.
func newApp(path string) (*app, error) {
	library, err := loadWGPU(path)
	if err != nil {
		return nil, err
	}
	made := &app{library: library}
	if err := made.open(path); err != nil {
		made.close()
		return nil, err
	}
	return made, nil
}

func (app *app) open(path string) error {
	if err := app.openDevice(); err != nil {
		return err
	}
	if err := app.makeTarget(); err != nil {
		return err
	}
	if err := app.makePipeline(); err != nil {
		return err
	}

	// The renderer joins the library the program has loaded.
	renderer, err := wgpurender.NewDevice(wgpurender.NativeDevice(app.device), wgpurender.NativeQueue(app.queue),
		wgpurender.FormatRGBA8Unorm, wgpurender.LibraryPath(libraryName(path)))
	if err != nil {
		return err
	}
	app.renderer = renderer
	theme := theming.Dark().With(map[core.Token]color.RGBA{core.Panel: panelColor})
	ctx, err := core.NewCtx(theme, renderer)
	if err != nil {
		return fmt.Errorf("start the toolkit: %w", err)
	}
	app.shown = &program{ctx: ctx}
	width, height := app.shown.Layout(viewWidth, viewHeight, 1)
	return renderer.Resize(width, height)
}

// openDevice asks for the software adapter, which draws the same everywhere; a
// Mac may have none, and its default adapter then does.
func (app *app) openDevice() error {
	library := app.library
	makeCallbacks()
	if app.instance = library.createInstance(nil); app.instance == 0 {
		return errors.New("no wgpu instance")
	}
	events := func() { library.instanceProcessEvents(app.instance) }
	request := func(fallback uint32) (uintptr, error) {
		options := &requestAdapterOptions{FeatureLevel: featureLevelCore, ForceFallbackAdapter: fallback}
		var pinner runtime.Pinner
		pinner.Pin(options)
		defer pinner.Unpin()
		return await(callbacks.request, func(callback callbackInfo) {
			library.instanceRequestAdapter(app.instance, options, callback)
		}, events)
	}
	adapter, err := request(1)
	if err != nil {
		adapter, err = request(0)
	}
	if err != nil {
		return fmt.Errorf("request an adapter: %w", err)
	}
	app.adapter = adapter
	// No descriptor: the default limits, and wgpu-native's own handlers, which
	// end the program on an error.
	device, err := await(callbacks.request, func(callback callbackInfo) {
		library.adapterRequestDevice(app.adapter, nil, callback)
	}, events)
	if err != nil {
		return fmt.Errorf("request a device: %w", err)
	}
	app.device, app.queue = device, library.deviceGetQueue(device)
	return nil
}

// makeTarget makes the texture the frames are drawn into, where a window's
// surface would give one.
func (app *app) makeTarget() error {
	descriptor := &textureDescriptor{
		Usage: usageRenderAttachment | usageCopySrc, Dimension: dimension2D,
		Size:   extent3D{Width: viewWidth, Height: viewHeight, DepthOrArrayLayers: 1},
		Format: formatRGBA8Unorm, MipLevelCount: 1, SampleCount: 1,
	}
	var pinner runtime.Pinner
	pinner.Pin(descriptor)
	defer pinner.Unpin()
	if app.texture = app.library.deviceCreateTexture(app.device, descriptor); app.texture == 0 {
		return errors.New("no texture")
	}
	if app.view = app.library.textureCreateView(app.texture, nil); app.view == 0 {
		return errors.New("no texture view")
	}
	return nil
}

func (app *app) makePipeline() error {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	text := func(value string) stringView {
		data := []byte(value)
		pinner.Pin(&data[0])
		return stringView{Data: unsafe.Pointer(&data[0]), Length: uintptr(len(data))}
	}
	source := &shaderSourceWGSL{Chain: chainedStruct{SType: sTypeShaderSourceWGSL}, Code: text(triangleShader)}
	pinner.Pin(source)
	shader := &shaderModuleDescriptor{NextInChain: &source.Chain}
	pinner.Pin(shader)
	if app.module = app.library.deviceCreateShaderModule(app.device, shader); app.module == 0 {
		return errors.New("no shader module")
	}
	target := &colorTargetState{Format: formatRGBA8Unorm, WriteMask: writeMaskAll}
	pinner.Pin(target)
	fragment := &fragmentState{Module: app.module, EntryPoint: text("fragment_main"), TargetCount: 1, Targets: target}
	pinner.Pin(fragment)
	descriptor := &renderPipelineDescriptor{
		Vertex:      vertexState{Module: app.module, EntryPoint: text("vertex_main")},
		Primitive:   primitiveState{Topology: triangleList, FrontFace: frontFaceCCW, CullMode: cullModeNone},
		Multisample: multisampleState{Count: 1, Mask: ^uint32(0)},
		Fragment:    fragment,
	}
	pinner.Pin(descriptor)
	if app.pipeline = app.library.deviceCreateRenderPipeline(app.device, descriptor); app.pipeline == 0 {
		return errors.New("no render pipeline")
	}
	return nil
}

// frame draws frame number, as an embedder of the toolkit does: its own pass,
// then the UI into the same encoder, which it finishes and submits.
func (app *app) frame(number int) error {
	library := app.library
	encoder := library.deviceCreateCommandEncoder(app.device, nil)
	if encoder == 0 {
		return errors.New("no command encoder")
	}
	defer library.commandEncoderRelease(encoder)

	// 1. The program draws what is its own, clearing the view.
	app.drawTriangle(encoder, number)
	// 2. The toolkit's program draws the UI, if it has something new.
	canvas, err := app.renderer.Begin(wgpurender.NativeEncoder(encoder), wgpurender.NativeView(app.view))
	if err != nil {
		return err
	}
	app.shown.frame = number
	drew := app.shown.Draw(canvas)
	// 3. The renderer lays the UI, new or kept, over the view. On an error the
	// encoder is released as it is, unsubmitted.
	if err := app.renderer.End(drew); err != nil {
		return err
	}
	// 4. The program submits, and here would present.
	return app.submit(encoder)
}

func (app *app) drawTriangle(encoder uintptr, number int) {
	channel := func(value uint8) float64 { return float64(value) / 255 }
	attachment := &renderPassColorAttachment{
		View: app.view, DepthSlice: depthSliceUndefined, LoadOp: loadOpClear, StoreOp: storeOpStore,
		ClearValue: color64{channel(backgroundColor.R), channel(backgroundColor.G), channel(backgroundColor.B), 1},
	}
	descriptor := &renderPassDescriptor{ColorAttachmentCount: 1, ColorAttachments: attachment}
	var pinner runtime.Pinner
	pinner.Pin(attachment)
	pinner.Pin(descriptor)
	defer pinner.Unpin()
	pass := app.library.commandEncoderBeginRenderPass(encoder, descriptor)
	app.library.renderPassEncoderSetPipeline(pass, app.pipeline)
	app.library.renderPassEncoderDraw(pass, 3, 1, 0, uint32(number))
	app.library.renderPassEncoderEnd(pass)
	app.library.renderPassEncoderRelease(pass)
}

func (app *app) submit(encoder uintptr) error {
	commands := app.library.commandEncoderFinish(encoder, nil)
	if commands == 0 {
		return errors.New("no command buffer")
	}
	defer app.library.commandBufferRelease(commands)
	var pinner runtime.Pinner
	pinner.Pin(&commands)
	defer pinner.Unpin()
	app.library.queueSubmit(app.queue, 1, &commands)
	return nil
}

// picture reads back what the target holds.
func (app *app) picture() (*image.RGBA, error) {
	library := app.library
	const size = rowBytes * viewHeight
	description := &bufferDescriptor{Usage: usageMapRead | usageBufferCopyDst, Size: size}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(description)
	buffer := library.deviceCreateBuffer(app.device, description)
	if buffer == 0 {
		return nil, errors.New("no buffer to read into")
	}
	defer library.bufferRelease(buffer)
	encoder := library.deviceCreateCommandEncoder(app.device, nil)
	if encoder == 0 {
		return nil, errors.New("no command encoder")
	}
	defer library.commandEncoderRelease(encoder)
	from := &texelCopyTextureInfo{Texture: app.texture, Aspect: aspectAll}
	into := &texelCopyBufferInfo{Layout: texelCopyBufferLayout{BytesPerRow: rowBytes, RowsPerImage: viewHeight}, Buffer: buffer}
	extent := &extent3D{Width: viewWidth, Height: viewHeight, DepthOrArrayLayers: 1}
	pinner.Pin(from)
	pinner.Pin(into)
	pinner.Pin(extent)
	library.commandEncoderCopyTextureToBuffer(encoder, from, into, extent)
	if err := app.submit(encoder); err != nil {
		return nil, err
	}
	if _, err := await(callbacks.finished, func(callback callbackInfo) {
		library.bufferMapAsync(buffer, mapModeRead, 0, size, callback)
	}, func() { library.devicePoll(app.device, 0, nil) }); err != nil {
		return nil, fmt.Errorf("map the buffer: %w", err)
	}
	defer library.bufferUnmap(buffer)
	mapped := library.bufferGetConstMappedRange(buffer, 0, size)
	if mapped == nil {
		return nil, errors.New("no mapped range")
	}
	picture := image.NewRGBA(image.Rect(0, 0, viewWidth, viewHeight))
	copy(picture.Pix, unsafe.Slice((*byte)(mapped), size))
	return picture, nil
}

// close releases the renderer first, then what the program made.
func (app *app) close() {
	if app.renderer != nil {
		app.renderer.Release()
	}
	release := func(handle uintptr, of func(uintptr)) {
		if handle != 0 {
			of(handle)
		}
	}
	release(app.pipeline, app.library.renderPipelineRelease)
	release(app.module, app.library.shaderModuleRelease)
	release(app.view, app.library.textureViewRelease)
	release(app.texture, app.library.textureRelease)
	release(app.queue, app.library.queueRelease)
	release(app.device, app.library.deviceRelease)
	release(app.adapter, app.library.adapterRelease)
	release(app.instance, app.library.instanceRelease)
}

// draw runs the program for frames frames and returns the last one.
func draw(path string, frames int) (*image.RGBA, error) {
	made, err := newApp(path)
	if err != nil {
		return nil, err
	}
	defer made.close()
	for number := range frames {
		if err := made.frame(number); err != nil {
			return nil, fmt.Errorf("frame %d: %w", number, err)
		}
	}
	return made.picture()
}
