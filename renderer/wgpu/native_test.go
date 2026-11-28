//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"image"
	"image/color"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

func TestPipelinesCreateWithoutErrors(t *testing.T) {
	device := openDevice(t)
	keys := []pipelineKey{
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4, depth: webgpu.TextureFormatDepth24Plus},
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1, depth: webgpu.TextureFormatDepth32Float},
	}
	for _, key := range keys {
		if made, err := device.pipelines.get(device.port, key); err != nil || made == 0 {
			t.Errorf("%+v: pipeline %d, %v", key, made, err)
		}
	}
}

// What the device refuses comes back as an error of the call that made it.
func TestARefusedPipelineIsAnError(t *testing.T) {
	device := openDevice(t)
	if _, err := device.pipelines.get(device.port, pipelineKey{format: webgpu.TextureFormatRGBA8Unorm, samples: 3}); err == nil {
		t.Error("three samples: no error")
	}
}

// wgpu-native aborts the process on a submit of commands that failed to encode,
// so the errors are read first and nothing is submitted.
func TestCommandsThatFailedToEncodeAreNotSubmitted(t *testing.T) {
	device := openDevice(t)
	offscreen := device.NewOffscreen(8, 8).(*offscreen)
	other, err := device.pipelines.get(device.port, pipelineKey{format: webgpu.TextureFormatBGRA8Unorm, samples: 1})
	if err != nil {
		t.Fatal(err)
	}
	// A pipeline of another format than the target of the pass.
	device.pipelines[pipelineKey{format: offscreenFormat, samples: 1}] = other
	offscreen.FillRect(render.Box{X1: 8, Y1: 8}, opaque)

	expectPanic(t, "wgpurender: read pixels:", func() { offscreen.ReadPixels() })
}

func TestNewOffscreenIsTransparent(t *testing.T) {
	// 37 pixels are 148 bytes, so a row of the copy is padded.
	picture := openDevice(t).NewOffscreen(37, 5).ReadPixels()

	if want := image.Rect(0, 0, 37, 5); picture.Rect != want {
		t.Fatalf("bounds %v, want %v", picture.Rect, want)
	}
	for i, value := range picture.Pix {
		if value != 0 {
			t.Fatalf("byte %d is %d, want 0", i, value)
		}
	}
}

