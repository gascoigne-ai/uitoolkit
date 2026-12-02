//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"image/color"
	"os"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgputest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// TestAHostDrawsAFrameThroughThePublicAPI runs what a host does with the types
// of the public API on a real device: a frame onto a view that is kept and one
// onto a texture that is replaced, each ended, finished and submitted without
// the device reporting an error. What the frame draws is the business of the
// internal draw package's tests.
func TestAHostDrawsAFrameThroughThePublicAPI(t *testing.T) {
	host := webgputest.Open(t)
	device, err := NewDevice(NewNative[NativeDevice](uintptr(host.Device)), NewNative[NativeQueue](uintptr(host.Queue)),
		FormatRGBA8Unorm, LibraryPath(os.Getenv(webgputest.LibraryVariable)))
	if err != nil {
		t.Fatal(err)
	}
	defer device.Release()
	texture, err := host.Library.CreateTexture(host.Device, webgpu.TextureOptions{
		Label: "host", Width: 8, Height: 4, Format: webgpu.TextureFormatRGBA8Unorm,
		Usage: webgpu.TextureUsageRenderAttachment | webgpu.TextureUsageCopySrc,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Library.ReleaseTexture(texture)
	view, err := host.Library.CreateView(texture)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Library.ReleaseTextureView(view)
	if err := device.Resize(8, 4); err != nil {
		t.Fatal(err)
	}
	targets := map[string]Target{
		"a view":    ViewTarget{View: NewNative[NativeView](uintptr(view))},
		"a texture": TextureTarget{View: NewNative[NativeView](uintptr(view)), Format: FormatRGBA8Unorm},
	}
	for name, onto := range targets {
		t.Run(name, func(t *testing.T) {
			encoder, err := host.Library.CreateCommandEncoder(host.Device)
			if err != nil {
				t.Fatal(err)
			}
			defer host.Library.ReleaseCommandEncoder(encoder)
			canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), onto)
			if err != nil {
				t.Fatal(err)
			}
			canvas.FillRect(render.Box{X1: 4, Y1: 2}, color.RGBA{R: 255, A: 255})
			if err := device.End(true); err != nil {
				t.Fatal(err)
			}
			commands, err := host.Library.Finish(encoder)
			if err != nil {
				t.Fatal(err)
			}
			defer host.Library.ReleaseCommandBuffer(commands)
			if errs := host.Library.DeviceErrors(host.Device); len(errs) > 0 {
				t.Fatalf("the host's device reported: %v", errs)
			}
			host.Library.Submit(host.Queue, commands)
		})
	}
}
