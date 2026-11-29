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

type shaderModuleDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
}

type shaderSourceWGSL struct {
	Chain chainedStruct
	Code  stringView
}

type renderPipelineDescriptor struct {
	NextInChain  *chainedStruct
	Label        stringView
	Layout       uintptr
	Vertex       vertexState
	Primitive    primitiveState
	DepthStencil *depthStencilState
	Multisample  multisampleState
	Fragment     *fragmentState
}

type vertexState struct {
	NextInChain   *chainedStruct
	Module        ShaderModule
	EntryPoint    stringView
	ConstantCount uintptr
	Constants     unsafe.Pointer
	BufferCount   uintptr
	Buffers       *vertexBufferLayout
}

type vertexBufferLayout struct {
	NextInChain    *chainedStruct
	StepMode       uint32
	_              [4]byte
	ArrayStride    uint64
	AttributeCount uintptr
	Attributes     *vertexAttribute
}

type vertexAttribute struct {
	NextInChain    *chainedStruct
	Format         VertexFormat
	_              [4]byte
	Offset         uint64
	ShaderLocation uint32
	_              [4]byte
}

type primitiveState struct {
	NextInChain      *chainedStruct
	Topology         uint32
	StripIndexFormat uint32
	FrontFace        uint32
	CullMode         uint32
	UnclippedDepth   uint32
	_                [4]byte
}

type multisampleState struct {
	NextInChain            *chainedStruct
	Count                  uint32
	Mask                   uint32
	AlphaToCoverageEnabled uint32
	_                      [4]byte
}

type depthStencilState struct {
	NextInChain         *chainedStruct
	Format              TextureFormat
	DepthWriteEnabled   uint32
	DepthCompare        uint32
	StencilFront        stencilFaceState
	StencilBack         stencilFaceState
	StencilReadMask     uint32
	StencilWriteMask    uint32
	DepthBias           int32
	DepthBiasSlopeScale float32
	DepthBiasClamp      float32
}

type stencilFaceState struct {
	Compare     uint32
	FailOp      uint32
	DepthFailOp uint32
	PassOp      uint32
}

type fragmentState struct {
	NextInChain   *chainedStruct
	Module        ShaderModule
	EntryPoint    stringView
	ConstantCount uintptr
	Constants     unsafe.Pointer
	TargetCount   uintptr
	Targets       *colorTargetState
}

type colorTargetState struct {
	NextInChain *chainedStruct
	Format      TextureFormat
	_           [4]byte
	Blend       *blendState
	WriteMask   uint64
}

type blendState struct {
	Color blendComponent
	Alpha blendComponent
}

type blendComponent struct {
	Operation uint32
	SrcFactor uint32
	DstFactor uint32
}

type bindGroupLayoutDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
	EntryCount  uintptr
	Entries     *bindGroupLayoutEntry
}

// bindGroupLayoutEntry holds a layout of each kind of binding; the one that is
// not left zero is the kind of the entry.
type bindGroupLayoutEntry struct {
	NextInChain      *chainedStruct
	Binding          uint32
	_                [4]byte
	Visibility       uint64
	BindingArraySize uint32
	_                [4]byte
	Buffer           bufferBindingLayout
	Sampler          samplerBindingLayout
	Texture          textureBindingLayout
	StorageTexture   storageTextureBindingLayout
}

type bufferBindingLayout struct {
	NextInChain      *chainedStruct
	Type             uint32
	HasDynamicOffset uint32
	MinBindingSize   uint64
}

type samplerBindingLayout struct {
	NextInChain *chainedStruct
	Type        uint32
	_           [4]byte
}

type textureBindingLayout struct {
	NextInChain   *chainedStruct
	SampleType    uint32
	ViewDimension uint32
	Multisampled  uint32
	_             [4]byte
}

type storageTextureBindingLayout struct {
	NextInChain   *chainedStruct
	Access        uint32
	Format        TextureFormat
	ViewDimension uint32
	_             [4]byte
}

type pipelineLayoutDescriptor struct {
	NextInChain          *chainedStruct
	Label                stringView
	BindGroupLayoutCount uintptr
	BindGroupLayouts     *BindGroupLayout
	ImmediateSize        uint32
	_                    [4]byte
}

type bindGroupDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
	Layout      BindGroupLayout
	EntryCount  uintptr
	Entries     *bindGroupEntry
}

type bindGroupEntry struct {
	NextInChain *chainedStruct
	Binding     uint32
	_           [4]byte
	Buffer      Buffer
	Offset      uint64
	Size        uint64
	Sampler     uintptr
	TextureView TextureView
}

type surfaceDescriptor struct {
	NextInChain *chainedStruct
	Label       stringView
}

// The C pointers a surface is made from, Display and Layer, are not Go's and are
// never read here, so they stay uintptr, as handles do.
type surfaceSourceXlibWindow struct {
	Chain   chainedStruct
	Display uintptr
	Window  uint64
}

type surfaceSourceMetalLayer struct {
	Chain chainedStruct
	Layer uintptr
}

// surfaceCapabilities holds arrays that wgpu-native allocates and
// wgpuSurfaceCapabilitiesFreeMembers frees.
type surfaceCapabilities struct {
	NextInChain      *chainedStruct
	Usages           TextureUsage
	FormatCount      uintptr
	Formats          unsafe.Pointer
	PresentModeCount uintptr
	PresentModes     unsafe.Pointer
	AlphaModeCount   uintptr
	AlphaModes       unsafe.Pointer
}

type surfaceConfiguration struct {
	NextInChain     *chainedStruct
	Device          Device
	Format          TextureFormat
	_               [4]byte
	Usage           TextureUsage
	Width           uint32
	Height          uint32
	ViewFormatCount uintptr
	ViewFormats     *TextureFormat
	AlphaMode       CompositeAlphaMode
	PresentMode     uint32
}

type surfaceTexture struct {
	NextInChain *chainedStruct
	Texture     Texture
	Status      surfaceStatus
	_           [4]byte
}

type textureViewDescriptor struct {
	NextInChain     *chainedStruct
	Label           stringView
	Format          TextureFormat
	Dimension       uint32
	BaseMipLevel    uint32
	MipLevelCount   uint32
	BaseArrayLayer  uint32
	ArrayLayerCount uint32
	Aspect          uint32
	_               [4]byte
	Usage           TextureUsage
}
