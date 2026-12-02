//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"errors"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/render/rendertest"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
)

// hostColor is what the host clears its texture to: the backdrop of the suite
// cannot make it.
var hostColor = color.RGBA{200, 0, 200, 255}

// testHost is a program the renderer is embedded in: it has loaded wgpu-native
// with a binding of its own, made the device, and draws into a texture.
type testHost struct {
	webgputest.GPU
}

// formatOf is the Format of each format of wgpu-native that the host's textures
// are made in.
var formatOf = map[webgpu.TextureFormat]Format{
	webgpu.TextureFormatRGBA8Unorm: FormatRGBA8Unorm,
	webgpu.TextureFormatBGRA8Unorm: FormatBGRA8Unorm,
}

// embed opens a host and the Device it embeds, for views of format.
func embed(t *testing.T, format webgpu.TextureFormat) (testHost, *Device) {
	t.Helper()
	host := testHost{webgputest.Open(t)}
	device, err := NewDevice(NewNative[NativeDevice](uintptr(host.Device)), NewNative[NativeQueue](uintptr(host.Queue)), formatOf[format],
		LibraryPath(os.Getenv(webgputest.LibraryVariable)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(device.Release)
	return host, device
}

type hostTexture struct {
	texture webgpu.Texture
	view    webgpu.TextureView
	format  webgpu.TextureFormat
	size    image.Point
}

func (host testHost) newTexture(t *testing.T, format webgpu.TextureFormat, size image.Point) hostTexture {
	t.Helper()
	texture, err := host.Library.CreateTexture(host.Device, webgpu.TextureOptions{
		Label: "host", Width: uint32(size.X), Height: uint32(size.Y), Format: format,
		Usage: webgpu.TextureUsageRenderAttachment | webgpu.TextureUsageCopySrc,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { host.Library.ReleaseTexture(texture) })
	view, err := host.Library.CreateView(texture)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { host.Library.ReleaseTextureView(view) })
	return hostTexture{texture: texture, view: view, format: format, size: size}
}

// noErrors fails the test on what the device reported to the host.
func (host testHost) noErrors(t *testing.T) {
	t.Helper()
	for _, err := range host.Library.DeviceErrors(host.Device) {
		t.Errorf("the host's device reported: %v", err)
	}
}

// encoderCleared is a new encoder of the host's with a pass that clears the
// texture to clr.
func (host testHost) encoderCleared(t *testing.T, on hostTexture, clr color.RGBA) webgpu.CommandEncoder {
	t.Helper()
	encoder, err := host.Library.CreateCommandEncoder(host.Device)
	if err != nil {
		t.Fatal(err)
	}
	channel := func(value uint8) float64 { return float64(value) / 255 }
	pass, err := host.Library.BeginRenderPass(encoder, webgpu.RenderPassOptions{
		Label: "host", Target: on.view,
		Clear: webgpu.Color{R: channel(clr.R), G: channel(clr.G), B: channel(clr.B), A: channel(clr.A)},
	})
	if err != nil {
		t.Fatal(err)
	}
	host.Library.EndPass(pass)
	host.Library.ReleaseRenderPassEncoder(pass)
	return encoder
}

// submit finishes, submits and releases an encoder. It submits nothing when the
// device reported an error, for wgpu-native would end the process.
func (host testHost) submit(t *testing.T, encoder webgpu.CommandEncoder) {
	t.Helper()
	defer host.Library.ReleaseCommandEncoder(encoder)
	commands, err := host.Library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Library.ReleaseCommandBuffer(commands)
	if errs := host.Library.DeviceErrors(host.Device); len(errs) > 0 {
		t.Fatalf("the host's device reported: %v", errs)
	}
	host.Library.Submit(host.Queue, commands)
}

// read is what a texture of four bytes a pixel holds, red first.
func (host testHost) read(t *testing.T, texture webgpu.Texture, format webgpu.TextureFormat, size image.Point) *image.RGBA {
	t.Helper()
	row := size.X * bytesPerPixel
	padded := (row + rowAlignment - 1) / rowAlignment * rowAlignment
	length := uint64(padded * size.Y)
	buffer, err := host.Library.CreateBuffer(host.Device, webgpu.BufferOptions{
		Label: "host read", Size: length, Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Library.ReleaseBuffer(buffer)
	encoder, err := host.Library.CreateCommandEncoder(host.Device)
	if err != nil {
		t.Fatal(err)
	}
	host.Library.CopyTextureToBuffer(encoder, texture, buffer, webgpu.CopyRegion{
		Width: uint32(size.X), Height: uint32(size.Y), BytesPerRow: uint32(padded),
	})
	host.submit(t, encoder)
	data, err := host.Library.MapRead(t.Context(), host.Device, buffer, 0, length)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		copy(picture.Pix[y*picture.Stride:], data[y*padded:y*padded+row])
	}
	if format == webgpu.TextureFormatBGRA8Unorm {
		for i := 0; i < len(picture.Pix); i += bytesPerPixel {
			picture.Pix[i], picture.Pix[i+2] = picture.Pix[i+2], picture.Pix[i]
		}
	}
	return picture
}

// frame runs one frame as an embedder does: the host clears its texture, draw
// paints the UI and says whether it drew, and the host submits.
func (host testHost) frame(t *testing.T, device *Device, on hostTexture, clr color.RGBA, draw func(render.Canvas) bool) *image.RGBA {
	t.Helper()
	return host.frameOnto(t, device, on, clr, ViewTarget{View: NewNative[NativeView](uintptr(on.view))}, draw)
}

// frameOnto is frame onto a target of the host's choice, which is on's view.
func (host testHost) frameOnto(t *testing.T, device *Device, on hostTexture, clr color.RGBA, onto Target, draw func(render.Canvas) bool) *image.RGBA {
	t.Helper()
	encoder := host.encoderCleared(t, on, clr)
	canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), onto)
	if err != nil {
		t.Fatal(err)
	}
	if err := device.End(draw(canvas)); err != nil {
		t.Fatal(err)
	}
	host.submit(t, encoder)
	return host.read(t, on.texture, on.format, on.size)
}

// hostSurfaces is the Device as RunSuite is given it: the first offscreen asked
// for, which RunSuite asks for before any other and draws every scene on, is a
// frame over a texture of the host's. Every other offscreen is the Device's.
type hostSurfaces struct {
	*Device
	t     *testing.T
	host  testHost
	on    *hostTexture
	given bool
	// margin, when set, makes the host's texture that many pixels larger on each
	// side than the UI, which lies in a viewport of the rest.
	margin int
	// texture makes the frame a TextureTarget, which the host cleared to its color
	// before, and which End replaces whole.
	texture bool
}

func (surfaces *hostSurfaces) NewOffscreen(width, height int) render.Offscreen {
	if surfaces.given {
		return surfaces.Device.NewOffscreen(width, height)
	}
	surfaces.given = true
	margin := surfaces.margin
	size := image.Pt(width+2*margin, height+2*margin)
	return &hostSurface{
		surfaces: surfaces, on: surfaces.host.newTexture(surfaces.t, surfaces.on.format, size),
		viewport: image.Rect(margin, margin, margin+width, margin+height),
	}
}

// hostSurface stands for a render.Offscreen: Clear opens a frame over the host's
// texture, which the host cleared to its own color, and ReadPixels ends and
// submits it and reads the host's texture. What is drawn in between is the UI.
type hostSurface struct {
	// Canvas is that of the open frame.
	render.Canvas
	surfaces *hostSurfaces
	on       hostTexture
	encoder  webgpu.CommandEncoder
	// viewport is where the UI lies in the host's texture.
	viewport image.Rectangle
}

func (surface *hostSurface) Clear() {
	t, host, device := surface.surfaces.t, surface.surfaces.host, surface.surfaces.Device
	t.Helper()
	surface.encoder = host.encoderCleared(t, surface.on, hostColor)
	if err := device.Resize(surface.viewport.Dx(), surface.viewport.Dy()); err != nil {
		t.Fatal(err)
	}
	var onto Target = ViewTarget{View: NewNative[NativeView](uintptr(surface.on.view)), Viewport: surface.viewport}
	if surface.surfaces.margin == 0 {
		onto = ViewTarget{View: NewNative[NativeView](uintptr(surface.on.view))}
	}
	if surface.surfaces.texture {
		onto = TextureTarget{View: NewNative[NativeView](uintptr(surface.on.view)), Format: formatOf[surface.on.format]}
	}
	canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(surface.encoder)), onto)
	if err != nil {
		t.Fatal(err)
	}
	surface.Canvas = canvas
}

