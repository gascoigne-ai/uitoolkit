//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// libraryPath is the file of the library under test, or skips where the tests
// were given none: a library found by its name has no path to copy.
func libraryPath(t *testing.T) string {
	t.Helper()
	path := os.Getenv(libraryVariable)
	if path == "" {
		if required() {
			t.Fatalf("%s=1 and %s is empty", requiredVariable, libraryVariable)
		}
		t.Skipf("%s is empty (run make wgpu-native)", libraryVariable)
	}
	return path
}

func TestLoadLoadedRefusesALibraryNotLoaded(t *testing.T) {
	openTestLibrary(t)
	data, err := os.ReadFile(libraryPath(t))
	if err != nil {
		t.Fatal(err)
	}
	// A copy is another file, which nothing has loaded.
	copied := filepath.Join(t.TempDir(), filepath.Base(libraryPath(t)))
	if err := os.WriteFile(copied, data, 0o700); err != nil {
		t.Fatal(err)
	}

	library, err := LoadLoaded(copied)

	if err == nil || !strings.Contains(err.Error(), "not loaded") {
		t.Fatalf("LoadLoaded of a copy = %v, %v; want an error saying it is not loaded", library, err)
	}
}

func TestLoadLoadedSaysWhenALibraryIsNotWgpuNative(t *testing.T) {
	// The C library, which every process has loaded.
	other := map[string]string{"darwin": "/usr/lib/libSystem.B.dylib", "linux": "libc.so.6"}[runtime.GOOS]

	library, err := LoadLoaded(other)

	if err == nil || !strings.Contains(err.Error(), "not wgpu-native") || !strings.Contains(err.Error(), "Dawn") {
		t.Fatalf("LoadLoaded(%q) = %v, %v; want an error saying not wgpu-native and Dawn", other, library, err)
	}
}

func TestOnlyThePinnedVersionIsAccepted(t *testing.T) {
	pin := pinnedVersion(t)
	tests := []struct {
		name, version string
		accepted      bool
	}{
		{"the pin", pin, true},
		{"another major", "v28.0.1.1", false},
		{"another minor", "v29.1.1.1", false},
		{"another patch", "v29.0.2.1", false},
		{"another build", "v29.0.1.2", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := checkVersion(test.version)

			if (err == nil) != test.accepted {
				t.Fatalf("checkVersion(%q) = %v, accepted should be %v", test.version, err, test.accepted)
			}
			if err != nil && (!strings.Contains(err.Error(), test.version) || !strings.Contains(err.Error(), pin)) {
				t.Errorf("%v does not name both versions", err)
			}
		})
	}
}

// foreignDevice is a device made with one Library and adopted by another, as an
// embedder's is.
func foreignDevice(t *testing.T) (host testGPU, renderer *Library) {
	t.Helper()
	host = openTestDevice(t, DeviceOptions{})
	renderer, err := LoadLoaded(os.Getenv(libraryVariable))
	if err != nil {
		t.Fatal(err)
	}
	renderer.Adopt(host.device)
	return host, renderer
}

func TestLoadLoadedSharesTheLoadedLibrary(t *testing.T) {
	host, renderer := foreignDevice(t)
	var texture Texture
	var made error

	err := renderer.Scoped(testContext(t), host.device, func() {
		texture, made = renderer.CreateTexture(host.device, TextureOptions{
			Width: 4, Height: 4, Format: TextureFormatRGBA8Unorm, Usage: TextureUsageTextureBinding,
		})
	})

	if err != nil || made != nil {
		t.Fatalf("a texture through the second library: %v, %v", made, err)
	}
	renderer.ReleaseTexture(texture)
	host.expectNoErrors(t)
}

func TestScopesCatchWhatAForeignDeviceRejects(t *testing.T) {
	host, renderer := foreignDevice(t)
	var texture Texture

	err := renderer.Scoped(testContext(t), host.device, func() {
		texture, _ = renderer.CreateTexture(host.device, TextureOptions{
			Label: "no width", Height: 4, Format: TextureFormatRGBA8Unorm, Usage: TextureUsageTextureBinding,
		})
	})

	if err == nil {
		t.Error("a texture of no width: no error")
	} else {
		t.Logf("the scope said: %v", err)
	}
	if texture != 0 {
		renderer.ReleaseTexture(texture)
	}
	host.expectNoErrors(t)
	if err := renderer.Scoped(testContext(t), host.device, func() {}); err != nil {
		t.Errorf("the next scope still has an error: %v", err)
	}
}

// writeAndSubmit has data in buffer once the GPU has done the submit.
func writeAndSubmit(t *testing.T, library *Library, device Device, queue Queue, buffer Buffer, data []byte) {
	t.Helper()
	library.WriteBuffer(queue, buffer, 0, data)
	encoder, err := library.CreateCommandEncoder(device)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandEncoder(encoder)
	commands, err := library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandBuffer(commands)
	library.Submit(queue, commands)
}

// Nothing but polls of the device drives the callback here: an adopted device
// has no instance.
func TestMapReadOnAnAdoptedDevice(t *testing.T) {
	host, renderer := foreignDevice(t)
	want := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	buffer, err := host.library.CreateBuffer(host.device, BufferOptions{Size: 8, Usage: BufferUsageMapRead | BufferUsageCopyDst})
	if err != nil {
		t.Fatal(err)
	}
	defer host.library.ReleaseBuffer(buffer)
	writeAndSubmit(t, host.library, host.device, host.queue, buffer, want)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	got, err := renderer.MapRead(ctx, host.device, buffer, 0, 8)

	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("MapRead = %v, %v; want %v", got, err, want)
	}
	host.expectNoErrors(t)
}

func TestAddRefKeepsADeviceItsCreatorReleased(t *testing.T) {
	host := testGPU{library: openTestLibrary(t)}
	host.instance = testInstance(t, host.library)
	host.adapter, _ = testAdapter(t, host.library, host.instance)
	device, queue, err := host.library.RequestDevice(testContext(t), host.instance, host.adapter, DeviceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := LoadLoaded(os.Getenv(libraryVariable))
	if err != nil {
		t.Fatal(err)
	}
	renderer.Adopt(device)
	renderer.AddRefDevice(device)
	renderer.AddRefQueue(queue)

	host.library.ReleaseQueue(queue)
	host.library.ReleaseDevice(device)

	defer func() {
		renderer.ReleaseQueue(queue)
		renderer.ReleaseDevice(device)
	}()
	var buffer Buffer
	if err := renderer.Scoped(testContext(t), device, func() {
		buffer, err = renderer.CreateBuffer(device, BufferOptions{Size: 4, Usage: BufferUsageMapRead | BufferUsageCopyDst})
	}); err != nil {
		t.Fatal(err)
	}
	defer renderer.ReleaseBuffer(buffer)
	want := []byte{9, 8, 7, 6}
	writeAndSubmit(t, renderer, device, queue, buffer, want)
	got, err := renderer.MapRead(testContext(t), device, buffer, 0, 4)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("MapRead = %v, %v; want %v", got, err, want)
	}
}
