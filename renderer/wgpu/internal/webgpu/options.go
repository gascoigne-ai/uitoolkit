package webgpu

import "fmt"

// AdapterInfo describes an adapter, in Go memory.
type AdapterInfo struct {
	Vendor       string
	Architecture string
	Device       string
	Description  string
	Backend      BackendType
	Type         AdapterType
	VendorID     uint32
	DeviceID     uint32
}

// AdapterOptions says which adapter is wanted; the zero value leaves the choice
// to wgpu-native.
type AdapterOptions struct {
	// ForceFallback asks for the software adapter.
	ForceFallback bool
	Backend       BackendType
	// CompatibleSurface, when set, asks for an adapter that can present to it.
	CompatibleSurface Surface
}

// adapterRequest is what wgpu-native reads of the options.
func adapterRequest(options AdapterOptions) *requestAdapterOptions {
	request := &requestAdapterOptions{
		FeatureLevel: featureLevelCore, BackendType: options.Backend, CompatibleSurface: options.CompatibleSurface,
	}
	if options.ForceFallback {
		request.ForceFallbackAdapter = 1
	}
	return request
}

// DeviceOptions describes a device. The device always gets the handlers for
// uncaptured errors and for its loss; what they receive is kept for
// DeviceErrors.
type DeviceOptions struct {
	Label string
	// OnError, when set, is also called with each of those errors, inside the C
	// callback. It must not call into the library.
	OnError func(DeviceError)
}

// DeviceError is an error a device reported on its own: a validation error that
// no error scope caught, or the loss of the device.
type DeviceError struct {
	Lost    bool
	Code    uint32
	Message string
}

// Error describes the error with the message of wgpu-native.
func (err DeviceError) Error() string {
	what := "error type"
	if err.Lost {
		what = "lost, reason"
	}
	return fmt.Sprintf("wgpu device %s %d: %s", what, err.Code, err.Message)
}

// TextureOptions describes a two-dimensional texture of one mip level.
type TextureOptions struct {
	Label  string
	Width  uint32
	Height uint32
	Format TextureFormat
	Usage  TextureUsage
	// Samples is how many samples a texel has; zero is one.
	Samples uint32
}

// BufferOptions describes a buffer.
type BufferOptions struct {
	Label string
	Size  uint64
	Usage BufferUsage
}

// RenderPassOptions describes a pass on one color target that stores what it
// draws. It starts from Clear or, with Load, from what the target holds.
type RenderPassOptions struct {
	Label  string
	Target TextureView
	Load   bool
	Clear  Color
}

// VertexAttribute is one field of a vertex as the shader reads it.
type VertexAttribute struct {
	Format   VertexFormat
	Offset   uint64
	Location uint32
}

// RenderPipelineOptions describes a pipeline that draws triangle lists, none
// culled, from one vertex buffer stepped once an instance, and lays the
// premultiplied color of the shader over the target.
type RenderPipelineOptions struct {
	Label         string
	Module        ShaderModule
	VertexEntry   string
	FragmentEntry string
	// Layout is what the shader binds; zero leaves the layout to the shader,
	// which gives each pipeline one of its own.
	Layout     PipelineLayout
	Stride     uint64
	Attributes []VertexAttribute
	Format     TextureFormat
	Samples    uint32
	// Depth is the format of the depth attachment of the passes the pipeline
	// draws in, which it neither tests nor writes. Zero means none.
	Depth TextureFormat
}

// CopyRegion is the part of a texture, from its origin, that is copied into a
// buffer, and how its rows lie there. BytesPerRow is a multiple of 256.
type CopyRegion struct {
	Width       uint32
	Height      uint32
	BytesPerRow uint32
}

// maxDeviceErrors is how many errors of one device are kept until DeviceErrors
// reads them; the rest are only counted.
const maxDeviceErrors = 16
