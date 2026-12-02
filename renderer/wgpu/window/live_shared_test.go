//go:build (linux || darwin) && (amd64 || arm64)

package wgpuwindow

// What the live tests of the two window systems share.

import (
	"context"
	"errors"
	"image"
	"image/color"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

var errDone = errors.New("the test is done")

// liveHost is a host whose canvas is the window. update is called in each
// Update.
type liveHost struct {
	window liveWindow
	ticks  int
	draws  int
	size   image.Point
	update func() error
	draw   func(render.Canvas) bool
}

func (host *liveHost) Layout(width, height int, scale float64) (int, int) {
	host.size = image.Pt(int(float64(width)*scale), int(float64(height)*scale))
	return host.size.X, host.size.Y
}

func (host *liveHost) Update() error {
	if host.ticks++; host.ticks > liveTicks {
		return errTimedOut
	}
	return host.update()
}

func (host *liveHost) Draw(screen render.Canvas) bool {
	host.draws++
	if host.draw == nil {
		return false
	}
	return host.draw(screen)
}

func (host *liveHost) Cursor() render.Cursor {
	return render.Cursor(host.ticks / 10 % int(render.CursorMove+1))
}

// step is one thing done to a window, and how the test knows it has arrived.
// until is given the input of each tick, with what was typed and how far the
// wheel moved since the step began.
type step struct {
	name  string
	do    func()
	until func(render.InputState) bool
}

func ticksOf(state render.InputState, key render.Key) int {
	for _, down := range state.Down {
		if down.Key == key {
			return down.Ticks
		}
	}
	return -1
}

func isDown(state render.InputState, key render.Key) bool { return ticksOf(state, key) >= 0 }

// failureReporter is the part of testing.T a frameReader reports with. It is an
// interface so that a test can see how the reader reports a failure.
type failureReporter interface {
	Error(args ...any)
	Fatal(args ...any)
}

// frameReader reads back the textures of the surface, between the submit of
// their frame and the present. On macOS it runs on the main goroutine, so it
// reports with t.Error: t.Fatal would end that one and hang the next live test.
type frameReader struct {
	t      failureReporter
	window *Window
	frames []*image.RGBA
}

func (reader *frameReader) capture(texture webgpu.Texture, format webgpu.TextureFormat, size image.Point) {
	t := reader.t
	native := reader.window.presenter.(*nativeSurface)
	library := native.library
	row := size.X * 4
	padded := (row + 255) / 256 * 256
	length := uint64(padded * size.Y)
	buffer, err := library.CreateBuffer(native.device, webgpu.BufferOptions{
		Label: "frame", Size: length, Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Error(err)
		return
	}
	defer library.ReleaseBuffer(buffer)
	encoder, err := library.CreateCommandEncoder(native.device)
	if err != nil {
		t.Error(err)
		return
	}
	defer library.ReleaseCommandEncoder(encoder)
	library.CopyTextureToBuffer(encoder, texture, buffer, webgpu.CopyRegion{
		Width: uint32(size.X), Height: uint32(size.Y), BytesPerRow: uint32(padded),
	})
	commands, err := library.Finish(encoder)
	if err != nil {
		t.Error(err)
		return
	}
	defer library.ReleaseCommandBuffer(commands)
	if err := native.reported(); err != nil {
		t.Error(err)
		return
	}
	library.Submit(native.queue, commands)
	data, err := library.MapRead(context.Background(), native.device, buffer, 0, length)
	if err != nil {
		t.Error(err)
		return
	}
	picture := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		copy(picture.Pix[y*picture.Stride:], data[y*padded:y*padded+row])
	}
	if format == webgpu.TextureFormatBGRA8Unorm || format == webgpu.TextureFormatBGRA8UnormSrgb {
		for i := 0; i < len(picture.Pix); i += 4 {
			picture.Pix[i], picture.Pix[i+2] = picture.Pix[i+2], picture.Pix[i]
		}
	}
	reader.frames = append(reader.frames, picture)
}

// captured asks for the textures of the surface to be readable and read.
func captured(reader *frameReader) Option {
	return func(asked *settings) {
		asked.captureUsage = webgpu.TextureUsageCopySrc
		asked.capture = reader.capture
	}
}

// box is the box of width by height pixels at (x, y).
func box(x, y, width, height float32) render.Box {
	return render.Box{X0: x, Y0: y, X1: x + width, Y1: y + height}
}

func liveScene(screen render.Canvas) {
	red, white := color.RGBA{200, 40, 40, 255}, color.RGBA{255, 255, 255, 255}
	// Half transparent, premultiplied.
	green := color.RGBA{10, 45, 20, 128}
	screen.FillRect(box(10, 10, 100, 60), red)
	screen.FillRoundRect(box(60, 40, 120, 90), 12, render.CornersAll, green, green)
	screen.StrokeRoundRect(box(150.5, 100.5, 140, 100), 20, 3, color.RGBA{40, 40, 220, 255})
	screen.StrokeLine(5, 230, 200, 150.5, 2.5, white)
	// The bottom right corner, which shows the size is right.
	screen.FillRect(box(300, 220, 20, 20), white)
}

// pollFor polls a live platform, which reads the real clock, for at most wait;
// none does not wait.
func pollFor(system platform, wait time.Duration, into []event) []event {
	return system.poll(time.Now().Add(wait), into)
}
