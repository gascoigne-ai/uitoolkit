package wgpuwindow

import "github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"

// Adapter is the GPU a window draws with.
type Adapter struct {
	Name    string
	Backend Backend
	Type    AdapterType
}

// Backend is the graphics API of an Adapter.
type Backend uint8

// The graphics APIs wgpu-native reports by name here.
const (
	BackendUnknown Backend = iota
	BackendVulkan
	BackendMetal
)

// String is the name of the API.
func (backend Backend) String() string { return backendNames[backend] }

var backendNames = [...]string{BackendUnknown: "unknown", BackendVulkan: "Vulkan", BackendMetal: "Metal"}

// AdapterType is the kind of hardware behind an Adapter.
type AdapterType uint8

// The kinds of hardware.
const (
	AdapterTypeUnknown AdapterType = iota
	AdapterTypeDiscreteGPU
	AdapterTypeIntegratedGPU
	AdapterTypeCPU
)

// String is the name of the kind.
func (kind AdapterType) String() string { return adapterTypeNames[kind] }

var adapterTypeNames = [...]string{
	AdapterTypeUnknown: "unknown", AdapterTypeDiscreteGPU: "discrete GPU",
	AdapterTypeIntegratedGPU: "integrated GPU", AdapterTypeCPU: "CPU",
}

// backendOf and typeOf convert the types of the internal package once, so that
// they do not leak into the API. A value not listed is unknown.
var backendOf = map[webgpu.BackendType]Backend{
	webgpu.BackendTypeVulkan: BackendVulkan, webgpu.BackendTypeMetal: BackendMetal,
}

var typeOf = map[webgpu.AdapterType]AdapterType{
	webgpu.AdapterTypeDiscreteGPU: AdapterTypeDiscreteGPU, webgpu.AdapterTypeIntegratedGPU: AdapterTypeIntegratedGPU,
	webgpu.AdapterTypeCPU: AdapterTypeCPU,
}

// adapterOf is what wgpu-native told of an adapter; the name is the device's,
// or the description when there is none.
func adapterOf(info webgpu.AdapterInfo) Adapter {
	name := info.Device
	if name == "" {
		name = info.Description
	}
	return Adapter{Name: name, Backend: backendOf[info.Backend], Type: typeOf[info.Type]}
}