func (surface *hostSurface) ReadPixels() *image.RGBA {
	t, host, device := surface.surfaces.t, surface.surfaces.host, surface.surfaces.Device
	t.Helper()
	if err := device.End(true); err != nil {
		t.Fatal(err)
	}
	host.submit(t, surface.encoder)
	whole := host.read(t, surface.on.texture, surface.on.format, surface.on.size)
	got := image.NewRGBA(image.Rectangle{Max: surface.viewport.Size()})
	for y := range got.Rect.Dy() {
		from := whole.PixOffset(surface.viewport.Min.X, surface.viewport.Min.Y+y)
		copy(got.Pix[y*got.Stride:(y+1)*got.Stride], whole.Pix[from:from+got.Stride])
	}
	// The scenes paint an opaque backdrop, so laying the layer over the host's
	// color is a copy of it. Held byte for byte, this shows that the composite
	// adds no rounding, and so that the limits of an offscreen hold here too.
	kept := host.read(t, device.layer.gone.texture, offscreenFormat, surface.viewport.Size())
	if !slices.Equal(got.Pix, kept.Pix) {
		t.Errorf("the host's texture is not the UI layer, byte for byte: %d bytes differ", differing(got.Pix, kept.Pix))
	}
	if outside := outsideOf(whole, surface.viewport, hostColor); outside > 0 {
		t.Errorf("%d pixels outside the viewport %v are not the host's %v", outside, surface.viewport, hostColor)
	}
	return got
}

