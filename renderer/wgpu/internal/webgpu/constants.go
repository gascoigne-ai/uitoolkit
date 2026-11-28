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
	TextureUsageRenderAttachment TextureUsage = 1 << 4
)

// BufferUsage is a set of the ways a buffer is used.
type BufferUsage uint64

// The buffer usages.
const (
	BufferUsageMapRead BufferUsage = 1 << 0
	BufferUsageCopyDst BufferUsage = 1 << 3
)

// TextureFormat is the pixel format of a texture.
type TextureFormat uint32

// TextureFormatRGBA8Unorm is four bytes a pixel, red first.
const TextureFormatRGBA8Unorm TextureFormat = 22

const (
	callbackModeAllowProcessEvents uint32 = 2
	featureLevelCore               uint32 = 2
	sTypeInstanceExtras            uint32 = 0x00030004
	textureDimension2D             uint32 = 2
	textureAspectAll               uint32 = 1
	loadOpClear                    uint32 = 2
	storeOpStore                   uint32 = 1
	depthSliceUndefined            uint32 = 1<<32 - 1
	mapModeRead                    uint64 = 1

	statusSuccess         uint32 = 1
	requestAdapterSuccess uint32 = 1
	requestDeviceSuccess  uint32 = 1
	mapAsyncSuccess       uint32 = 1
	queueWorkDoneSuccess  uint32 = 1
	errorTypeValidation   uint32 = 2
)
