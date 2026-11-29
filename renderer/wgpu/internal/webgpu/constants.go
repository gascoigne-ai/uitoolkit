package webgpu

// The constants below are copied from the headers of the pinned release;
// layout_test.go compares each with testdata/layout.txt. Enums are 32 bits and
// flags 64.

// InstanceBackend is a set of the graphics APIs an instance may use.
type InstanceBackend uint64

// The backends an instance may use.
const (
	InstanceBackendAll    InstanceBackend = 0
	InstanceBackendVulkan InstanceBackend = 1 << 0
	InstanceBackendMetal  InstanceBackend = 1 << 2
)

// BackendType is the graphics API of an adapter.
type BackendType uint32

// The backend types the package asks for or reports by name.
const (
	BackendTypeUndefined BackendType = 0
	BackendTypeMetal     BackendType = 5
	BackendTypeVulkan    BackendType = 6
)

// AdapterType is the kind of hardware behind an adapter.
type AdapterType uint32

// The adapter types.
const (
	AdapterTypeDiscreteGPU   AdapterType = 1
	AdapterTypeIntegratedGPU AdapterType = 2
	AdapterTypeCPU           AdapterType = 3
	AdapterTypeUnknown       AdapterType = 4
)

// TextureUsage is a set of the ways a texture is used.
type TextureUsage uint64

// The texture usages.
const (
	TextureUsageCopySrc          TextureUsage = 1 << 0
	TextureUsageCopyDst          TextureUsage = 1 << 1
	TextureUsageTextureBinding   TextureUsage = 1 << 2
	TextureUsageRenderAttachment TextureUsage = 1 << 4
)

// BufferUsage is a set of the ways a buffer is used.
type BufferUsage uint64

// The buffer usages.
const (
	BufferUsageMapRead BufferUsage = 1 << 0
	BufferUsageCopyDst BufferUsage = 1 << 3
	BufferUsageVertex  BufferUsage = 1 << 5
)

// TextureFormat is the pixel format of a texture.
type TextureFormat uint32

// The texture formats. The 8-bit color ones are four bytes a pixel.
const (
	// TextureFormatR8Unorm is one channel of one byte.
	TextureFormatR8Unorm TextureFormat = 1
	// TextureFormatRGBA8Unorm has red first.
	TextureFormatRGBA8Unorm     TextureFormat = 22
	TextureFormatRGBA8UnormSrgb TextureFormat = 23
	// TextureFormatBGRA8Unorm has blue first.
	TextureFormatBGRA8Unorm     TextureFormat = 27
	TextureFormatBGRA8UnormSrgb TextureFormat = 28
	TextureFormatDepth24Plus    TextureFormat = 46
	TextureFormatDepth32Float   TextureFormat = 48
)

// CompositeAlphaMode is how the window system blends a presented surface with
// what lies behind the window.
type CompositeAlphaMode uint32

// The alpha modes a window asks for. A surface may list others.
const (
	// CompositeAlphaModeAuto leaves the mode to wgpu-native.
	CompositeAlphaModeAuto CompositeAlphaMode = 0
	// CompositeAlphaModeOpaque ignores the alpha of the surface.
	CompositeAlphaModeOpaque CompositeAlphaMode = 1
)

// VertexFormat is the type of one attribute of a vertex buffer.
type VertexFormat uint32

// The vertex formats.
const (
	VertexFormatUnorm8x4  VertexFormat = 9
	VertexFormatFloat32x4 VertexFormat = 31
	VertexFormatUint32    VertexFormat = 32
)

const (
	callbackModeAllowProcessEvents uint32 = 2
	featureLevelCore               uint32 = 2
	sTypeInstanceExtras            uint32 = 0x00030004
	textureDimension2D             uint32 = 2
	textureAspectAll               uint32 = 1
	loadOpLoad                     uint32 = 1
	loadOpClear                    uint32 = 2
	sTypeShaderSourceWGSL          uint32 = 2
	sTypeSurfaceSourceMetalLayer   uint32 = 4
	sTypeSurfaceSourceXlibWindow   uint32 = 6
	presentModeFifo                uint32 = 1
	mipLevelCountUndefined         uint32 = 1<<32 - 1
	arrayLayerCountUndefined       uint32 = 1<<32 - 1
	vertexStepModeInstance         uint32 = 2
	primitiveTopologyTriangleList  uint32 = 4
	frontFaceCCW                   uint32 = 1
	cullModeNone                   uint32 = 1
	blendFactorOne                 uint32 = 2
	blendFactorOneMinusSrcAlpha    uint32 = 6
	blendOperationAdd              uint32 = 1
	colorWriteMaskAll              uint64 = 15
	compareFunctionAlways          uint32 = 8
	optionalBoolFalse              uint32 = 0
	storeOpStore                   uint32 = 1
	depthSliceUndefined            uint32 = 1<<32 - 1
	shaderStageFragment            uint64 = 2
	textureSampleTypeFloat         uint32 = 2
	textureViewDimension2D         uint32 = 2
	mapModeRead                    uint64 = 1

	statusSuccess         uint32 = 1
	requestAdapterSuccess uint32 = 1
	requestDeviceSuccess  uint32 = 1
	mapAsyncSuccess       uint32 = 1
	queueWorkDoneSuccess  uint32 = 1
	errorTypeNone         uint32 = 1
	errorTypeValidation   uint32 = 2

	errorFilterValidation  uint32 = 1
	errorFilterOutOfMemory uint32 = 2
	popErrorScopeSuccess   uint32 = 1
)
