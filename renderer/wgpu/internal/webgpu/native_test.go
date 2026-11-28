//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"context"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

const (
	// libraryVariable names the shared library the tests load; empty means the
	// platform's search path.
	libraryVariable = "UITOOLKIT_WGPU_LIB"
	// requiredVariable set to 1 turns a missing library from a skip into a
	// failure. The Makefile sets both whenever the pinned library was fetched,
	// so a machine that ran make wgpu-native cannot skip these tests.
	requiredVariable = "UITOOLKIT_WGPU_REQUIRED"
)

func required() bool { return os.Getenv(requiredVariable) == "1" }

// openTestLibrary loads the library under test, or skips the test where there is
// none and none is required.
func openTestLibrary(t *testing.T) *Library {
	t.Helper()
	library, err := Load(os.Getenv(libraryVariable))
	if err != nil {
		if required() {
			t.Fatalf("%s=1: %v", requiredVariable, err)
		}
		t.Skipf("no wgpu-native (run make wgpu-native): %v", err)
	}
	if required() {
		assertBuiltWithoutCgo(t)
	}
	return library
}

// assertBuiltWithoutCgo fails when the test binary used cgo: what these tests
// prove is that none is needed.
func assertBuiltWithoutCgo(t *testing.T) {
	t.Helper()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("the test binary has no build info")
	}
	for _, setting := range info.Settings {
		if setting.Key == "CGO_ENABLED" {
			if setting.Value != "0" {
				t.Fatalf("%s=1 but the test binary was built with CGO_ENABLED=%s", requiredVariable, setting.Value)
			}
			return
		}
	}
	t.Fatal("the build info does not say whether cgo was used")
}

// testTimeout bounds every wait on the GPU. It is long because the software
// driver under emulation is slow; reaching it fails the test.
const testTimeout = 2 * time.Minute

func testContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), testTimeout)
	t.Cleanup(cancel)
	return ctx
}

// testInstance makes an instance for the backend the tests run on: Vulkan on
// Linux, where the software driver is, and Metal on macOS.
func testInstance(t *testing.T, library *Library) Instance {
	t.Helper()
	backends := InstanceBackendVulkan
	if runtime.GOOS == "darwin" {
		backends = InstanceBackendMetal
	}
	instance, err := library.CreateInstance(backends)
	if err != nil {
		t.Fatalf("create instance: %v", err)
	}
	t.Cleanup(func() { library.ReleaseInstance(instance) })
	return instance
}

// testAdapter asks for the software adapter. macOS may have none; the default
// adapter then does.
func testAdapter(t *testing.T, library *Library, instance Instance) (Adapter, AdapterInfo) {
	t.Helper()
	adapter, info, err := library.RequestAdapter(testContext(t), instance, AdapterOptions{ForceFallback: true})
	if err != nil && runtime.GOOS == "darwin" {
		t.Logf("no fallback adapter (%v); using the default one", err)
		adapter, info, err = library.RequestAdapter(testContext(t), instance, AdapterOptions{})
	}
	if err != nil {
		t.Fatalf("request adapter: %v", err)
	}
	t.Cleanup(func() { library.ReleaseAdapter(adapter) })
	if required() && runtime.GOOS == "linux" && info.Type != AdapterTypeCPU {
		t.Fatalf("%s=1: adapter %+v is not a software adapter", requiredVariable, info)
	}
	return adapter, info
}

type testGPU struct {
	library  *Library
	instance Instance
	adapter  Adapter
	info     AdapterInfo
	device   Device
	queue    Queue
}

func openTestDevice(t *testing.T, options DeviceOptions) testGPU {
	t.Helper()
	gpu := testGPU{library: openTestLibrary(t)}
	gpu.instance = testInstance(t, gpu.library)
	gpu.adapter, gpu.info = testAdapter(t, gpu.library, gpu.instance)
	device, queue, err := gpu.library.RequestDevice(testContext(t), gpu.instance, gpu.adapter, options)
	if err != nil {
		t.Fatalf("request device: %v", err)
	}
	gpu.device, gpu.queue = device, queue
	t.Cleanup(func() {
		gpu.library.ReleaseQueue(queue)
		gpu.library.ReleaseDevice(device)
	})
	return gpu
}

func (gpu testGPU) expectNoErrors(t *testing.T) {
	t.Helper()
	for _, err := range gpu.library.DeviceErrors(gpu.device) {
		t.Errorf("device error: %v", err)
	}
}

const (
	clearSide = 4
	// rowBytes is the row alignment WebGPU asks of a copy into a buffer.
	rowBytes = 256
)

// clearAndReadBack clears a small texture, copies it into a buffer and checks
// every pixel.
func (gpu testGPU) clearAndReadBack(t *testing.T) {
	t.Helper()
	library := gpu.library
	texture, err := library.CreateTexture(gpu.device, TextureOptions{
		Label: "cleared", Width: clearSide, Height: clearSide,
		Format: TextureFormatRGBA8Unorm, Usage: TextureUsageRenderAttachment | TextureUsageCopySrc,
	})
	if err != nil {
		t.Fatalf("create texture: %v", err)
	}
	defer library.ReleaseTexture(texture)
	view, err := library.CreateView(texture)
	if err != nil {
		t.Fatalf("create view: %v", err)
	}
	defer library.ReleaseTextureView(view)
	buffer, err := library.CreateBuffer(gpu.device, BufferOptions{
		Label: "read back", Size: rowBytes * clearSide, Usage: BufferUsageMapRead | BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatalf("create buffer: %v", err)
	}
	defer library.ReleaseBuffer(buffer)
	encoder, err := library.CreateCommandEncoder(gpu.device)
	if err != nil {
		t.Fatalf("create command encoder: %v", err)
	}
	defer library.ReleaseCommandEncoder(encoder)
	pass, err := library.BeginRenderPass(encoder, RenderPassOptions{
		Label: "clear", Target: view, Clear: Color{R: 0.2, G: 0.4, B: 0.6, A: 1},
	})
	if err != nil {
		t.Fatalf("begin render pass: %v", err)
	}
	library.SetViewport(pass, 0, 0, clearSide, clearSide, 0, 1)
	library.EndPass(pass)
	library.ReleaseRenderPassEncoder(pass)
	library.CopyTextureToBuffer(encoder, texture, buffer, CopyRegion{Width: clearSide, Height: clearSide, BytesPerRow: rowBytes})
	commands, err := library.Finish(encoder)
	if err != nil {
		t.Fatalf("finish: %v", err)
	}
	defer library.ReleaseCommandBuffer(commands)
	gpu.expectNoErrors(t)
	if t.Failed() {
		t.FailNow() // submitting what failed to encode aborts the process
	}
	library.Submit(gpu.queue, commands)

	pixels, err := library.MapRead(testContext(t), gpu.device, buffer, 0, rowBytes*clearSide)

	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if len(pixels) != rowBytes*clearSide {
		t.Fatalf("read %d bytes, want %d", len(pixels), rowBytes*clearSide)
	}
	for y := range clearSide {
		for x := range clearSide {
			at := y*rowBytes + x*4
			if got, want := [4]byte(pixels[at:at+4]), [4]byte{51, 102, 153, 255}; got != want {
				t.Fatalf("pixel %d,%d = %v, want %v", x, y, got, want)
			}
		}
	}
	gpu.expectNoErrors(t)
}