// outsideOf is how many pixels of picture outside rect are not clr.
func outsideOf(picture *image.RGBA, rect image.Rectangle, clr color.RGBA) (count int) {
	for y := range picture.Rect.Dy() {
		for x := range picture.Rect.Dx() {
			if !image.Pt(x, y).In(rect) && picture.RGBAAt(x, y) != clr {
				count++
			}
		}
	}
	return count
}

func differing(a, b []byte) (count int) {
	for i := range a {
		if a[i] != b[i] {
			count++
		}
	}
	return count
}

func (surface *hostSurface) Release() {}

// The goldens of the suite, drawn as the UI of a frame over a host's texture,
// with the limits an offscreen is held to (suite_test.go).
func TestEmbeddedSuite(t *testing.T) { embeddedSuite(t, 0, false) }

// The same goldens drawn in a viewport of a larger texture of the host's: the
// crop is the layer byte for byte, and every pixel outside is the host's.
func TestEmbeddedSuiteInAViewport(t *testing.T) { embeddedSuite(t, 16, false) }

// The same goldens drawn on a TextureTarget the host had cleared to its color:
// the texture is the layer whole, the host's color gone.
func TestEmbeddedSuiteOnATexture(t *testing.T) { embeddedSuite(t, 0, true) }

func embeddedSuite(t *testing.T, margin int, texture bool) {
	formats := []struct {
		name   string
		format webgpu.TextureFormat
	}{
		{"RGBA8Unorm", webgpu.TextureFormatRGBA8Unorm},
		{"BGRA8Unorm", webgpu.TextureFormatBGRA8Unorm},
	}
	for _, listed := range formats {
		t.Run(listed.name, func(t *testing.T) {
			host, device := embed(t, listed.format)
			run := func(t *testing.T, tolerance rendertest.Tolerance, names ...string) {
				surfaces := &hostSurfaces{
					Device: device, t: t, host: host, on: &hostTexture{format: listed.format}, margin: margin, texture: texture,
				}
				rendertest.RunSuite(t, surfaces, tolerance, rendertest.Only(names...))
				host.noErrors(t)
			}
			t.Run("square", func(t *testing.T) { run(t, squareTolerance, squareScenes...) })
			t.Run("rounded", func(t *testing.T) {
				for _, name := range roundedScenes {
					run(t, roundedTolerances[name], name)
				}
			})
			t.Run("pictures", func(t *testing.T) {
				for _, name := range pictureScenes {
					run(t, pictureTolerances[name], name)
				}
			})
			t.Run("text", func(t *testing.T) { run(t, squareTolerance, textScenes...) })
		})
	}
}

