//go:build (darwin || linux) && (amd64 || arm64)

// Textures that shaders sample: their writes, copies and the objects that bind
// them to a pipeline.

package webgpu

import (
	"image"
	"unsafe"
)

// CreateTextureBindGroupLayout makes the layout of a group of one binding, at
// 0: a two-dimensional texture of floats, one sample a texel, that the fragment
// shader reads.
func (library *Library) CreateTextureBindGroupLayout(device Device, label string) (BindGroupLayout, error) {
	var frame callFrame
	defer frame.release()
	entry := &bindGroupLayoutEntry{
		Visibility: shaderStageFragment,
		Texture:    textureBindingLayout{SampleType: textureSampleTypeFloat, ViewDimension: textureViewDimension2D},
	}
	frame.pin(entry)
	descriptor := &bindGroupLayoutDescriptor{Label: frame.stringView(label), EntryCount: 1, Entries: entry}
	frame.pin(descriptor)
	return created("bind group layout", library.functions.deviceCreateBindGroupLayout(device, descriptor))
}

// CreatePipelineLayout makes the layout of pipelines that bind one group, at 0,
// of the layout group. Such pipelines share their bind groups.
func (library *Library) CreatePipelineLayout(device Device, label string, group BindGroupLayout) (PipelineLayout, error) {
	var frame callFrame
	defer frame.release()
	groups := &[1]BindGroupLayout{group}
	frame.pin(groups)
	descriptor := &pipelineLayoutDescriptor{Label: frame.stringView(label), BindGroupLayoutCount: 1, BindGroupLayouts: &groups[0]}
	frame.pin(descriptor)
	return created("pipeline layout", library.functions.deviceCreatePipelineLayout(device, descriptor))
}

// CreateTextureBindGroup binds a view to a group of the layout of
// CreateTextureBindGroupLayout.
func (library *Library) CreateTextureBindGroup(device Device, label string, layout BindGroupLayout, view TextureView) (BindGroup, error) {
	var frame callFrame
	defer frame.release()
	entry := &bindGroupEntry{TextureView: view}
	frame.pin(entry)
	descriptor := &bindGroupDescriptor{Label: frame.stringView(label), Layout: layout, EntryCount: 1, Entries: entry}
	frame.pin(descriptor)
	return created("bind group", library.functions.deviceCreateBindGroup(device, descriptor))
}

// SetBindGroup sets the group at index for the draws that follow in the pass.
func (library *Library) SetBindGroup(pass RenderPassEncoder, index uint32, group BindGroup) {
	library.functions.renderPassEncoderSetBindGroup(pass, index, group, 0, nil)
}

// WriteTexture queues a write of the texels of region, which lies inside the
// texture. Data starts at the first texel of region and its rows lie
// bytesPerRow apart; unlike a copy from a buffer, that need not be a multiple of
// 256. The write happens before the commands of the next submit. Data is pinned
// for the call, which copies it.
func (library *Library) WriteTexture(queue Queue, texture Texture, data []byte, bytesPerRow uint32, region image.Rectangle) {
	width, height := uint32(region.Dx()), uint32(region.Dy())
	if len(data) == 0 {
		return
	}
	var frame callFrame
	defer frame.release()
	destination := &texelCopyTextureInfo{
		Texture: texture, Aspect: textureAspectAll,
		Origin: origin3D{X: uint32(region.Min.X), Y: uint32(region.Min.Y)},
	}
	layout := &texelCopyBufferLayout{BytesPerRow: bytesPerRow, RowsPerImage: height}
	size := &extent3D{Width: width, Height: height, DepthOrArrayLayers: 1}
	frame.pin(destination)
	frame.pin(layout)
	frame.pin(size)
	frame.pin(&data[0])
	library.functions.queueWriteTexture(queue, destination, unsafe.Pointer(&data[0]), uintptr(len(data)), layout, size)
}

// CopyTextureToTexture records a copy of width by height texels, from the
// origin of one texture to the origin of another of the same format.
func (library *Library) CopyTextureToTexture(encoder CommandEncoder, from, to Texture, width, height uint32) {
	var frame callFrame
	defer frame.release()
	source := &texelCopyTextureInfo{Texture: from, Aspect: textureAspectAll}
	destination := &texelCopyTextureInfo{Texture: to, Aspect: textureAspectAll}
	size := &extent3D{Width: width, Height: height, DepthOrArrayLayers: 1}
	frame.pin(source)
	frame.pin(destination)
	frame.pin(size)
	library.functions.commandEncoderCopyTextureToTexture(encoder, source, destination, size)
}

// ReleaseBindGroup releases a bind group.
func (library *Library) ReleaseBindGroup(group BindGroup) { library.functions.bindGroupRelease(group) }

// ReleaseBindGroupLayout releases a bind group layout.
func (library *Library) ReleaseBindGroupLayout(layout BindGroupLayout) {
	library.functions.bindGroupLayoutRelease(layout)
}

// ReleasePipelineLayout releases a pipeline layout.
func (library *Library) ReleasePipelineLayout(layout PipelineLayout) {
	library.functions.pipelineLayoutRelease(layout)
}
