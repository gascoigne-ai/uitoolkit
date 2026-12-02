//go:build (darwin || linux) && (amd64 || arm64)

// The gpu port over wgpu-native.

package wgpurender

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"image"
	"slices"
	"time"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

//go:embed shaders/geometry.wgsl
var geometryShader string

//go:embed shaders/pictures.wgsl
var pictureShader string

// shaders are the sources of the programs.
var shaders = map[program]struct{ label, source string }{
	programGeometry: {"wgpurender geometry", geometryShader},
	programPicture:  {"wgpurender pictures", pictureShader},
}

// quadVertices are those of the two triangles of the quad of an instance.
const quadVertices = 6

// instanceAttributes are the fields of instance as the shader reads them, by
// their offsets.
var instanceAttributes = []webgpu.VertexAttribute{
	{Format: webgpu.VertexFormatFloat32x4, Offset: uint64(unsafe.Offsetof(instance{}.quad)), Location: 0},
	{Format: webgpu.VertexFormatFloat32x4, Offset: uint64(unsafe.Offsetof(instance{}.box)), Location: 1},
	{Format: webgpu.VertexFormatFloat32x4, Offset: uint64(unsafe.Offsetof(instance{}.params)), Location: 2},
	{Format: webgpu.VertexFormatUnorm8x4, Offset: uint64(unsafe.Offsetof(instance{}.top)), Location: 3},
	{Format: webgpu.VertexFormatUnorm8x4, Offset: uint64(unsafe.Offsetof(instance{}.bottom)), Location: 4},
	{Format: webgpu.VertexFormatUint32, Offset: uint64(unsafe.Offsetof(instance{}.kind)), Location: 5},
}

// nativeGPU is the gpu port on a device of wgpu-native. The library, the device
// and the queue are their creator's, of which it may hold references; the shader
// modules, the layouts and the pipelines are its own.
type nativeGPU struct {
	library *webgpu.Library
	device  webgpu.Device
	queue   webgpu.Queue
	// referenced is whether it holds a reference of its own on the device and
	// the queue, as on those of a host.
	referenced bool
	// unreported are the errors of calls of the port that return none, which the
	// next call that does returns.
	unreported []error
	// modules are each made with the first pipeline of their program.
	modules   map[program]webgpu.ShaderModule
	pipelines []webgpu.RenderPipeline
	// The layouts of programPicture, made with the first of its pipelines or
	// bind groups. They are given, not left to the shader, because a layout a
	// shader implies belongs to one pipeline, and a bind group has to fit the
	// pipelines of every format.
	groupLayout    webgpu.BindGroupLayout
	pipelineLayout webgpu.PipelineLayout
}

// newDevice is a Device on a device and queue of wgpu-native, which stay the
// caller's.
func newDevice(library *webgpu.Library, device webgpu.Device, queue webgpu.Queue, options deviceOptions) *Device {
	return newDeviceOn(&nativeGPU{library: library, device: device, queue: queue}, options)
}

// openHost is the port on a device and queue of a host, in the wgpu-native the
// host has loaded. It takes a reference on both until disown.
func openHost(device NativeDevice, queue NativeQueue, libraryPath string) (gpu, error) {
	library, err := webgpu.LoadLoaded(libraryPath)
	if err != nil {
		return nil, err
	}
	native := &nativeGPU{library: library, device: webgpu.Device(device.raw), queue: webgpu.Queue(queue.raw), referenced: true}
	library.AddRefDevice(native.device)
	library.AddRefQueue(native.queue)
	library.Adopt(native.device)
	return native, nil
}

func (native *nativeGPU) disown() {
	if !native.referenced {
		return
	}
	native.library.ReleaseQueue(native.queue)
	native.library.ReleaseDevice(native.device)
	native.referenced = false
}

// maxUnreported bounds the errors kept for the next call that returns one.
const maxUnreported = 16

// scoped runs work, which makes calls on the device, under error scopes and
// returns what they caught, with the errors not yet reported and what the device
// has reported on its own. A device of a host has the host's handlers, so the
// scopes are how the renderer learns of its errors; without them wgpu-native
// would give them to a handler that by default ends the process.
func (native *nativeGPU) scoped(work func()) error {
	caught := native.library.Scoped(context.Background(), native.device, work)
	all := append(native.unreported, caught)
	native.unreported = nil
	return errors.Join(append(all, native.library.DeviceErrors(native.device)...)...)
}