// over is premultiplied source-over without rounding.
func over(source color.RGBA, under [4]float64) [4]float64 {
	rest := 1 - float64(source.A)/255
	var out [4]float64
	for i, value := range [4]uint8{source.R, source.G, source.B, source.A} {
		out[i] = float64(value) + under[i]*rest
	}
	return out
}

func exact(clr color.RGBA) [4]float64 {
	return [4]float64{float64(clr.R), float64(clr.G), float64(clr.B), float64(clr.A)}
}

// closeTo fails when a channel of got is more than limit from want.
func closeTo(t *testing.T, name string, got color.RGBA, want [4]float64, limit float64) {
	t.Helper()
	for i, value := range [4]uint8{got.R, got.G, got.B, got.A} {
		if off := math.Abs(float64(value) - want[i]); off > limit {
			t.Errorf("%s: pixel %v is %.2f from %.2f in channel %d, limit %v", name, got, off, want[i], i, limit)
		}
	}
}

// Two translucent colors, premultiplied.
var (
	firstFill  = color.RGBA{90, 60, 30, 128}
	secondFill = color.RGBA{10, 70, 33, 99}
)

// translucentUI covers the left half of an 8 by 4 view once, and the top of
// that half a second time.
func translucentUI(canvas render.Canvas) bool {
	canvas.FillRect(render.Box{X1: 4, Y1: 4}, firstFill)
	canvas.FillRect(render.Box{X1: 4, Y1: 2}, secondFill)
	return true
}

func TestTheUIIsComposedOverTheHostContent(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)

	got := host.frame(t, device, on, hostColor, translucentUI)
	// Drawing a second frame must not make a translucent UI grow more opaque.
	again := host.frame(t, device, on, hostColor, translucentUI)

	for y := range 4 {
		for x := 4; x < 8; x++ {
			if pixel := got.RGBAAt(x, y); pixel != hostColor {
				t.Fatalf("pixel %d,%d under no UI = %v, want the host's %v", x, y, pixel, hostColor)
			}
		}
	}
	once := over(firstFill, exact(hostColor))
	closeTo(t, "one fill", got.RGBAAt(1, 3), once, 1)
	// The two fills round once in the layer and once over the host.
	closeTo(t, "two fills", got.RGBAAt(1, 1), over(secondFill, once), noiseFloor)
	if !slices.Equal(got.Pix, again.Pix) {
		t.Errorf("the second drawn frame differs: %d bytes", differing(got.Pix, again.Pix))
	}
}

func TestAFrameThatDoesNotDrawKeepsTheUIOverNewHostContent(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatBGRA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatBGRA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	panel := color.RGBA{20, 40, 60, 255}
	next := color.RGBA{0, 200, 40, 255}
	// What a frame that does not draw leaves on the canvas is dropped.
	dropped := func(canvas render.Canvas) bool {
		canvas.FillRect(render.Box{X1: 8, Y1: 4}, color.RGBA{255, 255, 255, 255})
		return false
	}

	untouched := host.frame(t, device, on, hostColor, dropped)
	host.frame(t, device, on, hostColor, func(canvas render.Canvas) bool {
		canvas.FillRect(render.Box{X1: 4, Y1: 4}, panel)
		canvas.FillRect(render.Box{X0: 4, X1: 6, Y1: 4}, firstFill)
		return true
	})
	got := host.frame(t, device, on, next, dropped)

	if pixel := untouched.RGBAAt(1, 1); pixel != hostColor {
		t.Errorf("before the first drawn frame: %v, want the host's %v", pixel, hostColor)
	}
	if pixel := got.RGBAAt(1, 1); pixel != panel {
		t.Errorf("the opaque panel: %v, want %v", pixel, panel)
	}
	closeTo(t, "the translucent panel", got.RGBAAt(5, 1), over(firstFill, exact(next)), 1)
	if pixel := got.RGBAAt(7, 1); pixel != next {
		t.Errorf("under no UI: %v, want the host's new %v", pixel, next)
	}
}