func TestReadPixelsStripsThePaddingOfEachRow(t *testing.T) {
	offscreen := openDevice(t).NewOffscreen(37, 5)
	offscreen.FillRect(render.Box{X0: 36, Y0: 1, X1: 37, Y1: 2}, opaque)
	offscreen.FillRect(render.Box{X0: 0, Y0: 4, X1: 1, Y1: 5}, opaque)

	picture := offscreen.ReadPixels()

	for y := range 5 {
		for x := range 37 {
			var want color.RGBA
			if x == 36 && y == 1 || x == 0 && y == 4 {
				want = opaque
			}
			if got := picture.RGBAAt(x, y); got != want {
				t.Fatalf("pixel %d,%d = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestFillRectBlendsPremultiplied(t *testing.T) {
	backdrop := color.RGBA{32, 32, 36, 255}
	tests := []struct {
		name string
		over color.RGBA
		want color.RGBA
	}{
		{"opaque", color.RGBA{220, 60, 50, 255}, color.RGBA{220, 60, 50, 255}},
		// src + dst × (1 − 160/255): 120+11.9, 40+11.9, 10+13.4.
		{"translucent", color.RGBA{120, 40, 10, 160}, color.RGBA{132, 52, 23, 255}},
		{"of no alpha adds", color.RGBA{R: 40}, color.RGBA{72, 32, 36, 255}},
	}
	device := openDevice(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			offscreen := device.NewOffscreen(4, 4)
			defer offscreen.Release()
			offscreen.FillRect(render.Box{X1: 4, Y1: 4}, backdrop)
			offscreen.FillRect(render.Box{X1: 4, Y1: 4}, test.over)

			if got := offscreen.ReadPixels().RGBAAt(2, 2); got != test.want {
				t.Errorf("pixel %v, want %v", got, test.want)
			}
		})
	}
}

// A second read keeps what the first one drew, and Clear takes it away.
func TestPassesKeepTheTargetUntilClear(t *testing.T) {
	offscreen := openDevice(t).NewOffscreen(8, 4)
	offscreen.FillRect(render.Box{X1: 4, Y1: 4}, opaque)
	offscreen.ReadPixels()
	offscreen.FillRect(render.Box{X0: 4, X1: 8, Y1: 4}, opaque)

	both := offscreen.ReadPixels()
	if both.RGBAAt(1, 1) != opaque || both.RGBAAt(5, 1) != opaque {
		t.Errorf("pixels %v and %v, want both %v", both.RGBAAt(1, 1), both.RGBAAt(5, 1), opaque)
	}
	offscreen.Clear()
	if got := offscreen.ReadPixels().RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Errorf("after Clear: %v", got)
	}
}

func TestMainPassDrawsAfterOffscreens(t *testing.T) {
	device := openDevice(t)
	// A texture stands in for the view of a window.
	const format = webgpu.TextureFormatBGRA8Unorm
	texture, view, err := device.port.newTarget(64, 4, format)
	if err != nil {
		t.Fatal(err)
	}
	defer device.port.release(release{texture: texture, view: view})
	aside := device.NewOffscreen(4, 4)
	clr := color.RGBA{10, 20, 30, 255}

	main, err := device.beginFrame(view, format, image.Pt(64, 4))
	if err != nil {
		t.Fatal(err)
	}
	main.FillRect(render.Box{X1: 2, Y1: 4}, clr)
	aside.FillRect(render.Box{X1: 4, Y1: 4}, clr)
	main.FillRect(render.Box{X0: 62, X1: 64, Y1: 4}, clr)
	if err := device.endFrame(); err != nil {
		t.Fatal(err)
	}

	buffer, err := device.port.newBuffer(1024, bufferReadback)
	if err != nil {
		t.Fatal(err)
	}
	defer device.port.release(release{buffer: buffer})
	copied := &readbackCopy{texture: texture, buffer: buffer, width: 64, height: 4, bytesPerRow: 256}
	if err := device.port.submit(encodeWork{copy: copied}); err != nil {
		t.Fatal(err)
	}
	data, err := device.port.read(buffer, 1024, defaultReadTimeout)
	if err != nil {
		t.Fatal(err)
	}
	for x, want := range map[int][4]byte{0: {30, 20, 10, 255}, 63: {30, 20, 10, 255}, 30: {}} {
		if got := [4]byte(data[x*4:]); got != want {
			t.Errorf("main pixel %d = %v, want blue first %v", x, got, want)
		}
	}
	if got := aside.ReadPixels().RGBAAt(1, 1); got != clr {
		t.Errorf("offscreen pixel %v, want %v", got, clr)
	}
}

// coverageShapes draws every shape in white on transparent, so a pixel is its
// coverage times the color of its height.
func coverageShapes(canvas render.Canvas) []func() {
	white := color.RGBA{255, 255, 255, 255}
	faded := color.RGBA{}
	box := func(x0, y0, x1, y1 float32) render.Box { return render.Box{X0: x0, Y0: y0, X1: x1, Y1: y1} }
	shapes := []func(){
		func() { canvas.FillRect(box(4.3, 5.6, 40.7, 30.2), white) },
		func() { canvas.FillRect(box(4, 5, 40, 30), white) },
		func() { canvas.FillRectGradient(box(3.25, 4.75, 90.75, 80.25), white, faded) },
		func() { canvas.FillRectGradient(box(3, 4, 90, 80), white, faded) },
		func() { canvas.FillRoundRect(box(5.5, 6.5, 100.5, 80.5), 13, render.CornersAll, white, white) },
		func() { canvas.FillRoundRect(box(5, 6, 100, 80), 4, render.CornersTop, white, faded) },
		func() { canvas.StrokeRect(box(7.4, 8.1, 70.9, 50.3), 2.5, white) },
		func() { canvas.StrokeRect(box(7, 8, 70, 50), 3, white) },
		func() { canvas.StrokeRoundRect(box(9.5, 3.5, 110, 90), 20, 2.5, white) },
		func() { canvas.StrokeRoundRect(box(9.25, 3.75, 110, 90), 6, 0.5, white) },
		func() { canvas.StrokeRoundRect(box(10.3, 9.1, 83.3, 32.1), 4, 40, white) },
		func() { canvas.StrokeLine(3.3, 4.1, 120.7, 77.9, 1, white) },
		func() { canvas.StrokeLine(120, 3, 5, 90, 7, white) },
		func() { canvas.StrokeLine(10, 50, 100, 50, 0.5, white) },
		func() { canvas.StrokeLine(-3000, -2000, 3000, 2100, 3, white) },
	}
	return shapes
}

// The shader and the sample model in Go shade alike: what then differs from a
// golden is how the GPU blends, not what the shader covers.
func TestGPUMatchesTheModel(t *testing.T) {
	native := openDevice(t).NewOffscreen(128, 96)
	model := newDeviceOn(newCPUGPU(), deviceOptions{}).NewOffscreen(128, 96)
	nativeShapes, modelShapes := coverageShapes(native), coverageShapes(model)
	for i := range nativeShapes {
		native.Clear()
		model.Clear()
		nativeShapes[i]()
		modelShapes[i]()

		got, want := native.ReadPixels(), model.ReadPixels()

		worst, at := 0, 0
		for j := range got.Pix {
			if gap := max(int(got.Pix[j])-int(want.Pix[j]), int(want.Pix[j])-int(got.Pix[j])); gap > worst {
				worst, at = gap, j
			}
		}
		if worst > 1 {
			t.Errorf("shape %d: byte %d of pixel %d,%d is %d, the model %d", i, at%4, at/4%128, at/4/128, got.Pix[at], want.Pix[at])
		}
	}
}
