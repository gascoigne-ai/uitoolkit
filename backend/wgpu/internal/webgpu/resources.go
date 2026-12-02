//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import "fmt"

// The Create calls return an error only when wgpu-native returns no object. A
// descriptor it finds invalid still gives a handle, to an object that is itself
// invalid; the reason arrives as an error of the device (DeviceErrors).

// CreateTexture makes a texture.
func (library *Library) CreateTexture(device Device, options TextureOptions) (Texture, error) {
	var frame callFrame
	defer frame.release()
	descriptor := &textureDescriptor{
		Label:         frame.stringView(options.Label),
		Usage:         options.Usage,
		Dimension:     textureDimension2D,
		Size:          extent3D{Width: options.Width, Height: options.Height, DepthOrArrayLayers: 1},
		Format:        options.Format,
		MipLevelCount: 1,
		SampleCount:   max(options.Samples, 1),
	}
	frame.pin(descriptor)
	return created("texture", library.functions.deviceCreateTexture(device, descriptor))
}

// CreateView makes the default view of a texture.
func (library *Library) CreateView(texture Texture) (TextureView, error) {
	return created("texture view", library.functions.textureCreateView(texture, nil))
}

// CreateViewAs makes a view of a whole two-dimensional texture of one mip level
// in format: its own, or one it lists as a view format. Another format is an
// error of the device, which a Scoped call catches, and the view that comes back
// is not to be drawn into.
func (library *Library) CreateViewAs(texture Texture, format TextureFormat) (TextureView, error) {
	var frame callFrame
	defer frame.release()
	// A zero count of levels or layers ends the process, so both say that the
	// rest of the texture is meant.
	descriptor := &textureViewDescriptor{
		Format: format, Aspect: textureAspectAll,
		MipLevelCount: mipLevelCountUndefined, ArrayLayerCount: arrayLayerCountUndefined,
	}
	frame.pin(descriptor)
	return created("texture view", library.functions.textureCreateView(texture, descriptor))
}

// CreateBuffer makes a buffer.
func (library *Library) CreateBuffer(device Device, options BufferOptions) (Buffer, error) {
	var frame callFrame
	defer frame.release()
	descriptor := &bufferDescriptor{
		Label: frame.stringView(options.Label),
		Usage: options.Usage,
		Size:  options.Size,
	}
	frame.pin(descriptor)
	return created("buffer", library.functions.deviceCreateBuffer(device, descriptor))
}

// CreateCommandEncoder makes an encoder of commands.
func (library *Library) CreateCommandEncoder(device Device) (CommandEncoder, error) {
	return created("command encoder", library.functions.deviceCreateCommandEncoder(device, nil))
}

// BeginRenderPass starts a pass on the encoder.
func (library *Library) BeginRenderPass(encoder CommandEncoder, options RenderPassOptions) (RenderPassEncoder, error) {
	var frame callFrame
	defer frame.release()
	attachment := &renderPassColorAttachment{
		View:       options.Target,
		DepthSlice: depthSliceUndefined,
		LoadOp:     loadOpClear,
		StoreOp:    storeOpStore,
		ClearValue: options.Clear,
	}
	if options.Load {
		attachment.LoadOp = loadOpLoad
	}
	frame.pin(attachment)
	descriptor := &renderPassDescriptor{
		Label:                frame.stringView(options.Label),
		ColorAttachmentCount: 1,
		ColorAttachments:     attachment,
	}
	frame.pin(descriptor)
	return created("render pass", library.functions.commandEncoderBeginRenderPass(encoder, descriptor))
}

// SetViewport maps what the pass draws into a rectangle of the target and a
// range of depths.
func (library *Library) SetViewport(pass RenderPassEncoder, x, y, width, height, minDepth, maxDepth float32) {
	library.functions.renderPassEncoderSetViewport(pass, x, y, width, height, minDepth, maxDepth)
}

// EndPass ends a render pass.
func (library *Library) EndPass(pass RenderPassEncoder) { library.functions.renderPassEncoderEnd(pass) }

// CopyTextureToBuffer records a copy of a region of texture into the start of
// buffer.
func (library *Library) CopyTextureToBuffer(encoder CommandEncoder, texture Texture, buffer Buffer, region CopyRegion) {
	var frame callFrame
	defer frame.release()
	source := &texelCopyTextureInfo{Texture: texture, Aspect: textureAspectAll}
	destination := &texelCopyBufferInfo{
		Layout: texelCopyBufferLayout{BytesPerRow: region.BytesPerRow, RowsPerImage: region.Height},
		Buffer: buffer,
	}
	size := &extent3D{Width: region.Width, Height: region.Height, DepthOrArrayLayers: 1}
	frame.pin(source)
	frame.pin(destination)
	frame.pin(size)
	library.functions.commandEncoderCopyTextureToBuffer(encoder, source, destination, size)
}

// Finish ends the recording and returns the commands.
func (library *Library) Finish(encoder CommandEncoder) (CommandBuffer, error) {
	return created("command buffer", library.functions.commandEncoderFinish(encoder, nil))
}

// Submit hands commands to the queue. wgpu-native aborts the process when asked
// to submit commands that failed to encode, so read DeviceErrors after Finish.
func (library *Library) Submit(queue Queue, commands ...CommandBuffer) {
	if len(commands) == 0 {
		return
	}
	var frame callFrame
	defer frame.release()
	frame.pin(&commands[0])
	library.functions.queueSubmit(queue, uintptr(len(commands)), &commands[0])
}

func created[H ~uintptr](what string, handle H) (H, error) {
	if handle == 0 {
		return 0, fmt.Errorf("create %s: wgpu-native returned none", what)
	}
	return handle, nil
}

// ReleaseTexture releases a texture.
func (library *Library) ReleaseTexture(texture Texture) { library.functions.textureRelease(texture) }

// ReleaseTextureView releases a texture view.
func (library *Library) ReleaseTextureView(view TextureView) {
	library.functions.textureViewRelease(view)
}

// ReleaseBuffer releases a buffer.
func (library *Library) ReleaseBuffer(buffer Buffer) { library.functions.bufferRelease(buffer) }

// ReleaseCommandEncoder releases a command encoder.
func (library *Library) ReleaseCommandEncoder(encoder CommandEncoder) {
	library.functions.commandEncoderRelease(encoder)
}

// ReleaseCommandBuffer releases a command buffer.
func (library *Library) ReleaseCommandBuffer(commands CommandBuffer) {
	library.functions.commandBufferRelease(commands)
}

// ReleaseRenderPassEncoder releases a render pass encoder.
func (library *Library) ReleaseRenderPassEncoder(pass RenderPassEncoder) {
	library.functions.renderPassEncoderRelease(pass)
}
