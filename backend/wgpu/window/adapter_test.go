package wgpuwindow

import (
	"fmt"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
)

func TestAdapterOfConvertsWhatWgpuNativeTold(t *testing.T) {
	tests := []struct {
		name string
		info webgpu.AdapterInfo
		want Adapter
		text string
	}{
		{"vulkan integrated", webgpu.AdapterInfo{Device: "Intel Iris", Backend: webgpu.BackendTypeVulkan, Type: webgpu.AdapterTypeIntegratedGPU},
			Adapter{"Intel Iris", BackendVulkan, AdapterTypeIntegratedGPU}, "Intel Iris, Vulkan, integrated GPU"},
		{"metal discrete", webgpu.AdapterInfo{Device: "Apple M2", Backend: webgpu.BackendTypeMetal, Type: webgpu.AdapterTypeDiscreteGPU},
			Adapter{"Apple M2", BackendMetal, AdapterTypeDiscreteGPU}, "Apple M2, Metal, discrete GPU"},
		{"software", webgpu.AdapterInfo{Device: "llvmpipe", Backend: webgpu.BackendTypeVulkan, Type: webgpu.AdapterTypeCPU},
			Adapter{"llvmpipe", BackendVulkan, AdapterTypeCPU}, "llvmpipe, Vulkan, CPU"},
		{"no device name takes the description", webgpu.AdapterInfo{Description: "Some GPU", Type: webgpu.AdapterTypeUnknown},
			Adapter{"Some GPU", BackendUnknown, AdapterTypeUnknown}, "Some GPU, unknown, unknown"},
		{"unlisted values are unknown", webgpu.AdapterInfo{Device: "x", Backend: 99, Type: 99},
			Adapter{"x", BackendUnknown, AdapterTypeUnknown}, "x, unknown, unknown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := adapterOf(test.info)
			if got != test.want {
				t.Fatalf("adapterOf = %+v, want %+v", got, test.want)
			}
			if text := fmt.Sprintf("%s, %s, %s", got.Name, got.Backend, got.Type); text != test.text {
				t.Errorf("text %q, want %q", text, test.text)
			}
		})
	}
}

func TestGraphicsOfNamesTheLibraryByTheAPIOfTheAdapter(t *testing.T) {
	tests := []struct {
		name string
		info webgpu.AdapterInfo
		want string
	}{
		{"vulkan", webgpu.AdapterInfo{Device: "llvmpipe", Backend: webgpu.BackendTypeVulkan}, "Vulkan"},
		{"metal", webgpu.AdapterInfo{Device: "Apple M2", Backend: webgpu.BackendTypeMetal}, "Metal"},
		{"an API not listed", webgpu.AdapterInfo{Device: "x", Backend: 99}, "unknown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			asked := render.Graphics{Renderer: "wgpu", RendererVersion: "v29.0.1.1", FPS: 60}

			got := graphicsOf(asked, test.info)

			asked.Library = test.want
			if got != asked {
				t.Errorf("graphicsOf = %+v, want %+v: only the library is named", got, asked)
			}
		})
	}
}
