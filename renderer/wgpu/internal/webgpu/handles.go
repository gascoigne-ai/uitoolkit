package webgpu

// A handle is the address of an object that wgpu-native owns. Go never
// dereferences it. Zero means none. A handle is valid only in the loaded
// wgpu-native that made it, until it is released, which every Library of that
// copy sees alike (Load, LoadLoaded); releasing it twice is a bug of the caller.
type (
	// Instance is a WGPUInstance.
	Instance uintptr
	// Adapter is a WGPUAdapter.
	Adapter uintptr
	// Device is a WGPUDevice.
	Device uintptr
	// Queue is a WGPUQueue.
	Queue uintptr
	// Texture is a WGPUTexture.
	Texture uintptr
	// TextureView is a WGPUTextureView.
	TextureView uintptr
	// Buffer is a WGPUBuffer.
	Buffer uintptr
	// CommandEncoder is a WGPUCommandEncoder.
	CommandEncoder uintptr
	// CommandBuffer is a WGPUCommandBuffer.
	CommandBuffer uintptr
	// RenderPassEncoder is a WGPURenderPassEncoder.
	RenderPassEncoder uintptr
	// Surface is a WGPUSurface.
	Surface uintptr
	// ShaderModule is a WGPUShaderModule.
	ShaderModule uintptr
	// BindGroup is a WGPUBindGroup.
	BindGroup uintptr
	// BindGroupLayout is a WGPUBindGroupLayout.
	BindGroupLayout uintptr
	// PipelineLayout is a WGPUPipelineLayout.
	PipelineLayout uintptr
	// RenderPipeline is a WGPURenderPipeline.
	RenderPipeline uintptr
)
