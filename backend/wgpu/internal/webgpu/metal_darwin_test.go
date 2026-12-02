//go:build darwin && (amd64 || arm64)

package webgpu

import (
	"runtime"
	"slices"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// size is CGSize.
type size struct{ Width, Height float64 }

// metalLayer is a CAMetalLayer on no window, which a surface can be made of. The
// test stays on one thread, in a pool of its own.
func metalLayer(t *testing.T) objc.ID {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	for _, framework := range []string{
		"/System/Library/Frameworks/Foundation.framework/Foundation",
		"/System/Library/Frameworks/QuartzCore.framework/QuartzCore",
	} {
		if _, err := purego.Dlopen(framework, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
			t.Fatal(err)
		}
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	t.Cleanup(func() { pool.Send(objc.RegisterName("drain")) })
	layer := objc.ID(objc.GetClass("CAMetalLayer")).Send(objc.RegisterName("new"))
	if layer == 0 {
		t.Fatal("no CAMetalLayer")
	}
	t.Cleanup(func() { layer.Send(objc.RegisterName("release")) })
	return layer
}

func TestASurfaceOfAMetalLayerGivesTexturesThatArePresented(t *testing.T) {
	library := openTestLibrary(t)
	layer := metalLayer(t)
	instance := testInstance(t, library)
	surface, err := library.CreateSurface(instance, MetalLayer{Layer: uintptr(layer)})
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseSurface(surface)
	adapter, _, err := library.RequestAdapter(testContext(t), instance, AdapterOptions{CompatibleSurface: surface})
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseAdapter(adapter)
	device, queue, err := library.RequestDevice(testContext(t), instance, adapter, DeviceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseDevice(device)
	defer library.ReleaseQueue(queue)
	gpu := testGPU{library: library, instance: instance, adapter: adapter, device: device, queue: queue}
	capabilities, err := library.SurfaceCapabilities(surface, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(capabilities.Formats, TextureFormatBGRA8Unorm) || capabilities.Usages&TextureUsageCopySrc == 0 {
		t.Fatalf("capabilities %+v, want BGRA8Unorm and textures that can be copied out", capabilities)
	}

	err = library.ConfigureSurface(surface, device, SurfaceConfiguration{
		Format: TextureFormatBGRA8Unorm, AlphaMode: CompositeAlphaModeAuto,
		Usage: TextureUsageRenderAttachment | TextureUsageCopySrc, Width: clearSide, Height: clearSide,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer library.UnconfigureSurface(surface)

	drawable := objc.Send[size](layer, objc.RegisterName("drawableSize"))
	if want := (size{clearSide, clearSide}); drawable != want {
		t.Errorf("the layer draws %v, want %v: a configure sizes it", drawable, want)
	}
	// More frames than a layer has drawables.
	for frame := range 8 {
		texture, action, err := library.CurrentTexture(surface)
		if err != nil || action != SurfaceDraw {
			t.Fatalf("frame %d: action %d, %v", frame, action, err)
		}
		view, err := library.CreateViewAs(texture, TextureFormatBGRA8Unorm)
		if err != nil {
			t.Fatal(err)
		}
		pixel := clearAndRead(t, gpu, texture, view, Color{R: 1, A: 1})
		if want := []byte{0, 0, 255, 255}; !slices.Equal(pixel, want) {
			t.Errorf("frame %d: the first pixel is %v, want %v", frame, pixel, want)
		}
		library.ReleaseTextureView(view)
		if err := library.Present(surface); err != nil {
			t.Fatalf("frame %d: %v", frame, err)
		}
		library.ReleaseTexture(texture)
	}
	gpu.expectNoErrors(t)
}
