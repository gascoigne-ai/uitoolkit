package wgpurender

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

var opaque = color.RGBA{10, 20, 30, 255}

const mainView = webgpu.TextureView(1 << 20)

func fakeDevice() (*Device, *fakeGPU) {
	fake := newFakeGPU()
	return newDeviceOn(fake, deviceOptions{}), fake
}

// mark fills a rectangle whose left edge tells the instance apart.
func mark(canvas render.Canvas, left float32) {
	canvas.FillRect(render.Box{X0: left, X1: left + 1, Y1: 1}, opaque)
}

func lefts(instances []instance) []float32 {
	var got []float32
	for _, one := range instances {
		got = append(got, one.box[0])
	}
	return got
}

func beginMain(t *testing.T, device *Device) render.Canvas {
	t.Helper()
	canvas, err := device.beginFrame(mainView, webgpu.TextureFormatBGRA8Unorm, image.Pt(64, 64))
	if err != nil {
		t.Fatal(err)
	}
	return canvas
}

func endMain(t *testing.T, device *Device) {
	t.Helper()
	if err := device.endFrame(); err != nil {
		t.Fatal(err)
	}
}

func onlySubmission(t *testing.T, fake *fakeGPU) submission {
	t.Helper()
	if len(fake.submitted) != 1 {
		t.Fatalf("%d submissions, want 1", len(fake.submitted))
	}
	return fake.submitted[0]
}

