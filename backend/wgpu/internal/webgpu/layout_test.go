//go:build amd64 || arm64

package webgpu

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// layoutPath is the table `make wgpu-layout` writes from the pinned headers.
const layoutPath = "testdata/layout.txt"

// mirrors maps each struct and type of the table to its Go type.
var mirrors = map[string]reflect.Type{
	"WGPUBool":                        reflect.TypeFor[uint32](),
	"WGPUFlags":                       reflect.TypeFor[uint64](),
	"WGPUFuture":                      reflect.TypeFor[uint64](),
	"WGPUInstance":                    reflect.TypeFor[Instance](),
	"WGPUAdapter":                     reflect.TypeFor[Adapter](),
	"WGPUDevice":                      reflect.TypeFor[Device](),
	"WGPUQueue":                       reflect.TypeFor[Queue](),
	"WGPUTexture":                     reflect.TypeFor[Texture](),
	"WGPUTextureView":                 reflect.TypeFor[TextureView](),
	"WGPUBuffer":                      reflect.TypeFor[Buffer](),
	"WGPUCommandEncoder":              reflect.TypeFor[CommandEncoder](),
	"WGPUCommandBuffer":               reflect.TypeFor[CommandBuffer](),
	"WGPURenderPassEncoder":           reflect.TypeFor[RenderPassEncoder](),
	"WGPUSurface":                     reflect.TypeFor[Surface](),
	"WGPUShaderModule":                reflect.TypeFor[ShaderModule](),
	"WGPURenderPipeline":              reflect.TypeFor[RenderPipeline](),
	"WGPUBindGroup":                   reflect.TypeFor[BindGroup](),
	"WGPUBindGroupLayout":             reflect.TypeFor[BindGroupLayout](),
	"WGPUPipelineLayout":              reflect.TypeFor[PipelineLayout](),
	"WGPUBindGroupLayoutDescriptor":   reflect.TypeFor[bindGroupLayoutDescriptor](),
	"WGPUBindGroupLayoutEntry":        reflect.TypeFor[bindGroupLayoutEntry](),
	"WGPUBufferBindingLayout":         reflect.TypeFor[bufferBindingLayout](),
	"WGPUSamplerBindingLayout":        reflect.TypeFor[samplerBindingLayout](),
	"WGPUTextureBindingLayout":        reflect.TypeFor[textureBindingLayout](),
	"WGPUStorageTextureBindingLayout": reflect.TypeFor[storageTextureBindingLayout](),
	"WGPUPipelineLayoutDescriptor":    reflect.TypeFor[pipelineLayoutDescriptor](),
	"WGPUBindGroupDescriptor":         reflect.TypeFor[bindGroupDescriptor](),
	"WGPUBindGroupEntry":              reflect.TypeFor[bindGroupEntry](),
	"WGPUShaderModuleDescriptor":      reflect.TypeFor[shaderModuleDescriptor](),
	"WGPUShaderSourceWGSL":            reflect.TypeFor[shaderSourceWGSL](),
	"WGPURenderPipelineDescriptor":    reflect.TypeFor[renderPipelineDescriptor](),
	"WGPUVertexState":                 reflect.TypeFor[vertexState](),
	"WGPUVertexBufferLayout":          reflect.TypeFor[vertexBufferLayout](),
	"WGPUVertexAttribute":             reflect.TypeFor[vertexAttribute](),
	"WGPUPrimitiveState":              reflect.TypeFor[primitiveState](),
	"WGPUMultisampleState":            reflect.TypeFor[multisampleState](),
	"WGPUDepthStencilState":           reflect.TypeFor[depthStencilState](),
	"WGPUStencilFaceState":            reflect.TypeFor[stencilFaceState](),
	"WGPUFragmentState":               reflect.TypeFor[fragmentState](),
	"WGPUColorTargetState":            reflect.TypeFor[colorTargetState](),
	"WGPUBlendState":                  reflect.TypeFor[blendState](),
	"WGPUBlendComponent":              reflect.TypeFor[blendComponent](),
	"WGPUSurfaceDescriptor":           reflect.TypeFor[surfaceDescriptor](),
	"WGPUSurfaceSourceXlibWindow":     reflect.TypeFor[surfaceSourceXlibWindow](),
	"WGPUSurfaceSourceMetalLayer":     reflect.TypeFor[surfaceSourceMetalLayer](),
	"WGPUSurfaceCapabilities":         reflect.TypeFor[surfaceCapabilities](),
	"WGPUSurfaceConfiguration":        reflect.TypeFor[surfaceConfiguration](),
	"WGPUSurfaceTexture":              reflect.TypeFor[surfaceTexture](),
	"WGPUTextureViewDescriptor":       reflect.TypeFor[textureViewDescriptor](),
	"WGPUStringView":                  reflect.TypeFor[stringView](),
	"WGPUChainedStruct":               reflect.TypeFor[chainedStruct](),
	"WGPUNativeDisplayHandle":         reflect.TypeFor[nativeDisplayHandle](),
	"WGPUInstanceExtras":              reflect.TypeFor[instanceExtras](),
	"WGPUInstanceDescriptor":          reflect.TypeFor[instanceDescriptor](),
	"WGPURequestAdapterOptions":       reflect.TypeFor[requestAdapterOptions](),
	"WGPURequestAdapterCallbackInfo":  reflect.TypeFor[callbackInfo](),
	"WGPURequestDeviceCallbackInfo":   reflect.TypeFor[callbackInfo](),
	"WGPUDeviceLostCallbackInfo":      reflect.TypeFor[callbackInfo](),
	"WGPUBufferMapCallbackInfo":       reflect.TypeFor[callbackInfo](),
	"WGPUQueueWorkDoneCallbackInfo":   reflect.TypeFor[callbackInfo](),
	"WGPUPopErrorScopeCallbackInfo":   reflect.TypeFor[callbackInfo](),
	"WGPUUncapturedErrorCallbackInfo": reflect.TypeFor[uncapturedErrorCallbackInfo](),
	"WGPUQueueDescriptor":             reflect.TypeFor[queueDescriptor](),
	"WGPUDeviceDescriptor":            reflect.TypeFor[deviceDescriptor](),
	"WGPUAdapterInfo":                 reflect.TypeFor[adapterInfo](),
	"WGPUExtent3D":                    reflect.TypeFor[extent3D](),
	"WGPUOrigin3D":                    reflect.TypeFor[origin3D](),
	"WGPUColor":                       reflect.TypeFor[Color](),
	"WGPUTextureDescriptor":           reflect.TypeFor[textureDescriptor](),
	"WGPUBufferDescriptor":            reflect.TypeFor[bufferDescriptor](),
	"WGPURenderPassColorAttachment":   reflect.TypeFor[renderPassColorAttachment](),
	"WGPURenderPassDescriptor":        reflect.TypeFor[renderPassDescriptor](),
	"WGPUTexelCopyBufferLayout":       reflect.TypeFor[texelCopyBufferLayout](),
	"WGPUTexelCopyBufferInfo":         reflect.TypeFor[texelCopyBufferInfo](),
	"WGPUTexelCopyTextureInfo":        reflect.TypeFor[texelCopyTextureInfo](),
}