// Offscreen work between two frames goes by the renderer's own submit, and what
// the next frame samples of it is there.
func TestAnEmbeddedFrameSamplesOffscreensDrawnInAndBetweenFrames(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	between, during := device.NewOffscreen(4, 4), device.NewOffscreen(4, 4)
	defer between.Release()
	defer during.Release()
	green := color.RGBA{0, 255, 0, 255}
	host.frame(t, device, on, hostColor, func(render.Canvas) bool { return false })
	between.FillRect(render.Box{X1: 4, Y1: 4}, green)

	got := host.frame(t, device, on, hostColor, func(canvas render.Canvas) bool {
		during.FillRect(render.Box{X1: 4, Y1: 4}, opaque)
		canvas.DrawImage(between, 0, 0, 1, render.FilterNearest)
		canvas.DrawImage(during, 4, 0, 1, render.FilterNearest)
		return true
	})
	read := during.ReadPixels()

	if first, second := got.RGBAAt(1, 1), got.RGBAAt(5, 1); first != green || second != opaque {
		t.Errorf("the view shows %v and %v, want %v and %v", first, second, green, opaque)
	}
	if pixel := read.RGBAAt(1, 1); pixel != opaque {
		t.Errorf("ReadPixels after the frame: %v, want %v", pixel, opaque)
	}
}

// What is wrong with the host's encoder itself shows only as End encodes into
// it, past the trial of the view: here, a pass the host left open.
func TestEndReportsAnEncoderWithAPassStillOpen(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	aside := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	encoder := host.encoderCleared(t, on, hostColor)
	open, err := host.Library.BeginRenderPass(encoder, webgpu.RenderPassOptions{Target: aside.view})
	if err != nil {
		t.Fatal(err)
	}
	canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(on.view))})
	if err != nil {
		t.Fatal(err)
	}
	mark(canvas, 0)

	err = device.End(true)

	if err == nil || !strings.Contains(err.Error(), "release the encoder unsubmitted") || !strings.Contains(err.Error(), "locked") {
		t.Errorf("End: %v", err)
	}
	host.Library.ReleaseRenderPassEncoder(open)
	host.Library.ReleaseCommandEncoder(encoder)
	host.noErrors(t)
	// The device and the host go on.
	if got := host.frame(t, device, on, hostColor, translucentUI).RGBAAt(7, 1); got != hostColor {
		t.Errorf("the next frame: %v, want %v", got, hostColor)
	}
}

// badView is a view the composite cannot draw on, of a texture of its own.
func (host testHost) badView(t *testing.T, options webgpu.TextureOptions) webgpu.TextureView {
	t.Helper()
	options.Label, options.Width, options.Height = "bad", 8, 4
	var texture webgpu.Texture
	var view webgpu.TextureView
	var failed error
	caught := host.Library.Scoped(t.Context(), host.Device, func() {
		if texture, failed = host.Library.CreateTexture(host.Device, options); failed == nil {
			view, failed = host.Library.CreateView(texture)
		}
	})
	if err := errors.Join(failed, caught); err != nil {
		t.Fatalf("the texture of the test: %v", err)
	}
	t.Cleanup(func() {
		host.Library.ReleaseTextureView(view)
		host.Library.ReleaseTexture(texture)
	})
	return view
}

