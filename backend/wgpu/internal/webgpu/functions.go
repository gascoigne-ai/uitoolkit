//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import "unsafe"

// functions holds the C functions the package calls, one field each, filled by
// Load. The set is fixed at compile time, so it is a struct and not a map by
// name; symbols lists which symbol fills which field.
//
// No signature has a Go func parameter: purego would use up one of its callback
// slots on every call.
type functions struct {
	getVersion func() uint32

	createInstance         func(*instanceDescriptor) Instance
	instanceProcessEvents  func(Instance)
	instanceRequestAdapter func(Instance, *requestAdapterOptions, callbackInfo) uint64
	instanceRelease        func(Instance)

	adapterGetInfo         func(Adapter, *adapterInfo) uint32
	adapterInfoFreeMembers func(adapterInfo)
	adapterRequestDevice   func(Adapter, *deviceDescriptor, callbackInfo) uint64
	adapterRelease         func(Adapter)

	deviceGetQueue func(Device) Queue
	devicePoll     func(Device, uint32, *uint64) uint32
	deviceRelease  func(Device)
	queueRelease   func(Queue)
	deviceAddRef   func(Device)
	queueAddRef    func(Queue)

	devicePushErrorScope func(Device, uint32)
	devicePopErrorScope  func(Device, callbackInfo) uint64

	deviceCreateTexture        func(Device, *textureDescriptor) Texture
	textureCreateView          func(Texture, *textureViewDescriptor) TextureView
	deviceCreateBuffer         func(Device, *bufferDescriptor) Buffer
	deviceCreateCommandEncoder func(Device, unsafe.Pointer) CommandEncoder
	textureRelease             func(Texture)
	textureViewRelease         func(TextureView)
	bufferRelease              func(Buffer)
	commandEncoderRelease      func(CommandEncoder)
	commandBufferRelease       func(CommandBuffer)
	renderPassEncoderRelease   func(RenderPassEncoder)
	surfaceRelease             func(Surface)

	instanceCreateSurface          func(Instance, *surfaceDescriptor) Surface
	surfaceGetCapabilities         func(Surface, Adapter, *surfaceCapabilities) uint32
	surfaceCapabilitiesFreeMembers func(surfaceCapabilities)
	surfaceConfigure               func(Surface, *surfaceConfiguration)
	surfaceUnconfigure             func(Surface)
	surfaceGetCurrentTexture       func(Surface, *surfaceTexture)
	surfacePresent                 func(Surface) uint32

	deviceCreateShaderModule         func(Device, *shaderModuleDescriptor) ShaderModule
	shaderModuleRelease              func(ShaderModule)
	deviceCreateRenderPipeline       func(Device, *renderPipelineDescriptor) RenderPipeline
	renderPipelineRelease            func(RenderPipeline)
	renderPassEncoderSetPipeline     func(RenderPassEncoder, RenderPipeline)
	renderPassEncoderSetVertexBuffer func(pass RenderPassEncoder, slot uint32, buffer Buffer, offset, size uint64)
	renderPassEncoderDraw            func(pass RenderPassEncoder, vertexCount, instanceCount, firstVertex, firstInstance uint32)
	queueWriteBuffer                 func(queue Queue, buffer Buffer, offset uint64, data unsafe.Pointer, size uintptr)

	deviceCreateBindGroupLayout        func(Device, *bindGroupLayoutDescriptor) BindGroupLayout
	deviceCreatePipelineLayout         func(Device, *pipelineLayoutDescriptor) PipelineLayout
	deviceCreateBindGroup              func(Device, *bindGroupDescriptor) BindGroup
	bindGroupRelease                   func(BindGroup)
	bindGroupLayoutRelease             func(BindGroupLayout)
	pipelineLayoutRelease              func(PipelineLayout)
	renderPassEncoderSetBindGroup      func(pass RenderPassEncoder, index uint32, group BindGroup, offsetCount uintptr, offsets *uint32)
	queueWriteTexture                  func(Queue, *texelCopyTextureInfo, unsafe.Pointer, uintptr, *texelCopyBufferLayout, *extent3D)
	commandEncoderCopyTextureToTexture func(encoder CommandEncoder, source, destination *texelCopyTextureInfo, size *extent3D)

	commandEncoderBeginRenderPass     func(CommandEncoder, *renderPassDescriptor) RenderPassEncoder
	renderPassEncoderSetViewport      func(pass RenderPassEncoder, x, y, width, height, minDepth, maxDepth float32)
	renderPassEncoderEnd              func(RenderPassEncoder)
	commandEncoderCopyTextureToBuffer func(CommandEncoder, *texelCopyTextureInfo, *texelCopyBufferInfo, *extent3D)
	commandEncoderFinish              func(CommandEncoder, unsafe.Pointer) CommandBuffer
	queueSubmit                       func(Queue, uintptr, *CommandBuffer)
	queueOnSubmittedWorkDone          func(Queue, callbackInfo) uint64

	bufferMapAsync            func(buffer Buffer, mode uint64, offset, size uintptr, callback callbackInfo) uint64
	bufferGetConstMappedRange func(buffer Buffer, offset, size uintptr) unsafe.Pointer
	bufferUnmap               func(Buffer)
}

type symbol struct {
	name   string
	target any
}

