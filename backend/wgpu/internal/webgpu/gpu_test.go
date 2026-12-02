//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// observeDuringTest runs hook at the start of every C callback until the test ends. The
// tests of this package do not run in parallel.
func observeDuringTest(t *testing.T, hook func(callbackKind)) {
	observeCallbacks = hook
	t.Cleanup(func() { observeCallbacks = nil })
}

func TestDeviceOnTheSoftwareAdapter(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{Label: "test"})

	t.Logf("adapter: %+v", gpu.info)
	if gpu.info.Device == "" {
		t.Errorf("the adapter has no device name: %+v", gpu.info)
	}
	if want := map[string]BackendType{"darwin": BackendTypeMetal, "linux": BackendTypeVulkan}[runtime.GOOS]; gpu.info.Backend != want {
		t.Errorf("backend %d, want %d", gpu.info.Backend, want)
	}
	if gpu.device == 0 || gpu.queue == 0 {
		t.Errorf("device %#x, queue %#x", gpu.device, gpu.queue)
	}
	gpu.expectNoErrors(t)
}

func TestClearReadsBack(t *testing.T) {
	openTestDevice(t, DeviceOptions{}).clearAndReadBack(t)
}

// A clear ignores the viewport, so the six floats are checked through what
// wgpu-native says about a viewport it rejects: each case makes a good viewport
// bad, and the error must quote the values that were sent, each in its own
// place, so a dropped, shifted or swapped argument fails.
func TestSetViewportPassesItsSixFloats(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	tests := []struct {
		name     string
		viewport [6]float32
		want     []string // in the error message; none means no error
	}{
		{"a good viewport", [6]float32{1, 0, 3, 4, 0.25, 0.75}, nil},
		{"x", [6]float32{123456, 0, 3, 4, 0.25, 0.75}, []string{"Rect { x: 123456.0, y: 0.0, w: 3.0, h: 4.0 }"}},
		{"y", [6]float32{1, 234567, 3, 4, 0.25, 0.75}, []string{"Rect { x: 1.0, y: 234567.0, w: 3.0, h: 4.0 }"}},
		{"width", [6]float32{1, 0, -3.5, 4, 0.25, 0.75}, []string{"{ w: -3.5, h: 4 }"}},
		{"height", [6]float32{1, 0, 3, -4.5, 0.25, 0.75}, []string{"{ w: 3, h: -4.5 }"}},
		{"min depth", [6]float32{1, 0, 3, 4, -0.125, 0.75}, []string{"minDepth -0.125 and/or maxDepth 0.75 "}},
		{"max depth", [6]float32{1, 0, 3, 4, 0.25, 1.625}, []string{"minDepth 0.25 and/or maxDepth 1.625 "}},
		{"the depths in the wrong order", [6]float32{1, 0, 3, 4, 0.875, 0.375}, []string{"minDepth 0.875 and/or maxDepth 0.375 "}},
	}
	texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{
		Width: clearSide, Height: clearSide, Format: TextureFormatRGBA8Unorm, Usage: TextureUsageRenderAttachment,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseTexture(texture)
	view, err := gpu.library.CreateView(texture)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseTextureView(view)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoder, err := gpu.library.CreateCommandEncoder(gpu.device)
			if err != nil {
				t.Fatal(err)
			}
			defer gpu.library.ReleaseCommandEncoder(encoder)
			pass, err := gpu.library.BeginRenderPass(encoder, RenderPassOptions{Target: view})
			if err != nil {
				t.Fatal(err)
			}
			v := test.viewport
			gpu.library.SetViewport(pass, v[0], v[1], v[2], v[3], v[4], v[5])
			gpu.library.EndPass(pass)
			gpu.library.ReleaseRenderPassEncoder(pass)
			if commands, err := gpu.library.Finish(encoder); err == nil {
				gpu.library.ReleaseCommandBuffer(commands)
			}

			failures := gpu.library.DeviceErrors(gpu.device)

			if test.want == nil {
				if len(failures) != 0 {
					t.Fatalf("errors %v, want none", failures)
				}
				return
			}
			if len(failures) == 0 {
				t.Fatalf("viewport %v raised no error", v)
			}
			message := failures[0].Error()
			t.Log(message)
			for _, want := range test.want {
				if !strings.Contains(message, want) {
					t.Errorf("the error does not say %q: %s", want, message)
				}
			}
		})
	}
}