// constants maps each constant of the table to its Go value.
var constants = map[string]uint64{
	"WGPUShaderStage_Fragment":                             uint64(shaderStageFragment),
	"WGPUTextureFormat_R8Unorm":                            uint64(TextureFormatR8Unorm),
	"WGPUTextureSampleType_Float":                          uint64(textureSampleTypeFloat),
	"WGPUTextureUsage_CopyDst":                             uint64(TextureUsageCopyDst),
	"WGPUTextureUsage_TextureBinding":                      uint64(TextureUsageTextureBinding),
	"WGPUTextureViewDimension_2D":                          uint64(textureViewDimension2D),
	"WGPUSurfaceGetCurrentTextureStatus_SuccessOptimal":    uint64(surfaceSuccessOptimal),
	"WGPUSurfaceGetCurrentTextureStatus_SuccessSuboptimal": uint64(surfaceSuccessSuboptimal),
	"WGPUSurfaceGetCurrentTextureStatus_Timeout":           uint64(surfaceTimeout),
	"WGPUSurfaceGetCurrentTextureStatus_Outdated":          uint64(surfaceOutdated),
	"WGPUSurfaceGetCurrentTextureStatus_Lost":              uint64(surfaceLost),
	"WGPUSurfaceGetCurrentTextureStatus_Error":             uint64(surfaceError),
	"WGPUSurfaceGetCurrentTextureStatus_Occluded":          uint64(surfaceOccluded),
	"WGPU_DEPTH_SLICE_UNDEFINED":                           uint64(depthSliceUndefined),
	"WGPUAdapterType_CPU":                                  uint64(AdapterTypeCPU),
	"WGPUAdapterType_DiscreteGPU":                          uint64(AdapterTypeDiscreteGPU),
	"WGPUAdapterType_IntegratedGPU":                        uint64(AdapterTypeIntegratedGPU),
	"WGPUAdapterType_Unknown":                              uint64(AdapterTypeUnknown),
	"WGPUBackendType_Metal":                                uint64(BackendTypeMetal),
	"WGPUBackendType_Undefined":                            uint64(BackendTypeUndefined),
	"WGPUBackendType_Vulkan":                               uint64(BackendTypeVulkan),
	"WGPUBufferUsage_CopyDst":                              uint64(BufferUsageCopyDst),
	"WGPUBufferUsage_MapRead":                              uint64(BufferUsageMapRead),
	"WGPUCallbackMode_AllowProcessEvents":                  uint64(callbackModeAllowProcessEvents),
	"WGPUErrorType_Validation":                             uint64(errorTypeValidation),
	"WGPUErrorType_NoError":                                uint64(errorTypeNone),
	"WGPUErrorFilter_Validation":                           uint64(errorFilterValidation),
	"WGPUErrorFilter_OutOfMemory":                          uint64(errorFilterOutOfMemory),
	"WGPUPopErrorScopeStatus_Success":                      uint64(popErrorScopeSuccess),
	"WGPUFeatureLevel_Core":                                uint64(featureLevelCore),
	"WGPUInstanceBackend_All":                              uint64(InstanceBackendAll),
	"WGPUInstanceBackend_Metal":                            uint64(InstanceBackendMetal),
	"WGPUInstanceBackend_Vulkan":                           uint64(InstanceBackendVulkan),
	"WGPULoadOp_Clear":                                     uint64(loadOpClear),
	"WGPUMapAsyncStatus_Success":                           uint64(mapAsyncSuccess),
	"WGPUMapMode_Read":                                     uint64(mapModeRead),
	"WGPUQueueWorkDoneStatus_Success":                      uint64(queueWorkDoneSuccess),
	"WGPURequestAdapterStatus_Success":                     uint64(requestAdapterSuccess),
	"WGPURequestDeviceStatus_Success":                      uint64(requestDeviceSuccess),
	"WGPUSType_InstanceExtras":                             uint64(sTypeInstanceExtras),
	"WGPUStatus_Success":                                   uint64(statusSuccess),
	"WGPUStoreOp_Store":                                    uint64(storeOpStore),
	"WGPUTextureAspect_All":                                uint64(textureAspectAll),
	"WGPUTextureDimension_2D":                              uint64(textureDimension2D),
	"WGPUTextureFormat_RGBA8Unorm":                         uint64(TextureFormatRGBA8Unorm),
	"WGPUTextureUsage_CopySrc":                             uint64(TextureUsageCopySrc),
	"WGPUTextureUsage_RenderAttachment":                    uint64(TextureUsageRenderAttachment),
	"WGPUBlendFactor_One":                                  uint64(blendFactorOne),
	"WGPUBlendFactor_OneMinusSrcAlpha":                     uint64(blendFactorOneMinusSrcAlpha),
	"WGPUBlendOperation_Add":                               uint64(blendOperationAdd),
	"WGPUBufferUsage_Vertex":                               uint64(BufferUsageVertex),
	"WGPUColorWriteMask_All":                               uint64(colorWriteMaskAll),
	"WGPUCompareFunction_Always":                           uint64(compareFunctionAlways),
	"WGPUCullMode_None":                                    uint64(cullModeNone),
	"WGPUFrontFace_CCW":                                    uint64(frontFaceCCW),
	"WGPULoadOp_Load":                                      uint64(loadOpLoad),
	"WGPUOptionalBool_False":                               uint64(optionalBoolFalse),
	"WGPUPrimitiveTopology_TriangleList":                   uint64(primitiveTopologyTriangleList),
	"WGPUSType_ShaderSourceWGSL":                           uint64(sTypeShaderSourceWGSL),
	"WGPUTextureFormat_BGRA8Unorm":                         uint64(TextureFormatBGRA8Unorm),
	"WGPUTextureFormat_BGRA8UnormSrgb":                     uint64(TextureFormatBGRA8UnormSrgb),
	"WGPUTextureFormat_Depth24Plus":                        uint64(TextureFormatDepth24Plus),
	"WGPUTextureFormat_Depth32Float":                       uint64(TextureFormatDepth32Float),
	"WGPUTextureFormat_RGBA8UnormSrgb":                     uint64(TextureFormatRGBA8UnormSrgb),
	"WGPUVertexFormat_Float32x4":                           uint64(VertexFormatFloat32x4),
	"WGPUVertexFormat_Uint32":                              uint64(VertexFormatUint32),
	"WGPUVertexFormat_Unorm8x4":                            uint64(VertexFormatUnorm8x4),
	"WGPUVertexStepMode_Instance":                          uint64(vertexStepModeInstance),
	"WGPU_ARRAY_LAYER_COUNT_UNDEFINED":                     uint64(arrayLayerCountUndefined),
	"WGPU_MIP_LEVEL_COUNT_UNDEFINED":                       uint64(mipLevelCountUndefined),
	"WGPUCompositeAlphaMode_Auto":                          uint64(CompositeAlphaModeAuto),
	"WGPUCompositeAlphaMode_Opaque":                        uint64(CompositeAlphaModeOpaque),
	"WGPUPresentMode_Fifo":                                 uint64(presentModeFifo),
	"WGPUSType_SurfaceSourceMetalLayer":                    uint64(sTypeSurfaceSourceMetalLayer),
	"WGPUSType_SurfaceSourceXlibWindow":                    uint64(sTypeSurfaceSourceXlibWindow),
}