func (native *nativeGPU) newTarget(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	return native.createTexture("wgpurender target", width, height, format,
		webgpu.TextureUsageRenderAttachment|webgpu.TextureUsageTextureBinding|webgpu.TextureUsageCopySrc)
}

func (native *nativeGPU) newTexture(width, height int, format webgpu.TextureFormat) (webgpu.Texture, webgpu.TextureView, error) {
	return native.createTexture("wgpurender texture", width, height, format,
		webgpu.TextureUsageTextureBinding|webgpu.TextureUsageCopyDst)
}

func (native *nativeGPU) createTexture(label string, width, height int, format webgpu.TextureFormat, usage webgpu.TextureUsage) (webgpu.Texture, webgpu.TextureView, error) {
	var texture webgpu.Texture
	var view webgpu.TextureView
	var failed error
	caught := native.scoped(func() {
		texture, failed = native.library.CreateTexture(native.device, webgpu.TextureOptions{
			Label: label, Width: uint32(width), Height: uint32(height), Format: format, Usage: usage,
		})
		if failed == nil {
			view, failed = native.library.CreateView(texture)
		}
	})
	if err := errors.Join(failed, caught); err != nil {
		native.release(release{texture: texture, view: view})
		return 0, 0, err
	}
	return texture, view, nil
}

func (native *nativeGPU) writeTexture(texture webgpu.Texture, data []byte, bytesPerRow int, region image.Rectangle) {
	caught := native.library.Scoped(context.Background(), native.device, func() {
		native.library.WriteTexture(native.queue, texture, data, uint32(bytesPerRow), region)
	})
	if caught != nil && len(native.unreported) < maxUnreported {
		native.unreported = append(native.unreported, caught)
	}
}

// layouts makes the layouts of programPicture, once.
func (native *nativeGPU) layouts() error {
	if native.pipelineLayout != 0 {
		return nil
	}
	if native.groupLayout == 0 {
		made, err := native.library.CreateTextureBindGroupLayout(native.device, "wgpurender texture")
		if err != nil {
			return err
		}
		native.groupLayout = made
	}
	made, err := native.library.CreatePipelineLayout(native.device, "wgpurender pictures", native.groupLayout)
	if err != nil {
		return err
	}
	native.pipelineLayout = made
	return nil
}

func (native *nativeGPU) bindGroup(view webgpu.TextureView) (webgpu.BindGroup, error) {
	var bind webgpu.BindGroup
	var failed error
	caught := native.scoped(func() {
		if failed = native.layouts(); failed == nil {
			bind, failed = native.library.CreateTextureBindGroup(native.device, "wgpurender texture", native.groupLayout, view)
		}
	})
	if err := errors.Join(failed, caught); err != nil {
		native.release(release{bind: bind})
		return 0, err
	}
	return bind, nil
}

// module is the compiled shader of a program.
func (native *nativeGPU) module(of program) (webgpu.ShaderModule, error) {
	if made, ok := native.modules[of]; ok {
		return made, nil
	}
	var made webgpu.ShaderModule
	var failed error
	caught := native.scoped(func() {
		made, failed = native.library.CreateShaderModule(native.device, shaders[of].label, shaders[of].source)
	})
	if err := errors.Join(failed, caught); err != nil {
		if made != 0 {
			native.library.ReleaseShaderModule(made)
		}
		return 0, fmt.Errorf("shader: %w", err)
	}
	if native.modules == nil {
		native.modules = map[program]webgpu.ShaderModule{}
	}
	native.modules[of] = made
	return made, nil
}

func (native *nativeGPU) newBuffer(size uint64, kind bufferKind) (webgpu.Buffer, error) {
	options := webgpu.BufferOptions{
		Label: "wgpurender instances", Size: size, Usage: webgpu.BufferUsageVertex | webgpu.BufferUsageCopyDst,
	}
	if kind == bufferReadback {
		options.Label, options.Usage = "wgpurender readback", webgpu.BufferUsageMapRead|webgpu.BufferUsageCopyDst
	}
	var buffer webgpu.Buffer
	var failed error
	caught := native.scoped(func() { buffer, failed = native.library.CreateBuffer(native.device, options) })
	if err := errors.Join(failed, caught); err != nil {
		native.release(release{buffer: buffer})
		return 0, err
	}
	return buffer, nil
}