// purego has 2000 callback slots and frees none, so more asynchronous calls
// than that work only because each kind of callback takes one slot per process.
func TestMoreAsynchronousCallsThanCallbackSlots(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	ctx := testContext(t)
	dropped := workCalls.droppedCount()

	for i := range 2100 {
		if err := gpu.library.WaitSubmittedWork(ctx, gpu.device, gpu.queue); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}

	if got := workCalls.droppedCount(); got != dropped {
		t.Errorf("%d callbacks were dropped", got-dropped)
	}
	gpu.expectNoErrors(t)
}

// collect is what a callback does to prove that what C reads is pinned: it
// collects, then writes over whatever was freed.
func collect() {
	runtime.GC()
	garbage := make([][]byte, 256)
	for i := range garbage {
		garbage[i] = []byte(strings.Repeat("!", 16<<(i%8)))
	}
	runtime.KeepAlive(garbage)
	runtime.GC()
}

func TestPinnedDescriptorsSurviveCollectionInACallback(t *testing.T) {
	seen := map[callbackKind]int{}
	observeDuringTest(t, func(kind callbackKind) {
		seen[kind]++
		collect()
	})
	var reported []DeviceError
	const label = "a-label-the-error-message-quotes"
	gpu := openTestDevice(t, DeviceOptions{Label: "collected", OnError: func(err DeviceError) {
		collect()
		reported = append(reported, err)
	}})

	// A texture of no size is invalid, and wgpu-native says so from inside the
	// call, while its descriptor is in use.
	texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{
		Label: label, Format: TextureFormatRGBA8Unorm, Usage: TextureUsageCopySrc,
	})
	if err == nil {
		defer gpu.library.ReleaseTexture(texture)
	}
	if len(reported) != 1 || !strings.Contains(reported[0].Message, label) {
		t.Errorf("reported %v, want one error that names %q", reported, label)
	}
	gpu.library.DeviceErrors(gpu.device)
	gpu.clearAndReadBack(t)
	for _, kind := range []callbackKind{kindRequestAdapter, kindRequestDevice, kindDeviceError, kindBufferMap} {
		if seen[kind] == 0 {
			t.Errorf("no %s callback ran", kind)
		}
	}
}

func TestValidationErrorReachesGo(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})

	texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{
		Format: TextureFormatRGBA8Unorm, Usage: TextureUsageCopySrc,
	})
	if err == nil {
		defer gpu.library.ReleaseTexture(texture)
	}

	failures := gpu.library.DeviceErrors(gpu.device)
	if len(failures) != 1 {
		t.Fatalf("errors %v, want one", failures)
	}
	var failure DeviceError
	if !errors.As(failures[0], &failure) || failure.Lost || failure.Code != errorTypeValidation || failure.Message == "" {
		t.Errorf("error %#v, want a validation error with a message", failures[0])
	}
	t.Log(failures[0])
	if again := gpu.library.DeviceErrors(gpu.device); len(again) != 0 {
		t.Errorf("errors read twice: %v", again)
	}
}

func TestDeviceErrorsAreBounded(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	for range maxDeviceErrors + 5 {
		if texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{Format: TextureFormatRGBA8Unorm, Usage: TextureUsageCopySrc}); err == nil {
			gpu.library.ReleaseTexture(texture)
		}
	}

	failures := gpu.library.DeviceErrors(gpu.device)

	if len(failures) != maxDeviceErrors+1 {
		t.Fatalf("%d errors, want %d and a count of the rest", len(failures), maxDeviceErrors)
	}
	if last := failures[maxDeviceErrors].Error(); !strings.Contains(last, "5 more") {
		t.Errorf("last error %q, want a count of the 5 more", last)
	}
}

