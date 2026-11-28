package webgpu

import "unsafe"

// The types below mirror the C structs of the headers of the pinned release:
// the same fields in the same order with Go's natural alignment, a blank field
// where the table testdata/layout.txt shows a gap. A field name is the C name
// with a capital letter. layout_test.go compares each with the table.
//
// A pointer to something Go owns is a real pointer, so the garbage collector
// sees it; a callFrame pins what it points to for the one call that reads it. A
// pointer the package never sets is an unsafe.Pointer or a handle left zero.
// Userdata is a uintptr because it carries a call ID, never a pointer.

// stringView is WGPUStringView: bytes with an explicit length. The package
// never writes WGPU_STRLEN.
type stringView struct {
	Data   unsafe.Pointer
	Length uintptr
}

type chainedStruct struct {
	Next  *chainedStruct
	SType uint32
	_     [4]byte
}

// nativeDisplayHandle holds a union in Data; the package leaves it zero.
type nativeDisplayHandle struct {
	Type uint32
	_    [4]byte
	Data [2]uintptr
}

type instanceExtras struct {
	Chain                   chainedStruct
	Backends                InstanceBackend
	Flags                   uint64
	Dx12ShaderCompiler      uint32
	Gles3MinorVersion       uint32
	GlFenceBehaviour        uint32
	_                       [4]byte
	DxcPath                 stringView
	DxcMaxShaderModel       uint32
	Dx12PresentationSystem  uint32
	BudgetForDeviceCreation *uint8
	BudgetForDeviceLoss     *uint8
	DisplayHandle           nativeDisplayHandle
}

type instanceDescriptor struct {
	NextInChain          *chainedStruct
	RequiredFeatureCount uintptr
	RequiredFeatures     *uint32
	RequiredLimits       unsafe.Pointer
}

type requestAdapterOptions struct {
	NextInChain          *chainedStruct
	FeatureLevel         uint32
	PowerPreference      uint32
	ForceFallbackAdapter uint32
	BackendType          BackendType
	CompatibleSurface    Surface
}

// callbackInfo is the shape the C structs WGPURequestAdapterCallbackInfo,
// WGPURequestDeviceCallbackInfo, WGPUDeviceLostCallbackInfo,
// WGPUBufferMapCallbackInfo and WGPUQueueWorkDoneCallbackInfo share. Callback
// is the address of a C function made once (callbacks.go); a Go func here would
// make purego use up a callback slot on every call.
type callbackInfo struct {
	NextInChain *chainedStruct
	Mode        uint32
	_           [4]byte
	Callback    uintptr
	Userdata1   uintptr
	Userdata2   uintptr
}

type uncapturedErrorCallbackInfo struct {
	NextInChain *chainedStruct
	Callback    uintptr
	Userdata1   uintptr
	Userdata2   uintptr
}

type queueDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
}

type deviceDescriptor struct {
	NextInChain                 *chainedStruct
	Label                       stringView
	RequiredFeatureCount        uintptr
	RequiredFeatures            *uint32
	RequiredLimits              unsafe.Pointer
	DefaultQueue                queueDescriptor
	DeviceLostCallbackInfo      callbackInfo
	UncapturedErrorCallbackInfo uncapturedErrorCallbackInfo
}

type adapterInfo struct {
	NextInChain     *chainedStruct
	Vendor          stringView
	Architecture    stringView
	Device          stringView
	Description     stringView
	BackendType     BackendType
	AdapterType     AdapterType
	VendorID        uint32
	DeviceID        uint32
	SubgroupMinSize uint32
	SubgroupMaxSize uint32
}

type extent3D struct {
	Width              uint32
	Height             uint32
	DepthOrArrayLayers uint32
}

type origin3D struct {
	X uint32
	Y uint32
	Z uint32
}

// Color is WGPUColor, channels from 0 to 1.
type Color struct {
	R float64
	G float64
	B float64
	A float64
}

type textureDescriptor struct {
	NextInChain     *chainedStruct
	Label           stringView
	Usage           TextureUsage
	Dimension       uint32
	Size            extent3D
	Format          TextureFormat
	MipLevelCount   uint32
	SampleCount     uint32
	_               [4]byte
	ViewFormatCount uintptr
	ViewFormats     *TextureFormat
}

type bufferDescriptor struct {
	NextInChain      *chainedStruct
	Label            stringView
	Usage            BufferUsage
	Size             uint64
	MappedAtCreation uint32
	_                [4]byte
}

type renderPassColorAttachment struct {
	NextInChain   *chainedStruct
	View          TextureView
	DepthSlice    uint32
	_             [4]byte
	ResolveTarget TextureView
	LoadOp        uint32
	StoreOp       uint32
	ClearValue    Color
}

type renderPassDescriptor struct {
	NextInChain            *chainedStruct
	Label                  stringView
	ColorAttachmentCount   uintptr
	ColorAttachments       *renderPassColorAttachment
	DepthStencilAttachment unsafe.Pointer
	OcclusionQuerySet      uintptr
	TimestampWrites        unsafe.Pointer
}

type texelCopyBufferLayout struct {
	Offset       uint64
	BytesPerRow  uint32
	RowsPerImage uint32
}

type texelCopyBufferInfo struct {
	Layout texelCopyBufferLayout
	Buffer Buffer
}

type texelCopyTextureInfo struct {
	Texture  Texture
	MipLevel uint32
	Origin   origin3D
	Aspect   uint32
	_        [4]byte
}