// What is wrong with a view stays in an encoder until it is finished, which the
// host does. End tries the composite out in an encoder of its own first, so it
// reports it, with the host's encoder as the host left it: here with a pass of
// the host's, which it then submits.
func TestEndReportsAViewItCannotDrawOn(t *testing.T) {
	tests := []struct {
		name    string
		options webgpu.TextureOptions
		// want is part of what wgpu-native says of the view.
		want string
	}{
		{"another format", webgpu.TextureOptions{
			Format: webgpu.TextureFormatBGRA8Unorm, Usage: webgpu.TextureUsageRenderAttachment,
		}, "Bgra8Unorm"},
		{"no render attachment", webgpu.TextureOptions{
			Format: webgpu.TextureFormatRGBA8Unorm, Usage: webgpu.TextureUsageTextureBinding,
		}, "RENDER_ATTACHMENT"},
		{"multisampled", webgpu.TextureOptions{
			Format: webgpu.TextureFormatRGBA8Unorm, Usage: webgpu.TextureUsageRenderAttachment, Samples: 4,
		}, "sample count"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
			own := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
			resize(t, device, 8, 4)
			bad := host.badView(t, test.options)
			// A frame that draws, and then one that keeps what is drawn.
			host.frame(t, device, own, hostColor, translucentUI)
			for _, drew := range []bool{true, false} {
				encoder := host.encoderCleared(t, own, color.RGBA{0, 200, 40, 255})
				canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(bad))})
				if err != nil {
					t.Fatal(err)
				}
				mark(canvas, 0)

				err = device.End(drew)

				if err == nil || !strings.Contains(err.Error(), "the encoder was not touched") ||
					!strings.Contains(err.Error(), test.want) {
					t.Errorf("End(%v): %v, want an error saying %q of an untouched encoder", drew, err, test.want)
				} else {
					t.Logf("End(%v): %v", drew, err)
				}
				host.noErrors(t)
				if t.Failed() {
					// Finishing what failed to encode would end the process.
					host.Library.ReleaseCommandEncoder(encoder)
					return
				}
				// The host's own commands go through.
				host.submit(t, encoder)
				if got := host.read(t, own.texture, own.format, own.size).RGBAAt(1, 1); got != (color.RGBA{0, 200, 40, 255}) {
					t.Errorf("the host's own pass left %v", got)
				}
				host.noErrors(t)
			}
			// The UI of the frame that drew is still there for a view that fits.
			got := host.frame(t, device, own, hostColor, func(render.Canvas) bool { return false })
			closeTo(t, "the kept UI", got.RGBAAt(1, 3), over(firstFill, exact(hostColor)), 1)
			host.noErrors(t)
		})
	}
}

// What went wrong: the trial of End finished a command buffer every frame and
// released it unsubmitted. The pinned wgpu-native does not take a finished one
// back so: on Metal the device was lost at the 2047th, and on lavapipe each one
// kept about 100 KiB (which this test does not see). A trial that passes is now
// submitted. The frames here are more than a queue of Metal holds; every other
// one has a view the trial refuses.
func TestEndGoesOnAfterThousandsOfCompositedFrames(t *testing.T) {
	const frames = 2 * 2200
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	own := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	bad := host.badView(t, webgpu.TextureOptions{
		Format: webgpu.TextureFormatBGRA8Unorm, Usage: webgpu.TextureUsageRenderAttachment,
	})
	host.frame(t, device, own, hostColor, translucentUI)
	for i := range frames {
		encoder := host.encoderCleared(t, own, hostColor)
		view := own.view
		if i%2 == 0 {
			view = bad
		}
		if _, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(view))}); err != nil {
			t.Fatalf("frame %d: Begin: %v", i, err)
		}
		if err := device.End(false); (err != nil) != (view == bad) {
			t.Fatalf("frame %d: End: %v", i, err)
		}
		host.submit(t, encoder)
		// A queue holds only so many command buffers that are not done.
		if i%20 == 19 {
			if err := host.Library.WaitSubmittedWork(t.Context(), host.Device, host.Queue); err != nil {
				t.Fatalf("frame %d: %v", i, err)
			}
		}
	}

	got := host.frame(t, device, own, hostColor, translucentUI)

	closeTo(t, "the UI", got.RGBAAt(1, 3), over(firstFill, exact(hostColor)), 1)
	host.noErrors(t)
}