// The callbacks this package installs run on the thread that called into
// wgpu-native. The foreign thread spike shows another thread would work too;
// this records what the library does. The device-lost callback is not here:
// the pinned release was not seen to call it, not on release and not after
// wgpuDeviceDestroy and a poll.
func TestCallbacksFireOnTheCallingThread(t *testing.T) {
	self := threadID(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	caller := self()
	var elsewhere []callbackKind
	seen := map[callbackKind]bool{}
	observeDuringTest(t, func(kind callbackKind) {
		seen[kind] = true
		if self() != caller {
			elsewhere = append(elsewhere, kind)
		}
	})

	func() {
		gpu := openTestDevice(t, DeviceOptions{})
		if texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{Format: TextureFormatRGBA8Unorm, Usage: TextureUsageCopySrc}); err == nil {
			gpu.library.ReleaseTexture(texture)
		}
		gpu.library.DeviceErrors(gpu.device)
		gpu.clearAndReadBack(t)
		if err := gpu.library.WaitSubmittedWork(testContext(t), gpu.device, gpu.queue); err != nil {
			t.Fatal(err)
		}
	}()
	if len(elsewhere) != 0 {
		t.Errorf("callbacks on another thread: %v", elsewhere)
	}
	var kinds []string
	for kind := range seen {
		kinds = append(kinds, string(kind))
	}
	slices.Sort(kinds)
	t.Logf("seen on the calling thread: %v", kinds)
	for _, kind := range []callbackKind{kindRequestAdapter, kindRequestDevice, kindDeviceError, kindBufferMap, kindWorkDone} {
		if !seen[kind] {
			t.Errorf("no %s callback ran", kind)
		}
	}
}

// The pinned release was not seen to call the device-lost callback, so the test
// calls its C function itself, as wgpu-native would: five arguments, the string
// view by value.
func TestLostDeviceIsAnErrorOfTheDevice(t *testing.T) {
	openTestLibrary(t)
	var lost func(device uintptr, reason uint32, message stringView, userdata1, userdata2 uintptr)
	purego.RegisterFunc(&lost, callbackTrampolines().deviceLost)
	message := []byte("the driver went away")
	var handled []DeviceError
	log := events.open(func(failure DeviceError) { handled = append(handled, failure) })
	defer events.close(log)

	lost(0, 2, stringView{unsafe.Pointer(&message[0]), uintptr(len(message))}, uintptr(log), 0)

	want := DeviceError{Lost: true, Code: 2, Message: "the driver went away"}
	if recorded := events.drain(log); len(recorded) != 1 || recorded[0] != error(want) {
		t.Errorf("recorded %#v, want %#v", recorded, want)
	}
	if len(handled) != 1 || handled[0] != want {
		t.Errorf("OnError got %#v, want %#v", handled, want)
	}
}

func threadID(t *testing.T) func() uintptr {
	t.Helper()
	cLibrary := map[string]string{"darwin": "/usr/lib/libSystem.B.dylib", "linux": "libc.so.6"}[runtime.GOOS]
	handle, err := purego.Dlopen(cLibrary, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	var self func() uintptr
	purego.RegisterLibFunc(&self, handle, "pthread_self")
	return self
}

func TestPanicInACallbackIsTheErrorOfTheCall(t *testing.T) {
	library := openTestLibrary(t)
	instance := testInstance(t, library)
	observeDuringTest(t, func(callbackKind) { panic("boom in a callback") })

	_, _, err := library.RequestAdapter(testContext(t), instance, AdapterOptions{})

	if err == nil || !strings.Contains(err.Error(), "boom in a callback") {
		t.Errorf("error %v, want the panic", err)
	}
}

func TestAwaitEndsWithTheContext(t *testing.T) {
	library := openTestLibrary(t)
	instance := testInstance(t, library)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	_, err := library.await(ctx, instance, 0, make(chan callResult))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v, want the deadline", err)
	}
}

func TestAMapThatFailsIsAnError(t *testing.T) {
	tests := []struct {
		name         string
		usage        BufferUsage
		offset, size uint64
	}{
		{"a buffer that can not be read", BufferUsageCopyDst, 0, 16},
		{"past the end of the buffer", BufferUsageMapRead | BufferUsageCopyDst, 0, 4096},
		{"a size no buffer has", BufferUsageMapRead | BufferUsageCopyDst, 0, 1 << 63},
	}
	gpu := openTestDevice(t, DeviceOptions{})
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buffer, err := gpu.library.CreateBuffer(gpu.device, BufferOptions{Size: 16, Usage: test.usage})
			if err != nil {
				t.Fatal(err)
			}
			defer gpu.library.ReleaseBuffer(buffer)

			data, err := gpu.library.MapRead(testContext(t), gpu.device, buffer, test.offset, test.size)

			if err == nil {
				t.Errorf("read %d bytes, want an error", len(data))
			}
			// What the device says is about the map. An unmap of a buffer that
			// never was mapped once added an error of its own after each
			// failed map.
			for _, failure := range gpu.library.DeviceErrors(gpu.device) {
				if strings.Contains(failure.Error(), "wgpuBufferUnmap") {
					t.Errorf("an error the caller did not cause: %v", failure)
				}
			}
		})
	}
	// The device still works.
	gpu.clearAndReadBack(t)
}
