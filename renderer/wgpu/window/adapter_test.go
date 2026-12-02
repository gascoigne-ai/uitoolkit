package wgpuwindow

import (
	"fmt"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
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

func TestWindowAdapterIsWhatThePresenterDescribes(t *testing.T) {
	test := newLoopTest()
	test.surface.adapter = Adapter{"llvmpipe", BackendVulkan, AdapterTypeCPU}

	if got := test.window.Adapter(); got != test.surface.adapter {
		t.Fatalf("Adapter = %+v, want %+v", got, test.surface.adapter)
	}
}

func TestReadGraphicsDescribesTheWindow(t *testing.T) {
	test := newLoopTest()
	test.surface.adapter = Adapter{"llvmpipe", BackendVulkan, AdapterTypeCPU}
	test.surface.version = "v29.0.1.1"

	got := test.window.ReadGraphics()

	if got.Renderer != "wgpu" || got.RendererVersion != "v29.0.1.1" || got.Library != "Vulkan" {
		t.Errorf("names %q %q %q", got.Renderer, got.RendererVersion, got.Library)
	}
	if !got.Vsync || got.TPS != ticksPerSecond || got.DeviceScale != 1 {
		t.Errorf("vsync %v tps %v scale %v", got.Vsync, got.TPS, got.DeviceScale)
	}
	if got.WindowW != 640 || got.WindowH != 480 {
		t.Errorf("window %d x %d, want 640 x 480", got.WindowW, got.WindowH)
	}
	if got.Monitor != "" || got.MonitorW != 0 || got.MonitorH != 0 || got.GPUImageBytes != 0 {
		t.Errorf("monitor and image memory are not known: %+v", got)
	}
}

func TestReadGraphicsMeasuresFramesPerSecondFromPresents(t *testing.T) {
	script := [][]event{mapped}
	for range 180 {
		script = append(script, nil)
	}
	test := newLoopTest(script...)
	test.run(t)

	got := test.window.ReadGraphics().FPS

	// The fake clock moves one tick, a sixtieth of a second, a turn, and each
	// turn presents.
	if got < 55 || got > 65 {
		t.Fatalf("FPS = %v, want about 60", got)
	}
}
