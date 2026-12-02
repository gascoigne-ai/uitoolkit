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
	"github.com/gascoigne-ai/uitoolkit/render"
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

// sampleShader lays the UI texture over the left half of the view: texel for
// texel, where a fragment at x,y of the view reads the texel x,y of the texture.
// The pass blends it as premultiplied source-over, as the renderer does for the
// right half.
const sampleShader = `
@group(0) @binding(0) var ui: texture_2d<f32>;

@vertex fn vertex_main(@builtin(vertex_index) corner: u32) -> @builtin(position) vec4f {
	let right = ((0x32u >> corner) & 1u) == 1u;
	let low = ((0x2cu >> corner) & 1u) == 1u;
	return vec4f(select(-1.0, 0.0, right), select(1.0, -1.0, low), 0.0, 1.0);
}

@fragment fn fragment_main(@builtin(position) at: vec4f) -> @location(0) vec4f {
	return textureLoad(ui, vec2i(at.xy), 0);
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
	// texture and view are the picture of the frames. The renderer draws the UI
	// into uiTexture, which the program samples; and into the right half of view,
	// in a viewport.
	texture, view, uiTexture, uiView uintptr
	triangle, sampling               shaded
	bindLayout, pipelineLayout       uintptr
	bindGroup                        uintptr
	renderer                         *wgpurender.Device
	shown                            *program
}

// shaded is a render pipeline and the module of its shaders.
type shaded struct{ module, pipeline uintptr }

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
	if err := app.makeTargets(); err != nil {
		return err
	}
	if err := app.makePipelines(); err != nil {
		return err
	}

	// The renderer joins the library the program has loaded.
	renderer, err := wgpurender.NewDevice(wgpurender.NewNative[wgpurender.NativeDevice](uintptr(app.device)), wgpurender.NewNative[wgpurender.NativeQueue](uintptr(app.queue)),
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
	// The UI is laid out for its own half of the view, whichever target it is
	// drawn on.
	width, height := app.shown.Layout(uiWidth, viewHeight, 1)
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

// makeTargets makes the texture the frames are drawn into, where a window's
// surface would give one, and the texture the UI is drawn into for the program to
// sample.
func (app *app) makeTargets() error {
	var err error
	if app.texture, app.view, err = app.makeTexture(viewWidth, viewHeight, usageRenderAttachment|usageCopySrc); err != nil {
		return err
	}
	// The renderer draws on it, so it is a render attachment; the program reads it,
	// so it is bound.
	app.uiTexture, app.uiView, err = app.makeTexture(uiWidth, viewHeight, usageRenderAttachment|usageTextureBinding)
	return err
}

func (app *app) makeTexture(width, height uint32, usage uint64) (texture, view uintptr, err error) {
	descriptor := &textureDescriptor{
		Usage: usage, Dimension: dimension2D,
		Size:   extent3D{Width: width, Height: height, DepthOrArrayLayers: 1},
		Format: formatRGBA8Unorm, MipLevelCount: 1, SampleCount: 1,
	}
	var pinner runtime.Pinner
	pinner.Pin(descriptor)
	defer pinner.Unpin()
	if texture = app.library.deviceCreateTexture(app.device, descriptor); texture == 0 {
		return 0, 0, errors.New("no texture")
	}
	if view = app.library.textureCreateView(texture, nil); view == 0 {
		return texture, 0, errors.New("no texture view")
	}
	return texture, view, nil
}

func (app *app) makePipelines() error {
	var err error
	if app.triangle, err = app.makePipeline(triangleShader, 0, nil); err != nil {
		return err
	}
	if err := app.makeSamplingLayouts(); err != nil {
		return err
	}
	// Premultiplied source-over, so that the UI shows what lies under its
	// translucent pixels.
	over := blendComponent{Operation: blendOperationAdd, SrcFactor: blendFactorOne, DstFactor: blendFactorOneMinusSrcAlpha}
	app.sampling, err = app.makePipeline(sampleShader, app.pipelineLayout, &blendState{Color: over, Alpha: over})
	return err
}

// makePipeline makes a pipeline of a shader with vertex_main and fragment_main
// that draws triangles into the target; layout is zero for one of no bindings.
func (app *app) makePipeline(shader string, layout uintptr, blend *blendState) (shaded, error) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	text := func(value string) stringView {
		data := []byte(value)
		pinner.Pin(&data[0])
		return stringView{Data: unsafe.Pointer(&data[0]), Length: uintptr(len(data))}
	}
	source := &shaderSourceWGSL{Chain: chainedStruct{SType: sTypeShaderSourceWGSL}, Code: text(shader)}
	pinner.Pin(source)
	module := &shaderModuleDescriptor{NextInChain: &source.Chain}
	pinner.Pin(module)
	made := shaded{module: app.library.deviceCreateShaderModule(app.device, module)}
	if made.module == 0 {
		return shaded{}, errors.New("no shader module")
	}
	target := &colorTargetState{Format: formatRGBA8Unorm, WriteMask: writeMaskAll}
	if blend != nil {
		pinner.Pin(blend)
		target.Blend = unsafe.Pointer(blend)
	}
	pinner.Pin(target)
	fragment := &fragmentState{Module: made.module, EntryPoint: text("fragment_main"), TargetCount: 1, Targets: target}
	pinner.Pin(fragment)
	descriptor := &renderPipelineDescriptor{
		Layout:      layout,
		Vertex:      vertexState{Module: made.module, EntryPoint: text("vertex_main")},
		Primitive:   primitiveState{Topology: triangleList, FrontFace: frontFaceCCW, CullMode: cullModeNone},
		Multisample: multisampleState{Count: 1, Mask: ^uint32(0)},
		Fragment:    fragment,
	}
	pinner.Pin(descriptor)
	if made.pipeline = app.library.deviceCreateRenderPipeline(app.device, descriptor); made.pipeline == 0 {
		return made, errors.New("no render pipeline")
	}
	return made, nil
}

// makeSamplingLayouts makes what the pass that samples the UI texture binds: one
// texture, read by the fragment shader.
func (app *app) makeSamplingLayouts() error {
	library := app.library
	var pinner runtime.Pinner
	defer pinner.Unpin()
	entry := &bindGroupLayoutEntry{
		Visibility: shaderStageFragment,
		Texture:    textureBindingLayout{SampleType: textureSampleTypeFloat, ViewDimension: textureViewDimension2D},
	}
	layout := &bindGroupLayoutDescriptor{EntryCount: 1, Entries: entry}
	pinner.Pin(entry)
	pinner.Pin(layout)
	if app.bindLayout = library.deviceCreateBindGroupLayout(app.device, layout); app.bindLayout == 0 {
		return errors.New("no bind group layout")
	}
	groups := &[1]uintptr{app.bindLayout}
	pipeline := &pipelineLayoutDescriptor{BindGroupLayoutCount: 1, BindGroupLayouts: &groups[0]}
	pinner.Pin(groups)
	pinner.Pin(pipeline)
	if app.pipelineLayout = library.deviceCreatePipelineLayout(app.device, pipeline); app.pipelineLayout == 0 {
		return errors.New("no pipeline layout")
	}
	bound := &bindGroupEntry{TextureView: app.uiView}
	group := &bindGroupDescriptor{Layout: app.bindLayout, EntryCount: 1, Entries: bound}
	pinner.Pin(bound)
	pinner.Pin(group)
	if app.bindGroup = library.deviceCreateBindGroup(app.device, group); app.bindGroup == 0 {
		return errors.New("no bind group")
	}
	return nil
}

// frame draws frame number, as an embedder of the toolkit does with two
// targets: the UI into a texture of its own, which it samples over the left half
// of its view, and the UI into the right half of the view itself, in a viewport.
// Each encoder is finished and submitted by the program.
func (app *app) frame(number int) error {
	// 1. The toolkit's program draws the UI, if it has something new, into the
	// texture. A texture is replaced whole each frame: the UI, new or kept, over
	// transparent.
	if err := app.drawUITexture(number); err != nil {
		return err
	}
	library := app.library
	encoder := library.deviceCreateCommandEncoder(app.device, nil)
	if encoder == 0 {
		return errors.New("no command encoder")
	}
	defer library.commandEncoderRelease(encoder)

	// 2. The program draws what is its own, clearing the view, and samples the UI
	// texture over the left half.
	app.drawTriangle(encoder, number)
	app.sampleUI(encoder)
	// 3. The renderer lays the kept UI over the right half of the view: a frame
	// that draws nothing new. The UI is that of step 1, for the renderer keeps it.
	// On an error the encoder is released as it is, unsubmitted.
	viewport := wgpurender.ViewTarget{View: wgpurender.NewNative[wgpurender.NativeView](uintptr(app.view)), Viewport: rightHalf}
	if _, err := app.renderer.Begin(wgpurender.NewNative[wgpurender.NativeEncoder](uintptr(encoder)), viewport); err != nil {
		return err
	}
	if err := app.renderer.End(false); err != nil {
		return err
	}
	// 4. The program submits, and here would present.
	return app.submit(encoder)
}

// drawUITexture is the frame that makes the UI: Begin onto the texture, Draw,
// End, and the encoder submitted, so that what the program samples is done.
func (app *app) drawUITexture(number int) error {
	library := app.library
	encoder := library.deviceCreateCommandEncoder(app.device, nil)
	if encoder == 0 {
		return errors.New("no command encoder")
	}
	defer library.commandEncoderRelease(encoder)
	onto := wgpurender.TextureTarget{View: wgpurender.NewNative[wgpurender.NativeView](uintptr(app.uiView)), Format: wgpurender.FormatRGBA8Unorm}
	canvas, err := app.renderer.Begin(wgpurender.NewNative[wgpurender.NativeEncoder](uintptr(encoder)), onto)
	if err != nil {
		return err
	}
	app.shown.frame = number
	if err := app.renderer.End(app.shown.Draw(canvas)); err != nil {
		return err
	}
	return app.submit(encoder)
}

// beginPass begins a pass on the view that clears it or keeps what it holds.
func (app *app) beginPass(encoder uintptr, load uint32) uintptr {
	channel := func(value uint8) float64 { return float64(value) / 255 }
	attachment := &renderPassColorAttachment{
		View: app.view, DepthSlice: depthSliceUndefined, LoadOp: load, StoreOp: storeOpStore,
		ClearValue: color64{channel(backgroundColor.R), channel(backgroundColor.G), channel(backgroundColor.B), 1},
	}
	descriptor := &renderPassDescriptor{ColorAttachmentCount: 1, ColorAttachments: attachment}
	var pinner runtime.Pinner
	pinner.Pin(attachment)
	pinner.Pin(descriptor)
	defer pinner.Unpin()
	return app.library.commandEncoderBeginRenderPass(encoder, descriptor)
}

func (app *app) drawTriangle(encoder uintptr, number int) {
	pass := app.beginPass(encoder, loadOpClear)
	app.library.renderPassEncoderSetPipeline(pass, app.triangle.pipeline)
	app.library.renderPassEncoderDraw(pass, 3, 1, 0, uint32(number))
	app.library.renderPassEncoderEnd(pass)
	app.library.renderPassEncoderRelease(pass)
}

// sampleUI lays the UI texture over the left half of the view.
func (app *app) sampleUI(encoder uintptr) {
	pass := app.beginPass(encoder, loadOpLoad)
	app.library.renderPassEncoderSetPipeline(pass, app.sampling.pipeline)
	app.library.renderPassEncoderSetBindGroup(pass, 0, app.bindGroup, 0, nil)
	app.library.renderPassEncoderDraw(pass, 6, 1, 0, 0)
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
	release(app.bindGroup, app.library.bindGroupRelease)
	release(app.pipelineLayout, app.library.pipelineLayoutRelease)
	release(app.bindLayout, app.library.bindGroupLayoutRelease)
	for _, program := range []shaded{app.sampling, app.triangle} {
		release(program.pipeline, app.library.renderPipelineRelease)
		release(program.module, app.library.shaderModuleRelease)
	}
	release(app.uiView, app.library.textureViewRelease)
	release(app.uiTexture, app.library.textureRelease)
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

// rightHalf is where the UI lies on the view.
var rightHalf = image.Rect(uiWidth, 0, viewWidth, viewHeight)

// uiInput is the pointer of the host's window as the UI wants it. The canvas has
// its origin at the corner of the viewport, and nothing else of the input is in
// pixels of the view, so that is all the host translates. The pointer of a
// window over the left half, which shows the texture, would be the host's own.
func uiInput(host render.InputState, viewport image.Rectangle) render.InputState {
	host.X -= viewport.Min.X
	host.Y -= viewport.Min.Y
	return host
}