type extent struct{ size, align uintptr }

type member struct{ offset, size uintptr }

type layoutTable struct {
	version string
	types   map[string]extent
	structs map[string]extent
	fields  map[string]map[string]member
	values  map[string]uint64
}

func readLayout(t *testing.T) layoutTable {
	t.Helper()
	data, err := os.ReadFile(layoutPath)
	if err != nil {
		t.Fatal(err)
	}
	table := layoutTable{
		types:   map[string]extent{},
		structs: map[string]extent{},
		fields:  map[string]map[string]member{},
		values:  map[string]uint64{},
	}
	number := func(text string) uint64 {
		value, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			t.Fatalf("%s: %v", layoutPath, err)
		}
		return value
	}
	size := func(text string) uintptr { return uintptr(number(text)) }
	for line := range strings.Lines(string(data)) {
		words := strings.Fields(line)
		switch {
		case len(words) == 2 && words[0] == "version":
			table.version = words[1]
		case len(words) == 3 && words[0] == "enum":
			table.values[words[1]] = number(words[2])
		case len(words) == 4 && words[0] == "type":
			table.types[words[1]] = extent{size(words[2]), size(words[3])}
		case len(words) == 4 && words[0] == "struct":
			table.structs[words[1]] = extent{size(words[2]), size(words[3])}
		case len(words) == 5 && words[0] == "field":
			if table.fields[words[1]] == nil {
				table.fields[words[1]] = map[string]member{}
			}
			table.fields[words[1]][words[2]] = member{size(words[3]), size(words[4])}
		default:
			t.Fatalf("%s: unknown line %q", layoutPath, line)
		}
	}
	return table
}