func TestOffscreenPassesComeBeforeTheMainPass(t *testing.T) {
	device, fake := fakeDevice()
	first, second := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	main := beginMain(t, device)

	mark(main, 0)
	mark(first, 1)
	mark(main, 2)
	mark(second, 3)
	endMain(t, device)

	work := onlySubmission(t, fake)
	if got, want := fake.passNames(work), []string{"A 0+1", "B 1+1", "M 2+2"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
	if got, want := lefts(work.instances), []float32{1, 3, 0, 2}; !slices.Equal(got, want) {
		t.Errorf("instances %v, want %v", got, want)
	}
}

func TestATargetSwitchStartsAPass(t *testing.T) {
	device, fake := fakeDevice()
	first, second := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)

	mark(first, 0)
	mark(first.Sub(image.Rect(0, 0, 4, 4)), 1)
	mark(second, 2)
	mark(first, 3)
	first.ReadPixels()

	if got, want := fake.passNames(onlySubmission(t, fake)), []string{"A 0+2", "B 2+1", "A 3+1"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
}

func TestClearStartsAClearingPass(t *testing.T) {
	tests := []struct {
		name string
		draw func(canvas render.Offscreen)
		want []string
	}{
		{"alone", func(canvas render.Offscreen) { canvas.Clear() }, []string{"A clear 0+0"}},
		{"twice", func(canvas render.Offscreen) { canvas.Clear(); canvas.Clear() }, []string{"A clear 0+0"}},
		{"then a fill", func(canvas render.Offscreen) { canvas.Clear(); mark(canvas, 0) }, []string{"A clear 0+1"}},
		{"after a fill", func(canvas render.Offscreen) { mark(canvas, 0); canvas.Clear() }, []string{"A 0+1", "A clear 1+0"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := fakeDevice()
			offscreen := device.NewOffscreen(8, 8)

			test.draw(offscreen)
			offscreen.ReadPixels()

			if got := fake.passNames(onlySubmission(t, fake)); !slices.Equal(got, test.want) {
				t.Errorf("passes %q, want %q", got, test.want)
			}
		})
	}
}

func TestOneBufferWriteAnEncode(t *testing.T) {
	device, fake := fakeDevice()
	first, second := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	main := beginMain(t, device)

	mark(first, 0)
	mark(second, 1)
	mark(main, 2)
	endMain(t, device)

	work := onlySubmission(t, fake)
	if got, want := len(work.instances), 3; got != want {
		t.Errorf("the one write holds %d instances, want %d", got, want)
	}
}

func TestCursorAdvancesWithinAFrameAndResetsOutside(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	flush := func() {
		mark(offscreen, 0)
		offscreen.ReadPixels()
	}

	flush()
	flush()
	beginMain(t, device)
	flush()
	flush()
	mark(offscreen, 0)
	endMain(t, device)
	beginMain(t, device)
	flush()

	var offsets []uint64
	for _, work := range fake.submitted {
		offsets = append(offsets, work.offset)
	}
	const one = uint64(instanceSize)
	if want := []uint64{0, 0, 0, one, 2 * one, 0}; !slices.Equal(offsets, want) {
		t.Errorf("offsets %v, want %v", offsets, want)
	}
}

func TestBufferGrowsByDoublingAndDefersTheOld(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	beginMain(t, device)
	fill := func(count int) submission {
		for range count {
			mark(offscreen, 0)
		}
		offscreen.ReadPixels()
		return fake.submitted[len(fake.submitted)-1]
	}

	first := fill(3)
	if got := fake.buffers[first.buffer]; got != 256 {
		t.Errorf("the buffer for 3 instances has %d bytes, want 256", got)
	}
	second := fill(2) // 5 instances from the cursor need 320 bytes
	if got := fake.buffers[second.buffer]; got != 512 {
		t.Errorf("the grown buffer has %d bytes, want 512", got)
	}
	if len(fake.released) != 0 {
		t.Errorf("released %v in the open frame", fake.released)
	}
	endMain(t, device)
	if !slices.Contains(fake.released, release{buffer: first.buffer}) {
		t.Errorf("the old buffer was not released after the frame: %v", fake.released)
	}

	third := fill(1)
	if third.buffer != second.buffer {
		t.Error("the buffer shrank or was made again")
	}
}

func TestReadPixelsFlushesOnlyOffscreenPasses(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	main := beginMain(t, device)
	mark(main, 0)
	mark(offscreen, 1)

	offscreen.ReadPixels()
	endMain(t, device)

	if len(fake.submitted) != 2 {
		t.Fatalf("%d submissions, want 2", len(fake.submitted))
	}
	if got, want := fake.passNames(fake.submitted[0]), []string{"A 0+1"}; !slices.Equal(got, want) {
		t.Errorf("the read encodes %q, want %q", got, want)
	}
	if fake.submitted[0].copy == nil || fake.submitted[1].copy != nil {
		t.Error("the copy belongs to the read alone")
	}
	if got, want := fake.passNames(fake.submitted[1]), []string{"M 0+1"}; !slices.Equal(got, want) {
		t.Errorf("the end encodes %q, want %q", got, want)
	}
}

func TestReadPixelsStripsTheRowPadding(t *testing.T) {
	device, fake := fakeDevice()
	offscreen := device.NewOffscreen(65, 3)

	picture := offscreen.ReadPixels()

	if want := image.Rect(0, 0, 65, 3); picture.Rect != want || picture.Stride != 260 {
		t.Errorf("picture %v stride %d, want %v and 260", picture.Rect, picture.Stride, want)
	}
	if copied := onlySubmission(t, fake).copy; copied.bytesPerRow != 512 {
		t.Errorf("%d bytes a row, want 512", copied.bytesPerRow)
	}
}

func TestReleaseIsDeferredUntilSubmitted(t *testing.T) {
	device, fake := fakeDevice()
	kept, gone := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	beginMain(t, device)
	mark(gone, 0)

	gone.Release()
	if len(fake.released) != 0 {
		t.Fatalf("released %v before a submit", fake.released)
	}
	kept.ReadPixels()
	if len(fake.released) != 0 {
		t.Fatalf("released %v with the frame still open", fake.released)
	}
	if got, want := fake.passNames(fake.submitted[0]), []string{"B 0+1"}; !slices.Equal(got, want) {
		t.Errorf("the recorded pass of the released offscreen: %q, want %q", got, want)
	}
	endMain(t, device)

	if len(fake.released) != 1 || fake.released[0].view == 0 || fake.released[0].texture == 0 {
		t.Errorf("released %v, want the texture and view once", fake.released)
	}
}

func TestUseAfterReleasePanics(t *testing.T) {
	box := render.Box{X1: 4, Y1: 4}
	uses := map[string]func(whole render.Offscreen, part render.Canvas){
		"Bounds":          func(whole render.Offscreen, _ render.Canvas) { whole.Bounds() },
		"Sub":             func(whole render.Offscreen, _ render.Canvas) { whole.Sub(image.Rect(0, 0, 1, 1)) },
		"FillRect":        func(whole render.Offscreen, _ render.Canvas) { whole.FillRect(box, opaque) },
		"an empty color":  func(whole render.Offscreen, _ render.Canvas) { whole.FillRect(box, color.RGBA{}) },
		"StrokeLine":      func(whole render.Offscreen, _ render.Canvas) { whole.StrokeLine(0, 0, 1, 1, 1, opaque) },
		"Clear":           func(whole render.Offscreen, _ render.Canvas) { whole.Clear() },
		"ReadPixels":      func(whole render.Offscreen, _ render.Canvas) { whole.ReadPixels() },
		"Release":         func(whole render.Offscreen, _ render.Canvas) { whole.Release() },
		"FillRect of Sub": func(_ render.Offscreen, part render.Canvas) { part.FillRect(box, opaque) },
		"Bounds of Sub":   func(_ render.Offscreen, part render.Canvas) { part.Bounds() },
	}
	for name, use := range uses {
		t.Run(name, func(t *testing.T) {
			device, _ := fakeDevice()
			offscreen := device.NewOffscreen(8, 8)
			part := offscreen.Sub(image.Rect(0, 0, 4, 4))
			offscreen.Release()

			expectPanic(t, "wgpurender: offscreen used after Release", func() { use(offscreen, part) })
		})
	}
}

func expectPanic(t *testing.T, want string, call func()) {
	t.Helper()
	defer func() {
		t.Helper()
		got := recover()
		if got == nil {
			t.Errorf("no panic, want %q", want)
			return
		}
		message, ok := got.(string)
		if err, isError := got.(error); isError {
			message, ok = err.Error(), true
		}
		if !ok || !strings.Contains(message, want) {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	call()
}

func TestAMainCanvasOfAClosedFramePanics(t *testing.T) {
	device, _ := fakeDevice()
	main := beginMain(t, device)
	endMain(t, device)
	beginMain(t, device)

	expectPanic(t, "wgpurender: the frame of this canvas has ended", func() { mark(main, 0) })
}

func TestOperationsOfLaterTasksPanicNamingThem(t *testing.T) {
	device, _ := fakeDevice()
	offscreen := device.NewOffscreen(8, 8)
	tests := map[string]struct {
		call func()
		task string
	}{
		"FillPath":   {func() { offscreen.FillPath(nil, opaque) }, "task 013"},
		"StrokePath": {func() { offscreen.StrokePath(nil, render.Stroke{}, opaque) }, "task 013"},
		"DrawImage":  {func() { offscreen.DrawImage(offscreen, 0, 0, 1, render.FilterNearest) }, "task 013"},
		"DrawMask":   {func() { offscreen.DrawMask(offscreen, 0, 0, opaque) }, "task 013"},
		"DrawText":   {func() { offscreen.DrawText(render.Face{}, "a", 0, 0, opaque) }, "task 014"},
		"NewImage":   {func() { device.NewImage(image.NewRGBA(image.Rect(0, 0, 1, 1))) }, "task 013"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) { expectPanic(t, test.task, test.call) })
	}
}

func TestDeviceErrorsStopTheSubmit(t *testing.T) {
	broken := errors.New("validation failed")

	t.Run("ReadPixels panics", func(t *testing.T) {
		device, fake := fakeDevice()
		offscreen := device.NewOffscreen(8, 8)
		fake.submitErr = broken
		mark(offscreen, 0)
		expectPanic(t, "validation failed", func() { offscreen.ReadPixels() })
	})
	t.Run("a frame returns them and releases nothing", func(t *testing.T) {
		device, fake := fakeDevice()
		offscreen := device.NewOffscreen(8, 8)
		main := beginMain(t, device)
		mark(main, 0)
		offscreen.Release()
		fake.submitErr = broken

		err := device.endFrame()

		if !errors.Is(err, broken) {
			t.Errorf("endFrame: %v, want %v", err, broken)
		}
		if len(fake.released) != 0 {
			t.Errorf("released %v without a submit", fake.released)
		}
		fake.submitErr = nil
		beginMain(t, device)
		endMain(t, device)
		if len(fake.submitted) != 0 {
			t.Errorf("the failed frame was submitted again: %v", fake.submitted)
		}
	})
}

func TestFrameStateErrors(t *testing.T) {
	device, _ := fakeDevice()
	if err := device.endFrame(); err == nil {
		t.Error("endFrame of a closed frame: no error")
	}
	beginMain(t, device)
	if _, err := device.beginFrame(mainView, webgpu.TextureFormatBGRA8Unorm, image.Pt(8, 8)); err == nil {
		t.Error("beginFrame of an open frame: no error")
	}
}
