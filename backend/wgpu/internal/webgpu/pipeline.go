//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import "unsafe"

// CreateShaderModule compiles WGSL source. A source that does not compile is a
// device error, not an error of this call.
func (library *Library) CreateShaderModule(device Device, label, source string) (ShaderModule, error) {
	var frame callFrame
	defer frame.release()
	wgsl := &shaderSourceWGSL{Chain: chainedStruct{SType: sTypeShaderSourceWGSL}, Code: frame.stringView(source)}
	frame.pin(wgsl)
	descriptor := &shaderModuleDescriptor{NextInChain: &wgsl.Chain, Label: frame.stringView(label)}
	frame.pin(descriptor)
	return created("shader module", library.functions.deviceCreateShaderModule(device, descriptor))
}

// CreateRenderPipeline makes a pipeline. What the device refuses in it is a
// device error, not an error of this call.
func (library *Library) CreateRenderPipeline(device Device, options RenderPipelineOptions) (RenderPipeline, error) {
	var frame callFrame
	defer frame.release()

	attributes := make([]vertexAttribute, len(options.Attributes))
	for i, attribute := range options.Attributes {
		attributes[i] = vertexAttribute{Format: attribute.Format, Offset: attribute.Offset, ShaderLocation: attribute.Location}
	}
	buffer := &vertexBufferLayout{
		StepMode:       vertexStepModeInstance,
		ArrayStride:    options.Stride,
		AttributeCount: uintptr(len(attributes)),
	}
	if len(attributes) > 0 {
		frame.pin(&attributes[0])
		buffer.Attributes = &attributes[0]
	}
	frame.pin(buffer)

	over := blendComponent{Operation: blendOperationAdd, SrcFactor: blendFactorOne, DstFactor: blendFactorOneMinusSrcAlpha}
	blend := &blendState{Color: over, Alpha: over}
	frame.pin(blend)
	target := &colorTargetState{Format: options.Format, Blend: blend, WriteMask: colorWriteMaskAll}
	frame.pin(target)
	fragment := &fragmentState{
		Module:      options.Module,
		EntryPoint:  frame.stringView(options.FragmentEntry),
		TargetCount: 1,
		Targets:     target,
	}
	frame.pin(fragment)

	descriptor := &renderPipelineDescriptor{
		Label:  frame.stringView(options.Label),
		Layout: uintptr(options.Layout),
		Vertex: vertexState{
			Module:      options.Module,
			EntryPoint:  frame.stringView(options.VertexEntry),
			BufferCount: 1,
			Buffers:     buffer,
		},
		Primitive:   primitiveState{Topology: primitiveTopologyTriangleList, FrontFace: frontFaceCCW, CullMode: cullModeNone},
		Multisample: multisampleState{Count: options.Samples, Mask: ^uint32(0)},
		Fragment:    fragment,
	}
	if options.Depth != 0 {
		keep := stencilFaceState{Compare: compareFunctionAlways}
		depth := &depthStencilState{
			Format:            options.Depth,
			DepthWriteEnabled: optionalBoolFalse,
			DepthCompare:      compareFunctionAlways,
			StencilFront:      keep,
			StencilBack:       keep,
		}
		frame.pin(depth)
		descriptor.DepthStencil = depth
	}
	frame.pin(descriptor)
	return created("render pipeline", library.functions.deviceCreateRenderPipeline(device, descriptor))
}

// SetPipeline sets the pipeline of the draws that follow in the pass.
func (library *Library) SetPipeline(pass RenderPassEncoder, pipeline RenderPipeline) {
	library.functions.renderPassEncoderSetPipeline(pass, pipeline)
}

// SetVertexBuffer binds size bytes of buffer from offset to a slot of the pass.
func (library *Library) SetVertexBuffer(pass RenderPassEncoder, slot uint32, buffer Buffer, offset, size uint64) {
	library.functions.renderPassEncoderSetVertexBuffer(pass, slot, buffer, offset, size)
}

// Draw draws instanceCount instances of vertexCount vertices.
func (library *Library) Draw(pass RenderPassEncoder, vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	library.functions.renderPassEncoderDraw(pass, vertexCount, instanceCount, firstVertex, firstInstance)
}

// WriteBuffer queues a write of data into buffer at offset; offset and the
// length must be multiples of four. The write happens before the commands of
// the next submit. The data is pinned for the call, which copies it: the
// caller may change it as soon as the call returns
// (TestWriteBufferCopiesDuringTheCall).
func (library *Library) WriteBuffer(queue Queue, buffer Buffer, offset uint64, data []byte) {
	if len(data) == 0 {
		return
	}
	var frame callFrame
	defer frame.release()
	frame.pin(&data[0])
	library.functions.queueWriteBuffer(queue, buffer, offset, unsafe.Pointer(&data[0]), uintptr(len(data)))
}

// ReleaseShaderModule releases a shader module.
func (library *Library) ReleaseShaderModule(module ShaderModule) {
	library.functions.shaderModuleRelease(module)
}

// ReleaseRenderPipeline releases a render pipeline.
func (library *Library) ReleaseRenderPipeline(pipeline RenderPipeline) {
	library.functions.renderPipelineRelease(pipeline)
}
