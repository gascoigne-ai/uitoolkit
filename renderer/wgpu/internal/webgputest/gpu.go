//go:build (darwin || linux) && (amd64 || arm64)

package webgputest

import (
	"context"
	"os"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// GPU is an open device of the loaded library.
type GPU struct {
	Library *webgpu.Library
	Device  webgpu.Device
	Queue   webgpu.Queue
	Info    webgpu.AdapterInfo
}

// Open loads the library and makes a device: on Vulkan with the software
// adapter, on macOS on Metal with the software adapter or, where there is
// none, the default one. Without a library the test is skipped, unless
// RequiredVariable is 1. Everything is released when the test ends.
func Open(t testing.TB) GPU {
	t.Helper()
	required := os.Getenv(RequiredVariable) == "1"
	library, err := webgpu.Load(os.Getenv(LibraryVariable))
	if err != nil {
		if required {
			t.Fatalf("%s=1: %v", RequiredVariable, err)
		}
		t.Skipf("no wgpu-native (run make wgpu-native): %v", err)
	}
	if required {
		assertBuiltWithoutCgo(t)
	}
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()

	backends := webgpu.InstanceBackendVulkan
	if runtime.GOOS == "darwin" {
		backends = webgpu.InstanceBackendMetal
	}
	instance, err := library.CreateInstance(backends)
	if err != nil {
		t.Fatalf("create instance: %v", err)
	}
	t.Cleanup(func() { library.ReleaseInstance(instance) })

	adapter, info, err := library.RequestAdapter(ctx, instance, webgpu.AdapterOptions{ForceFallback: true})
	if err != nil && runtime.GOOS == "darwin" {
		adapter, info, err = library.RequestAdapter(ctx, instance, webgpu.AdapterOptions{})
	}
	if err != nil {
		t.Fatalf("request adapter: %v", err)
	}
	t.Cleanup(func() { library.ReleaseAdapter(adapter) })
	if required && runtime.GOOS == "linux" && info.Type != webgpu.AdapterTypeCPU {
		t.Fatalf("%s=1: adapter %+v is not a software adapter", RequiredVariable, info)
	}

	device, queue, err := library.RequestDevice(ctx, instance, adapter, webgpu.DeviceOptions{Label: "test"})
	if err != nil {
		t.Fatalf("request device: %v", err)
	}
	t.Cleanup(func() {
		library.ReleaseQueue(queue)
		library.ReleaseDevice(device)
	})
	return GPU{Library: library, Device: device, Queue: queue, Info: info}
}

// assertBuiltWithoutCgo fails when the test binary used cgo: what the native
// tests prove is that none is needed.
func assertBuiltWithoutCgo(t testing.TB) {
	t.Helper()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("the test binary has no build info")
	}
	for _, setting := range info.Settings {
		if setting.Key == "CGO_ENABLED" {
			if setting.Value != "0" {
				t.Fatalf("%s=1 but the test binary was built with CGO_ENABLED=%s", RequiredVariable, setting.Value)
			}
			return
		}
	}
	t.Fatal("the build info does not say whether cgo was used")
}
