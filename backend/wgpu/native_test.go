//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

func TestPipelinesCreateWithoutErrors(t *testing.T) {
	device := openDevice(t)
	keys := []pipelineKey{
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 1},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4},
		{format: webgpu.TextureFormatBGRA8Unorm, samples: 4, depth: webgpu.TextureFormatDepth24Plus},
		{format: webgpu.TextureFormatRGBA8Unorm, samples: 1, depth: webgpu.TextureFormatDepth32Float},
		{program: programPicture, format: webgpu.TextureFormatRGBA8Unorm, samples: 1},
		{program: programPicture, format: webgpu.TextureFormatBGRA8Unorm, samples: 4, depth: webgpu.TextureFormatDepth24Plus},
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

// pictureShapes draws a call of each kind that samples a texture, on a
// transparent surface, with images of the canvas's device.
func pictureShapes(device render.Device, canvas render.Canvas) []func() {
	colors := image.NewRGBA(image.Rect(0, 0, 5, 4))
	for y := range 4 {
		for x := range 5 {
			alpha := uint8(255 - 40*y)
			colors.SetRGBA(x, y, color.RGBA{uint8(x * int(alpha) / 4), uint8(y * int(alpha) / 3), alpha / 2, alpha})
		}
	}
	img := device.NewImage(colors)
	aside := device.NewOffscreen(20, 12)
	aside.FillRectGradient(render.Box{X1: 20, Y1: 12}, color.RGBA{200, 40, 0, 220}, color.RGBA{0, 40, 90, 128})
	tint := color.RGBA{120, 40, 10, 160}
	var star render.Path
	star.MoveTo(60, 5.5)
	star.LineTo(80.25, 80)
	star.LineTo(12, 30.75)
	star.LineTo(112, 31)
	star.CubicTo(90, 90, 20, 95, 40, 80)
	stroke := render.Stroke{Width: 7.5, Cap: render.LineCapRound, Join: render.LineJoinMiter, MiterLimit: 4}
	return []func(){
		func() { canvas.DrawImage(img, 3, 4, 2.5, render.FilterNearest) },
		func() { canvas.DrawImage(img, 7.5, 9.5, 13, render.FilterNearest) },
		func() { canvas.DrawImage(img, 7.3, 9.8, 13.7, render.FilterLinear) },
		func() { canvas.DrawImage(img, 20.25, 10.75, 1, render.FilterLinear) },
		func() { canvas.DrawImage(aside, 30.5, 40.25, 0.5, render.FilterLinear) },
		func() { canvas.DrawImage(img, -7, 88, 5, render.FilterNearest) },
		func() { canvas.DrawMask(img, 3.5, 4.25, tint) },
		func() { canvas.DrawMask(aside, 100, 60, tint) },
		func() { canvas.FillPath(&star, tint) },
		func() { canvas.StrokePath(&star, stroke, tint) },
		func() { canvas.Sub(image.Rect(30, 20, 70, 60)).StrokePath(&star, stroke, opaque) },
		// A mask long enough to need the rasteriser's other side to be the
		// padded one.
		func() { canvas.StrokeLine(0, 0, 1, 1, 1, tint); canvas.FillPath(square(1.5, 1.5, 90), tint) },
	}
}

// textShapes draws text of each kind of glyph, on a transparent surface, with
// a font of the canvas's device.
func textShapes(t *testing.T, device render.Device, canvas render.Canvas) []func() {
	t.Helper()
	source, err := device.NewFontSource(gomono.TTF)
	if err != nil {
		t.Fatal(err)
	}
	white := color.RGBA{255, 255, 255, 255}
	tint := color.RGBA{120, 40, 10, 160}
	small, large := render.Face{Source: source, Size: 12}, render.Face{Source: source, Size: 41}
	// Past the largest mask of the atlas, so drawn as a path.
	huge := render.Face{Source: source, Size: 900}
	return []func(){
		func() { canvas.DrawText(small, "Hamburgefons {0x1f} || !ok", 3, 4, white) },
		// One blend a pixel: where two lie on each other, two roundings differ
		// by up to 2.
		func() { canvas.DrawText(small, "at 4.5, 17.25\ntwo lines", 4.5, 17.25, tint) },
		func() { canvas.DrawText(large, "gypq@", -9.75, 22.5, white) },
		func() { canvas.Sub(image.Rect(30, 20, 70, 40)).DrawText(large, "Clipped", 3, 10, tint) },
		func() { canvas.DrawText(huge, "MM", -200, -500, tint) },
	}
}