func (table *functions) symbols() []symbol {
	return []symbol{
		{"wgpuGetVersion", &table.getVersion},
		{"wgpuCreateInstance", &table.createInstance},
		{"wgpuInstanceProcessEvents", &table.instanceProcessEvents},
		{"wgpuInstanceRequestAdapter", &table.instanceRequestAdapter},
		{"wgpuInstanceRelease", &table.instanceRelease},
		{"wgpuAdapterGetInfo", &table.adapterGetInfo},
		{"wgpuAdapterInfoFreeMembers", &table.adapterInfoFreeMembers},
		{"wgpuAdapterRequestDevice", &table.adapterRequestDevice},
		{"wgpuAdapterRelease", &table.adapterRelease},
		{"wgpuDeviceGetQueue", &table.deviceGetQueue},
		{"wgpuDevicePoll", &table.devicePoll},
		{"wgpuDeviceRelease", &table.deviceRelease},
		{"wgpuQueueRelease", &table.queueRelease},
		{"wgpuDeviceAddRef", &table.deviceAddRef},
		{"wgpuQueueAddRef", &table.queueAddRef},
		{"wgpuDevicePushErrorScope", &table.devicePushErrorScope},
		{"wgpuDevicePopErrorScope", &table.devicePopErrorScope},
		{"wgpuDeviceCreateTexture", &table.deviceCreateTexture},
		{"wgpuTextureCreateView", &table.textureCreateView},
		{"wgpuDeviceCreateBuffer", &table.deviceCreateBuffer},
		{"wgpuDeviceCreateCommandEncoder", &table.deviceCreateCommandEncoder},
		{"wgpuTextureRelease", &table.textureRelease},
		{"wgpuTextureViewRelease", &table.textureViewRelease},
		{"wgpuBufferRelease", &table.bufferRelease},
		{"wgpuCommandEncoderRelease", &table.commandEncoderRelease},
		{"wgpuCommandBufferRelease", &table.commandBufferRelease},
		{"wgpuRenderPassEncoderRelease", &table.renderPassEncoderRelease},
		{"wgpuSurfaceRelease", &table.surfaceRelease},
		{"wgpuInstanceCreateSurface", &table.instanceCreateSurface},
		{"wgpuSurfaceGetCapabilities", &table.surfaceGetCapabilities},
		{"wgpuSurfaceCapabilitiesFreeMembers", &table.surfaceCapabilitiesFreeMembers},
		{"wgpuSurfaceConfigure", &table.surfaceConfigure},
		{"wgpuSurfaceUnconfigure", &table.surfaceUnconfigure},
		{"wgpuSurfaceGetCurrentTexture", &table.surfaceGetCurrentTexture},
		{"wgpuSurfacePresent", &table.surfacePresent},
		{"wgpuCommandEncoderBeginRenderPass", &table.commandEncoderBeginRenderPass},
		{"wgpuRenderPassEncoderSetViewport", &table.renderPassEncoderSetViewport},
		{"wgpuRenderPassEncoderEnd", &table.renderPassEncoderEnd},
		{"wgpuCommandEncoderCopyTextureToBuffer", &table.commandEncoderCopyTextureToBuffer},
		{"wgpuCommandEncoderFinish", &table.commandEncoderFinish},
		{"wgpuQueueSubmit", &table.queueSubmit},
		{"wgpuQueueOnSubmittedWorkDone", &table.queueOnSubmittedWorkDone},
		{"wgpuBufferMapAsync", &table.bufferMapAsync},
		{"wgpuBufferGetConstMappedRange", &table.bufferGetConstMappedRange},
		{"wgpuBufferUnmap", &table.bufferUnmap},
		{"wgpuDeviceCreateShaderModule", &table.deviceCreateShaderModule},
		{"wgpuShaderModuleRelease", &table.shaderModuleRelease},
		{"wgpuDeviceCreateRenderPipeline", &table.deviceCreateRenderPipeline},
		{"wgpuRenderPipelineRelease", &table.renderPipelineRelease},
		{"wgpuRenderPassEncoderSetPipeline", &table.renderPassEncoderSetPipeline},
		{"wgpuRenderPassEncoderSetVertexBuffer", &table.renderPassEncoderSetVertexBuffer},
		{"wgpuRenderPassEncoderDraw", &table.renderPassEncoderDraw},
		{"wgpuQueueWriteBuffer", &table.queueWriteBuffer},
		{"wgpuDeviceCreateBindGroupLayout", &table.deviceCreateBindGroupLayout},
		{"wgpuDeviceCreatePipelineLayout", &table.deviceCreatePipelineLayout},
		{"wgpuDeviceCreateBindGroup", &table.deviceCreateBindGroup},
		{"wgpuBindGroupRelease", &table.bindGroupRelease},
		{"wgpuBindGroupLayoutRelease", &table.bindGroupLayoutRelease},
		{"wgpuPipelineLayoutRelease", &table.pipelineLayoutRelease},
		{"wgpuRenderPassEncoderSetBindGroup", &table.renderPassEncoderSetBindGroup},
		{"wgpuQueueWriteTexture", &table.queueWriteTexture},
		{"wgpuCommandEncoderCopyTextureToTexture", &table.commandEncoderCopyTextureToTexture},
	}
}
