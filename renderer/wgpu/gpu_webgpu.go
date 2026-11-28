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
// and the queue are their creator's; the shader module and the pipelines are
// its own.
type nativeGPU struct {
	library *webgpu.Library
	device  webgpu.Device
	queue   webgpu.Queue
	// module is made with the first pipeline.
	module    webgpu.ShaderModule
	pipelines []webgpu.RenderPipeline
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
	texture, err := native.library.CreateTexture(native.device, webgpu.TextureOptions{
		Label: "wgpurender target", Width: uint32(width), Height: uint32(height), Format: format,
		Usage: webgpu.TextureUsageRenderAttachment | webgpu.TextureUsageCopySrc,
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
	if native.module == 0 {
		module, err := native.library.CreateShaderModule(native.device, "wgpurender geometry", geometryShader)
		if err == nil {
			err = native.reported()
		}
		if err != nil {
			return 0, fmt.Errorf("shader: %w", err)
		}
		native.module = module
	}
	pipeline, err := native.library.CreateRenderPipeline(native.device, webgpu.RenderPipelineOptions{
		Label: "wgpurender geometry", Module: native.module,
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
	if encoded.count > 0 {
		native.library.SetPipeline(pass, encoded.pipeline)
		native.library.SetVertexBuffer(pass, 0, work.buffer, work.offset, uint64(len(work.instances)))
		native.library.Draw(pass, quadVertices, encoded.count, 0, encoded.first)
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

func (native *nativeGPU) close() {
	for _, pipeline := range slices.Backward(native.pipelines) {
		native.library.ReleaseRenderPipeline(pipeline)
	}
	native.pipelines = nil
	if native.module != 0 {
		native.library.ReleaseShaderModule(native.module)
		native.module = 0
	}
}