// cName is the C spelling of a mirrored field: the Go name with a small first
// letter.
func cName(name string) string {
	runes := []rune(name)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func TestLayoutMatchesTheHeader(t *testing.T) {
	table := readLayout(t)
	all := map[string]extent{}
	for name, want := range table.types {
		all[name] = want
	}
	for name, want := range table.structs {
		all[name] = want
	}
	for name := range mirrors {
		if _, ok := all[name]; !ok {
			t.Errorf("the Go mirror of %s is not in the header table", name)
		}
	}
	for name, want := range all {
		mirror, ok := mirrors[name]
		if !ok {
			t.Errorf("%s in the header has no Go mirror", name)
			continue
		}
		if got := (extent{mirror.Size(), uintptr(mirror.Align())}); got != want {
			t.Errorf("%s: Go has size and align %v, the header %v", name, got, want)
		}
		if _, isStruct := table.structs[name]; isStruct {
			compareFields(t, name, mirror, table.fields[name])
		}
	}
}

func compareFields(t *testing.T, name string, mirror reflect.Type, want map[string]member) {
	t.Helper()
	got := map[string]member{}
	for i := range mirror.NumField() {
		field := mirror.Field(i)
		if field.Name != "_" {
			got[cName(field.Name)] = member{field.Offset, field.Type.Size()}
		}
	}
	for field := range got {
		if _, ok := want[field]; !ok {
			t.Errorf("%s.%s of Go is not in the header table", name, field)
		}
	}
	for field, expected := range want {
		if actual, ok := got[field]; !ok {
			t.Errorf("%s.%s in the header has no Go field", name, field)
		} else if actual != expected {
			t.Errorf("%s.%s: Go has offset and size %v, the header %v", name, field, actual, expected)
		}
	}
}

func TestConstantsMatchTheHeader(t *testing.T) {
	table := readLayout(t)
	for name := range constants {
		if _, ok := table.values[name]; !ok {
			t.Errorf("the Go constant for %s is not in the header table", name)
		}
	}
	for name, want := range table.values {
		if got, ok := constants[name]; !ok {
			t.Errorf("%s in the header has no Go constant", name)
		} else if got != want {
			t.Errorf("%s: Go has %d, the header %d", name, got, want)
		}
	}
}

func TestLayoutTableIsForThePinnedVersion(t *testing.T) {
	if table, pin := readLayout(t).version, pinnedVersion(t); table != pin {
		t.Errorf("%s is for %q, the pin is %q: run make wgpu-native wgpu-layout", layoutPath, table, pin)
	}
}