func (native *nativeGPU) pipeline(key pipelineKey) (webgpu.RenderPipeline, error) {
	module, err := native.module(key.program)
	if err != nil {
		return 0, err
	}
	var pipeline webgpu.RenderPipeline
	var failed error
	caught := native.scoped(func() { pipeline, failed = native.createPipeline(key, module) })
	if err := errors.Join(failed, caught); err != nil {
		if pipeline != 0 {
			native.library.ReleaseRenderPipeline(pipeline)
		}
		return 0, err
	}
	native.pipelines = append(native.pipelines, pipeline)
	return pipeline, nil
}

func (native *nativeGPU) createPipeline(key pipelineKey, module webgpu.ShaderModule) (webgpu.RenderPipeline, error) {
	var layout webgpu.PipelineLayout
	if key.program == programPicture {
		if err := native.layouts(); err != nil {
			return 0, err
		}
		layout = native.pipelineLayout
	}
	return native.library.CreateRenderPipeline(native.device, webgpu.RenderPipelineOptions{
		Label: shaders[key.program].label, Module: module, Layout: layout,
		VertexEntry: "vertex_main", FragmentEntry: "fragment_main",
		Stride: uint64(instanceSize), Attributes: instanceAttributes,
		Format: key.format, Samples: key.samples, Depth: key.depth,
	})
}

// submit encodes the work into one command buffer. The errors of the scopes are
// read before the submit: wgpu-native aborts the process on a submit of commands
// that failed to encode.
func (native *nativeGPU) submit(work encodeWork) error {
	var commands webgpu.CommandBuffer
	var failed error
	caught := native.scoped(func() {
		native.writeInstances(work)
		commands, failed = native.commandsOf(work)
	})
	if commands != 0 {
		defer native.library.ReleaseCommandBuffer(commands)
	}
	if err := errors.Join(failed, caught); err != nil {
		return err
	}
	return native.scoped(func() { native.library.Submit(native.queue, commands) })
}

func (native *nativeGPU) commandsOf(work encodeWork) (webgpu.CommandBuffer, error) {
	encoder, err := native.library.CreateCommandEncoder(native.device)
	if err != nil {
		return 0, err
	}
	defer native.library.ReleaseCommandEncoder(encoder)
	if err := native.record(encoder, work); err != nil {
		return 0, err
	}
	return native.library.Finish(encoder)
}

// writeInstances queues the write of the instances of the work, which lands
// before the commands of the next submit.
func (native *nativeGPU) writeInstances(work encodeWork) {
	native.library.WriteBuffer(native.queue, work.buffer, work.offset, work.instances)
}

// encodeInto records the work in an encoder of the host's, which the host
// finishes. What wgpu-native keeps in the encoder until then, a view that does
// not fit the pipelines among it, is not in the error (tryOut finds that).
func (native *nativeGPU) encodeInto(encoder webgpu.CommandEncoder, work encodeWork) error {
	var failed error
	caught := native.scoped(func() {
		native.writeInstances(work)
		failed = native.record(encoder, work)
	})
	return errors.Join(failed, caught)
}

// tryOut records the trial and finishes it under scopes of its own, not those of
// scoped: an error still unreported, of a texture write, is not the trial's and
// stays for the next call.
func (native *nativeGPU) tryOut(view webgpu.TextureView, pipeline webgpu.RenderPipeline) (webgpu.CommandBuffer, error) {
	var commands webgpu.CommandBuffer
	var failed error
	caught := native.library.Scoped(context.Background(), native.device, func() {
		commands, failed = native.trialCommands(view, pipeline)
	})
	if err := errors.Join(failed, caught); err != nil {
		// What Finish refused is a command buffer too. Released unsubmitted, it
		// leaves about 1 KiB behind in the pinned release.
		if commands != 0 {
			native.library.ReleaseCommandBuffer(commands)
		}
		return 0, err
	}
	return commands, nil
}