// A glyph is cut to its slot: the texels around it are other glyphs'. A box a
// little larger than the slot stands for a pixel centre that rounding puts past
// the last texel.
func TestAGlyphSamplesOnlyItsSlot(t *testing.T) {
	for name, device := range map[string]*Device{"the GPU": openDevice(t), "the model": newDeviceOn(newCPUGPU(), deviceOptions{})} {
		t.Run(name, func(t *testing.T) {
			// Three slots side by side, the middle one covered by 100 of 255
			// and the others whole.
			var page *atlasPage
			var middle image.Rectangle
			for i, coverage := range []byte{255, 100, 255} {
				placed, at, ok := device.placeGlyph(image.Pt(4, 4))
				if !ok {
					t.Fatal("not placed")
				}
				device.port.writeTexture(placed.gone.texture, bytes.Repeat([]byte{coverage}, 16), 4, at)
				if i == 1 {
					page, middle = placed, at
				}
			}
			offscreen := device.NewOffscreen(16, 16).(*offscreen)
			defer offscreen.Release()
			planned := pictured(shapeGlyph, [4]float32{2, 2, 9, 9},
				[4]float32{float32(middle.Min.X), float32(middle.Min.Y), 4, 4}, color.RGBA{255, 255, 255, 255})

			offscreen.recordFrom(planned, true, &page.source)

			got := offscreen.ReadPixels()
			for y := range 16 {
				for x := range 16 {
					want := uint8(0)
					if (image.Point{x, y}).In(image.Rect(2, 2, 9, 9)) {
						want = 100
					}
					if pixel := got.RGBAAt(x, y); pixel != (color.RGBA{want, want, want, want}) {
						t.Fatalf("pixel %d,%d is %v, want %d in each channel", x, y, pixel, want)
					}
				}
			}
		})
	}
}

// The shader and the sample model in Go shade alike: what then differs from a
// golden is how the GPU blends, not what the shader covers.
func TestGPUMatchesTheModel(t *testing.T) {
	nativeDevice, modelDevice := openDevice(t), newDeviceOn(newCPUGPU(), deviceOptions{})
	native := nativeDevice.NewOffscreen(128, 96)
	model := modelDevice.NewOffscreen(128, 96)
	nativeShapes := slices.Concat(coverageShapes(native), pictureShapes(nativeDevice, native), textShapes(t, nativeDevice, native))
	modelShapes := slices.Concat(coverageShapes(model), pictureShapes(modelDevice, model), textShapes(t, modelDevice, model))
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
	// The scenes of pictures, paths and text too: what a golden then differs by
	// is what the model does, not what a GPU makes of it.
	for _, name := range slices.Concat(pictureScenes, textScenes) {
		got, _ := drawnAndGolden(t, nativeDevice, name)
		want, _ := drawnAndGolden(t, modelDevice, name)
		found, err := rendertest.Compare(got, want)
		if err != nil {
			t.Fatal(err)
		}
		// In draw-text glyphs lie on glyphs, which is two blends and may be 2
		// apart: on Metal the 6 pixels that are, are each under two glyphs.
		// This limit of 2 is approved by the user (2026-11-29).
		limit := uint8(1)
		if slices.Contains(textScenes, name) {
			limit = noiseFloor
		}
		if found.Worst > limit {
			t.Errorf("%s: %d pixels are more than %d from the model, worst %d, first differing %v", name, found.Beyond(limit), limit, found.Worst, found.First)
		}
	}
}

// The snapshot on a real GPU, with an offscreen standing in for a window.
func TestAnOffscreenShowsWhatItHeldWhenItWasDrawn(t *testing.T) {
	drawsWhatItHeld(t, openDevice(t))
}