// The trial of End runs on the GPU ahead of the host's encoder, so it may not
// change a pixel of the view: a pass that drew would lay the UI of before over
// what the view holds. The host here has no pass on the view in the frame under
// test, which one that cleared would hide.
func TestTheTrialLeavesTheViewAsItWas(t *testing.T) {
	filled := color.RGBA{0, 200, 40, 255}
	tests := []struct {
		name string
		// last is how the frame under test goes on after Begin.
		last func(t *testing.T, host testHost, device *Device, encoder webgpu.CommandEncoder)
	}{
		// The layer is cleared and nothing drawn, so the composite changes
		// nothing, and the host submits.
		{"a frame that draws nothing", func(t *testing.T, host testHost, device *Device, encoder webgpu.CommandEncoder) {
			if err := device.End(true); err != nil {
				t.Fatal(err)
			}
			host.submit(t, encoder)
		}},
		// The kept UI is composited into an encoder that the host drops, so
		// only the trial reaches the GPU.
		{"a frame the host drops", func(t *testing.T, host testHost, device *Device, encoder webgpu.CommandEncoder) {
			if err := device.End(false); err != nil {
				t.Fatal(err)
			}
			host.Library.ReleaseCommandEncoder(encoder)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
			on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
			resize(t, device, 8, 4)
			host.frame(t, device, on, hostColor, translucentUI)
			host.submit(t, host.encoderCleared(t, on, filled))
			encoder, err := host.Library.CreateCommandEncoder(host.Device)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(on.view))}); err != nil {
				t.Fatal(err)
			}

			test.last(t, host, device, encoder)

			got := host.read(t, on.texture, on.format, on.size)
			for y := range 4 {
				for x := range 8 {
					if pixel := got.RGBAAt(x, y); pixel != filled {
						t.Fatalf("pixel %d,%d = %v, want %v as the host left it", x, y, pixel, filled)
					}
				}
			}
			host.noErrors(t)
		})
	}
}

// The handlers of a host's device are the host's, and the default one of
// wgpu-native ends the process: what the device refuses of the renderer has to
// come back from the renderer's own call.
func TestWhatAHostDeviceRefusesTheRendererReports(t *testing.T) {
	tests := []struct {
		name string
		call func(t *testing.T, device *Device) error
	}{
		{"a pipeline", func(t *testing.T, device *Device) error {
			_, err := device.port.pipeline(pipelineKey{format: offscreenFormat, samples: 3})
			return err
		}},
		{"a texture", func(t *testing.T, device *Device) error {
			_, _, err := device.port.newTarget(0, 4, offscreenFormat)
			return err
		}},
		// A write returns no error: the next call that does returns it.
		{"a write past the texture", func(t *testing.T, device *Device) error {
			texture, view, err := device.port.newTexture(4, 4, offscreenFormat)
			if err != nil {
				t.Fatal(err)
			}
			defer device.port.release(release{texture: texture, view: view})
			device.port.writeTexture(texture, make([]byte, 256), 32, image.Rect(0, 0, 8, 8))
			return device.port.submit(encodeWork{})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)

			err := test.call(t, device)

			if err == nil {
				t.Error("no error")
			}
			host.noErrors(t)
		})
	}
}

// Release does not wait for the host: what an unsubmitted encoder of the last
// frame reads stays until the encoder is done with it.
func TestAFrameSubmittedAfterReleaseStillDraws(t *testing.T) {
	// Not embed, which would release the Device a second time.
	host := testHost{webgputest.Open(t)}
	device, err := NewDevice(NewNative[NativeDevice](uintptr(host.Device)), NewNative[NativeQueue](uintptr(host.Queue)), FormatRGBA8Unorm,
		LibraryPath(os.Getenv(webgputest.LibraryVariable)))
	if err != nil {
		t.Fatal(err)
	}
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	encoder := host.encoderCleared(t, on, hostColor)
	canvas, err := device.Begin(NewNative[NativeEncoder](uintptr(encoder)), ViewTarget{View: NewNative[NativeView](uintptr(on.view))})
	if err != nil {
		t.Fatal(err)
	}
	canvas.FillRect(render.Box{X1: 4, Y1: 4}, opaque)
	if err := device.End(true); err != nil {
		t.Fatal(err)
	}

	device.Release()
	host.submit(t, encoder)
	got := host.read(t, on.texture, on.format, on.size)

	if drawn, kept := got.RGBAAt(1, 1), got.RGBAAt(6, 1); drawn != opaque || kept != hostColor {
		t.Errorf("pixels %v and %v, want %v and %v", drawn, kept, opaque, hostColor)
	}
	host.noErrors(t)
}