// trialCommands is a pass on view that loads and stores it, sets pipeline, so
// that the two are held against each other, and draws nothing, so that no pixel
// changes.
func (native *nativeGPU) trialCommands(view webgpu.TextureView, pipeline webgpu.RenderPipeline) (webgpu.CommandBuffer, error) {
	encoder, err := native.library.CreateCommandEncoder(native.device)
	if err != nil {
		return 0, err
	}
	defer native.library.ReleaseCommandEncoder(encoder)
	pass, err := native.library.BeginRenderPass(encoder, webgpu.RenderPassOptions{
		Label: "wgpurender trial", Target: view, Load: true,
	})
	if err != nil {
		return 0, err
	}
	native.library.SetPipeline(pass, pipeline)
	native.library.EndPass(pass)
	native.library.ReleaseRenderPassEncoder(pass)
	return native.library.Finish(encoder)
}

// submitTrial submits what tryOut returned and releases it. The pinned release
// takes a finished command buffer back only when it is submitted.
func (native *nativeGPU) submitTrial(commands webgpu.CommandBuffer) error {
	defer native.library.ReleaseCommandBuffer(commands)
	return native.library.Scoped(context.Background(), native.device, func() {
		native.library.Submit(native.queue, commands)
	})
}

// record encodes the passes and copies into encoder.
func (native *nativeGPU) record(encoder webgpu.CommandEncoder, work encodeWork) error {
	for _, encoded := range work.passes {
		if copied := encoded.copy; copied != nil {
			native.library.CopyTextureToTexture(encoder, copied.from, copied.to, uint32(copied.width), uint32(copied.height))
			continue
		}
		if err := native.encodePass(encoder, work, encoded); err != nil {
			return err
		}
	}
	if copied := work.copy; copied != nil {
		native.library.CopyTextureToBuffer(encoder, copied.texture, copied.buffer, webgpu.CopyRegion{
			Width: uint32(copied.width), Height: uint32(copied.height), BytesPerRow: uint32(copied.bytesPerRow),
		})
	}
	return nil
}

func (native *nativeGPU) encodePass(encoder webgpu.CommandEncoder, work encodeWork, encoded encodedPass) error {
	pass, err := native.library.BeginRenderPass(encoder, webgpu.RenderPassOptions{
		Label: "wgpurender", Target: encoded.view, Load: encoded.load == loadKeep,
	})
	if err != nil {
		return err
	}
	defer native.library.ReleaseRenderPassEncoder(pass)
	first := encoded.first
	for _, run := range encoded.runs {
		native.library.SetPipeline(pass, run.pipeline)
		if run.bind != 0 {
			native.library.SetBindGroup(pass, 0, run.bind)
		}
		native.library.SetVertexBuffer(pass, 0, work.buffer, work.offset, uint64(len(work.instances)))
		native.library.Draw(pass, quadVertices, run.count, 0, first)
		first += run.count
	}
	native.library.EndPass(pass)
	return nil
}

func (native *nativeGPU) read(buffer webgpu.Buffer, size uint64, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var data []byte
	var failed error
	caught := native.scoped(func() { data, failed = native.library.MapRead(ctx, native.device, buffer, 0, size) })
	if err := errors.Join(failed, caught); err != nil {
		return nil, err
	}
	return data, nil
}

func (native *nativeGPU) release(gone release) {
	if gone.bind != 0 {
		native.library.ReleaseBindGroup(gone.bind)
	}
	if gone.view != 0 {
		native.library.ReleaseTextureView(gone.view)
	}
	if gone.texture != 0 {
		native.library.ReleaseTexture(gone.texture)
	}
	if gone.buffer != 0 {
		native.library.ReleaseBuffer(gone.buffer)
	}
}

// close releases the pipelines and what they were made of. What is made after
// is made anew, and closing twice releases nothing twice.
func (native *nativeGPU) close() {
	for _, pipeline := range slices.Backward(native.pipelines) {
		native.library.ReleaseRenderPipeline(pipeline)
	}
	native.pipelines = nil
	for _, module := range native.modules {
		native.library.ReleaseShaderModule(module)
	}
	native.modules = nil
	if native.pipelineLayout != 0 {
		native.library.ReleasePipelineLayout(native.pipelineLayout)
		native.pipelineLayout = 0
	}
	if native.groupLayout != 0 {
		native.library.ReleaseBindGroupLayout(native.groupLayout)
		native.groupLayout = 0
	}
}
