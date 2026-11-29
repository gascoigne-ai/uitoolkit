//go:build (darwin || linux) && (amd64 || arm64)

// The gpu port over wgpu-native.

package wgpurender

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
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
// and the queue are their creator's; the shader modules, the layouts and the
// pipelines are its own.
type nativeGPU struct {
	library *webgpu.Library
	device  webgpu.Device
	queue   webgpu.Queue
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

// reported is what the device has reported since the last time, as one error.
func (native *nativeGPU) reported() error {
	return errors.Join(native.library.DeviceErrors(native.device)...)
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
	texture, err := native.library.CreateTexture(native.device, webgpu.TextureOptions{
		Label: label, Width: uint32(width), Height: uint32(height), Format: format, Usage: usage,
	})
	if err != nil {
		return 0, 0, err
	}
	view, err := native.library.CreateView(texture)
	if err == nil {
		err = native.reported()
	}
	if err != nil {
		native.release(release{texture: texture, view: view})
		return 0, 0, err
	}
	return texture, view, nil
}

func (native *nativeGPU) writeTexture(texture webgpu.Texture, data []byte, bytesPerRow, width, height int) {
	native.library.WriteTexture(native.queue, texture, data, uint32(bytesPerRow), uint32(width), uint32(height))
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
	if err := native.layouts(); err != nil {
		return 0, err
	}
	bind, err := native.library.CreateTextureBindGroup(native.device, "wgpurender texture", native.groupLayout, view)
	if err != nil {
		return 0, errors.Join(err, native.reported())
	}
	if err := native.reported(); err != nil {
		native.library.ReleaseBindGroup(bind)
		return 0, err
	}
	return bind, nil
}

// module is the compiled shader of a program.
func (native *nativeGPU) module(of program) (webgpu.ShaderModule, error) {
	if made, ok := native.modules[of]; ok {
		return made, nil
	}
	made, err := native.library.CreateShaderModule(native.device, shaders[of].label, shaders[of].source)
	if err == nil {
		err = native.reported()
	}
	if err != nil {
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
	buffer, err := native.library.CreateBuffer(native.device, options)
	if err != nil {
		return 0, err
	}
	if err := native.reported(); err != nil {
		native.library.ReleaseBuffer(buffer)
		return 0, err
	}
	return buffer, nil
}

func (native *nativeGPU) pipeline(key pipelineKey) (webgpu.RenderPipeline, error) {
	module, err := native.module(key.program)
	if err != nil {
		return 0, err
	}
	var layout webgpu.PipelineLayout
	if key.program == programPicture {
		if err := native.layouts(); err != nil {
			return 0, err
		}
		layout = native.pipelineLayout
	}
	pipeline, err := native.library.CreateRenderPipeline(native.device, webgpu.RenderPipelineOptions{
		Label: shaders[key.program].label, Module: module, Layout: layout,
		VertexEntry: "vertex_main", FragmentEntry: "fragment_main",
		Stride: uint64(instanceSize), Attributes: instanceAttributes,
		Format: key.format, Samples: key.samples, Depth: key.depth,
	})
	if err != nil {
		return 0, err
	}
	if err := native.reported(); err != nil {
		native.library.ReleaseRenderPipeline(pipeline)
		return 0, err
	}
	native.pipelines = append(native.pipelines, pipeline)
	return pipeline, nil
}

// submit encodes the work into one command buffer. The errors of the device are
// read before the submit: wgpu-native aborts the process on a submit of
// commands that failed to encode.
func (native *nativeGPU) submit(work encodeWork) error {
	encoder, err := native.library.CreateCommandEncoder(native.device)
	if err != nil {
		return err
	}
	defer native.library.ReleaseCommandEncoder(encoder)
	native.library.WriteBuffer(native.queue, work.buffer, work.offset, work.instances)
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
	commands, err := native.library.Finish(encoder)
	if err != nil {
		return errors.Join(err, native.reported())
	}
	defer native.library.ReleaseCommandBuffer(commands)
	if err := native.reported(); err != nil {
		return err
	}
	native.library.Submit(native.queue, commands)
	return nil
}

func (native *nativeGPU) encodePass(encoder webgpu.CommandEncoder, work encodeWork, encoded encodedPass) error {
	pass, err := native.library.BeginRenderPass(encoder, webgpu.RenderPassOptions{
		Label: "wgpurender", Target: encoded.view, Load: encoded.load == loadKeep,
	})
	if err != nil {
		return errors.Join(err, native.reported())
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
	data, err := native.library.MapRead(ctx, native.device, buffer, 0, size)
	if err != nil {
		return nil, errors.Join(err, native.reported())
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
