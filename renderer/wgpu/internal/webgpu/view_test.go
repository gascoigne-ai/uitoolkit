//go:build (darwin || linux) && (amd64 || arm64)

package webgpu

import (
	"slices"
	"strings"
	"testing"
)

// viewedTexture makes a texture of clearSide that can be drawn into and copied
// out.
func viewedTexture(t *testing.T, gpu testGPU) Texture {
	t.Helper()
	texture, err := gpu.library.CreateTexture(gpu.device, TextureOptions{
		Width: clearSide, Height: clearSide, Format: TextureFormatRGBA8Unorm,
		Usage: TextureUsageRenderAttachment | TextureUsageCopySrc,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gpu.library.ReleaseTexture(texture) })
	return texture
}

func TestViewInTheFormatOfTheTextureDrawsIntoIt(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	texture := viewedTexture(t, gpu)

	view, err := gpu.library.CreateViewAs(texture, TextureFormatRGBA8Unorm)

	if err != nil || view == 0 {
		t.Fatalf("view %d, error %v", view, err)
	}
	defer gpu.library.ReleaseTextureView(view)
	pixels := clearAndRead(t, gpu, texture, view, Color{R: 1, A: 1})
	if want := []byte{255, 0, 0, 255}; !slices.Equal(pixels, want) {
		t.Errorf("the first pixel is %v, want %v", pixels, want)
	}
	gpu.expectNoErrors(t)
}

// The format asked for must reach wgpu-native: one the texture does not list is
// an error, which the same view in the texture's own format is not.
func TestViewInAFormatTheTextureDoesNotListIsAnError(t *testing.T) {
	gpu := openTestDevice(t, DeviceOptions{})
	texture := viewedTexture(t, gpu)

	caught := gpu.library.Scoped(testContext(t), gpu.device, func() {
		view, err := gpu.library.CreateViewAs(texture, TextureFormatRGBA8UnormSrgb)
		if err != nil {
			t.Error(err)
		}
		if view != 0 {
			gpu.library.ReleaseTextureView(view)
		}
	})

	if caught == nil || !strings.Contains(caught.Error(), "viewFormat") {
		t.Errorf("caught %v, want an error about the view format", caught)
	}
}

// clearAndRead clears the texture through view and returns its first pixel.
func clearAndRead(t *testing.T, gpu testGPU, texture Texture, view TextureView, color Color) []byte {
	t.Helper()
	buffer, err := gpu.library.CreateBuffer(gpu.device, BufferOptions{
		Size: rowBytes * clearSide, Usage: BufferUsageMapRead | BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseBuffer(buffer)
	encoder, err := gpu.library.CreateCommandEncoder(gpu.device)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseCommandEncoder(encoder)
	pass, err := gpu.library.BeginRenderPass(encoder, RenderPassOptions{Target: view, Clear: color})
	if err != nil {
		t.Fatal(err)
	}
	gpu.library.EndPass(pass)
	gpu.library.ReleaseRenderPassEncoder(pass)
	gpu.library.CopyTextureToBuffer(encoder, texture, buffer, CopyRegion{Width: clearSide, Height: clearSide, BytesPerRow: rowBytes})
	commands, err := gpu.library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.library.ReleaseCommandBuffer(commands)
	gpu.expectNoErrors(t)
	if t.Failed() {
		t.FailNow() // submitting what failed to encode aborts the process
	}
	gpu.library.Submit(gpu.queue, commands)
	pixels, err := gpu.library.MapRead(testContext(t), gpu.device, buffer, 0, rowBytes*clearSide)
	if err != nil {
		t.Fatal(err)
	}
	return pixels[:4]
}