// A texture is replaced whole every frame: where the UI is not, it is
// transparent, whatever the host had in it, and a frame that does not draw lays
// the kept UI again over the cleared texture.
func TestATextureTargetIsTransparentWhereNoUIIs(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	onto := TextureTarget{View: NewNative[NativeView](uintptr(on.view)), Format: FormatRGBA8Unorm}
	keep := func(render.Canvas) bool { return false }

	blank := host.frameOnto(t, device, on, hostColor, onto, keep)
	got := host.frameOnto(t, device, on, hostColor, onto, translucentUI)
	kept := host.frameOnto(t, device, on, hostColor, onto, keep)

	if !slices.Equal(blank.Pix, make([]byte, len(blank.Pix))) {
		t.Errorf("a texture of a frame that has not drawn holds the host's color or other: %v", blank.RGBAAt(1, 1))
	}
	for y := range 4 {
		for x := 4; x < 8; x++ {
			if pixel := got.RGBAAt(x, y); pixel != (color.RGBA{}) {
				t.Fatalf("pixel %d,%d under no UI = %v, want transparent", x, y, pixel)
			}
		}
	}
	if pixel := got.RGBAAt(1, 3); pixel != firstFill {
		t.Errorf("the one fill over a cleared texture = %v, want it as it is, %v", pixel, firstFill)
	}
	if !slices.Equal(got.Pix, kept.Pix) {
		t.Errorf("the frame that does not draw differs from the one that drew: %d bytes", differing(got.Pix, kept.Pix))
	}
	host.noErrors(t)
}

// A frame that does not draw still lays the UI in the viewport, over what the
// host drew anew, and leaves the rest of the view alone.
func TestAFrameThatDoesNotDrawKeepsTheUIInTheViewport(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatBGRA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatBGRA8Unorm, image.Pt(8, 4))
	resize(t, device, 4, 4)
	onto := ViewTarget{View: NewNative[NativeView](uintptr(on.view)), Viewport: image.Rect(2, 0, 6, 4)}
	panel := color.RGBA{20, 40, 60, 255}
	next := color.RGBA{0, 200, 40, 255}
	host.frameOnto(t, device, on, hostColor, onto, func(canvas render.Canvas) bool {
		canvas.FillRect(render.Box{X1: 4, Y1: 4}, panel)
		return true
	})

	got := host.frameOnto(t, device, on, next, onto, func(render.Canvas) bool { return false })

	for y := range 4 {
		for x := range 8 {
			want := next
			if image.Pt(x, y).In(onto.Viewport) {
				want = panel
			}
			if pixel := got.RGBAAt(x, y); pixel != want {
				t.Fatalf("pixel %d,%d = %v, want %v", x, y, pixel, want)
			}
		}
	}
	host.noErrors(t)
}

// A viewport that reaches past the view, as a UI dragged over the edge of the
// host's window does, is no error: the pinned wgpu-native does not validate it
// against the view, and the part past the edge is cut.
func TestAViewportPastTheViewIsCutAtItsEdge(t *testing.T) {
	host, device := embed(t, webgpu.TextureFormatRGBA8Unorm)
	on := host.newTexture(t, webgpu.TextureFormatRGBA8Unorm, image.Pt(8, 4))
	resize(t, device, 8, 4)
	onto := ViewTarget{View: NewNative[NativeView](uintptr(on.view)), Viewport: image.Rect(4, 0, 12, 4)}

	got := host.frameOnto(t, device, on, hostColor, onto, translucentUI)

	// The columns 0 to 3 of the layer lie at 4 to 7 of the view.
	closeTo(t, "the UI at the edge", got.RGBAAt(5, 3), over(firstFill, exact(hostColor)), 1)
	if pixel := got.RGBAAt(1, 3); pixel != hostColor {
		t.Errorf("a pixel left of the viewport = %v, want the host's %v", pixel, hostColor)
	}
	host.noErrors(t)
}
