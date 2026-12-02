package host

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
)

func TestDescribeIsWhatThePresenterDescribes(t *testing.T) {
	test := newLoopTest()
	test.surface.adapter = webgpu.AdapterInfo{Device: "llvmpipe", Backend: webgpu.BackendTypeVulkan, Type: webgpu.AdapterTypeCPU}
	test.surface.version = "v29.0.1.1"

	info, version := test.window.Describe()

	if info != test.surface.adapter || version != test.surface.version {
		t.Fatalf("Describe = %+v, %q, want %+v, %q", info, version, test.surface.adapter, test.surface.version)
	}
}

func TestGraphicsDescribesTheWindow(t *testing.T) {
	test := newLoopTest()
	test.surface.version = "v29.0.1.1"

	got := test.window.Graphics()

	if got.Renderer != "wgpu" || got.RendererVersion != "v29.0.1.1" || got.Library != "" {
		t.Errorf("names %q %q, and the library %q, which the facade names", got.Renderer, got.RendererVersion, got.Library)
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

func TestGraphicsMeasuresFramesPerSecondFromPresents(t *testing.T) {
	script := [][]event{mapped}
	for range 180 {
		script = append(script, nil)
	}
	test := newLoopTest(script...)
	test.run(t)

	got := test.window.Graphics().FPS

	// The fake clock moves one tick, a sixtieth of a second, a turn, and each
	// turn presents.
	if got < 55 || got > 65 {
		t.Fatalf("FPS = %v, want about 60", got)
	}
}
