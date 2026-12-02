package wgpurender

import (
	"errors"
	"image"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

var (
	hostEncoder = NewNative[NativeEncoder](1 << 21)
	hostView    = NewNative[NativeView](1 << 22)
)

var (
	someDevice = NewNative[NativeDevice](1)
	someQueue  = NewNative[NativeQueue](2)
)

func TestNewDeviceChecksItsInputs(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "libwgpu_native.none")
	tests := []struct {
		name   string
		device NativeDevice
		queue  NativeQueue
		format Format
		want   []string
	}{
		{"no device", NativeDevice{}, someQueue, FormatRGBA8Unorm, []string{"device"}},
		{"no queue", someDevice, NativeQueue{}, FormatRGBA8Unorm, []string{"queue"}},
		{"no format", someDevice, someQueue, 0, []string{"format 0"}},
		{"a number that is no format", someDevice, someQueue, Format(9), []string{"format 9"}},
		// What passes the checks goes on to the library.
		{"a library that is not there", someDevice, someQueue, FormatBGRA8Unorm, []string{missing}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, err := NewDevice(test.device, test.queue, test.format, LibraryPath(missing))

			if err == nil || device != nil {
				t.Fatalf("NewDevice = %v, %v; want an error", device, err)
			}
			for _, want := range test.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%v does not say %q", err, want)
				}
			}
		})
	}
}

func TestResizeBoundsTheSize(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		accepted      bool
	}{
		{"one", 1, 1, true},
		{"the largest", 8192, 8192, true},
		{"no width", 0, 4, false},
		{"no height", 4, 0, false},
		{"negative", -1, 4, false},
		{"too wide", 8193, 4, false},
		{"too tall", 4, 8193, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := newEmbeddedDevice(newFakeGPU(), webgpu.TextureFormatBGRA8Unorm)
			resize(t, device, 16, 8)
			want := image.Pt(16, 8)
			if test.accepted {
				want = image.Pt(test.width, test.height)
			}

			err := device.Resize(test.width, test.height)

			if (err == nil) != test.accepted || device.size != want {
				t.Errorf("Resize(%d, %d) = %v and the size is %v, want %v", test.width, test.height, err, device.size, want)
			}
		})
	}
}

func resize(t *testing.T, device *Device, width, height int) {
	t.Helper()
	if err := device.Resize(width, height); err != nil {
		t.Fatal(err)
	}
}

// embedded is a Device on the fake port, sized 64 by 64.
func embedded(t *testing.T) (*Device, *fakeGPU) {
	t.Helper()
	fake := newFakeGPU()
	device := newEmbeddedDevice(fake, webgpu.TextureFormatBGRA8Unorm)
	resize(t, device, 64, 64)
	fake.views[webgpu.TextureView(hostView.raw)] = "H"
	return device, fake
}

func begin(t *testing.T, device *Device) render.Canvas {
	t.Helper()
	canvas, err := device.Begin(hostEncoder, ViewTarget{View: hostView})
	if err != nil {
		t.Fatal(err)
	}
	return canvas
}

func end(t *testing.T, device *Device, drew bool) {
	t.Helper()
	if err := device.End(drew); err != nil {
		t.Fatal(err)
	}
}

// drawnFrame draws one mark on the UI and ends the frame with it.
func drawnFrame(t *testing.T, device *Device) {
	t.Helper()
	mark(begin(t, device), 0)
	end(t, device, true)
}

// lastEncode is what the one End of a frame that did encode put in the host's
// encoder; before is how many there were before it.
func lastEncode(t *testing.T, fake *fakeGPU, before int) hostEncode {
	t.Helper()
	if got := len(fake.encoded) - before; got != 1 {
		t.Fatalf("%d encodes into the host's encoder, want 1", got)
	}
	return fake.encoded[before]
}

// outcome is what one event of the transition table comes to.
type outcome struct {
	// err is part of the error, or empty when there is none.
	err string
	// panics is part of what the event panics with.
	panics string
	phase  framePhase
}

// scene is a device that a row of the table has brought to a state.
type scene struct {
	device *Device
	fake   *fakeGPU
	// canvas is that of the frame begun last, and nil when none was.
	canvas    render.Canvas
	offscreen render.Offscreen
}

func TestFrameTransitions(t *testing.T) {
	states := map[string]func(t *testing.T, on *scene){
		"unsized": func(t *testing.T, on *scene) {},
		"idle":    func(t *testing.T, on *scene) { resize(t, on.device, 64, 64) },
		"open": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			on.canvas = begin(t, on.device)
		},
		"open over a drawn layer": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			drawnFrame(t, on.device)
			on.canvas = begin(t, on.device)
		},
		"encoded": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			on.canvas = begin(t, on.device)
			end(t, on.device, true)
		},
		"open direct": func(t *testing.T, on *scene) { on.canvas = beginMain(t, on.device) },
		"lost idle": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			on.device.checkLost(webgpu.DeviceError{Lost: true})
		},
		"lost encoded": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			drawnFrame(t, on.device)
			on.device.checkLost(webgpu.DeviceError{Lost: true})
		},
		"released": func(t *testing.T, on *scene) {
			resize(t, on.device, 64, 64)
			on.canvas = begin(t, on.device)
			on.device.Release()
		},
	}
	resizeValid := func(on *scene) error { return on.device.Resize(32, 32) }
	resizeInvalid := func(on *scene) error { return on.device.Resize(0, 32) }
	beginEvent := func(on *scene) error { _, err := on.device.Begin(hostEncoder, ViewTarget{View: hostView}); return err }
	noEncoder := func(on *scene) error {
		_, err := on.device.Begin(NativeEncoder{}, ViewTarget{View: hostView})
		return err
	}
	noView := func(on *scene) error { _, err := on.device.Begin(hostEncoder, ViewTarget{}); return err }
	drawOnUI := func(on *scene) error {
		mark(on.canvas, 0)
		mark(on.canvas.Sub(image.Rect(0, 0, 8, 8)), 1)
		return nil
	}
	offscreenWork := func(on *scene) error {
		mark(on.offscreen, 0)
		on.offscreen.ReadPixels()
		on.device.NewOffscreen(4, 4).Release()
		on.device.NewImage(image.NewRGBA(image.Rect(0, 0, 2, 2)))
		return nil
	}
	endDrew := func(on *scene) error { return on.device.End(true) }
	endKept := func(on *scene) error { return on.device.End(false) }
	endFails := func(on *scene) error {
		on.fake.encodeErr = errors.New("refused")
		mark(on.canvas, 0)
		return on.device.End(true)
	}
	release := func(on *scene) error { on.device.Release(); return nil }

	const releasedPanic = "wgpurender: the device is released"
	tests := []struct {
		from, name string
		event      func(on *scene) error
		want       outcome
	}{
		{"idle", "a valid Resize", resizeValid, outcome{phase: phaseIdle}},
		{"open", "a valid Resize", resizeValid, outcome{phase: phaseOpen}},
		{"encoded", "a valid Resize", resizeValid, outcome{phase: phaseEncoded}},
		{"idle", "an invalid Resize", resizeInvalid, outcome{err: "resize", phase: phaseIdle}},
		{"open", "an invalid Resize", resizeInvalid, outcome{err: "resize", phase: phaseOpen}},
		{"encoded", "an invalid Resize", resizeInvalid, outcome{err: "resize", phase: phaseEncoded}},
		{"unsized", "Begin", beginEvent, outcome{err: "Resize", phase: phaseIdle}},
		{"idle", "Begin", beginEvent, outcome{phase: phaseOpen}},
		{"idle", "Begin with no encoder", noEncoder, outcome{err: "encoder", phase: phaseIdle}},
		{"idle", "Begin with no view", noView, outcome{err: "view", phase: phaseIdle}},
		{"encoded", "Begin", beginEvent, outcome{phase: phaseOpen}},
		{"lost idle", "Begin", beginEvent, outcome{err: "lost", phase: phaseIdle}},
		{"lost encoded", "Begin", beginEvent, outcome{err: "lost", phase: phaseEncoded}},
		{"open", "Begin", beginEvent, outcome{err: "a frame is open", phase: phaseOpen}},
		{"open direct", "Begin", beginEvent, outcome{err: "a frame is open", phase: phaseOpen}},
		{"open", "a draw and a Sub", drawOnUI, outcome{phase: phaseOpen}},
		{"open", "offscreen work", offscreenWork, outcome{phase: phaseOpen}},
		{"encoded", "offscreen work", offscreenWork, outcome{phase: phaseEncoded}},
		{"idle", "offscreen work", offscreenWork, outcome{phase: phaseIdle}},
		{"open", "End(true)", endDrew, outcome{phase: phaseEncoded}},
		{"open over a drawn layer", "End(false)", endKept, outcome{phase: phaseEncoded}},
		{"open", "End(false)", endKept, outcome{phase: phaseEncoded}},
		{"open", "an End that fails", endFails, outcome{err: "release the encoder unsubmitted", phase: phaseEncoded}},
		{"open direct", "End", endDrew, outcome{err: "no frame is open", phase: phaseOpen}},
		{"idle", "End", endDrew, outcome{err: "no frame is open", phase: phaseIdle}},
		{"encoded", "End", endDrew, outcome{err: "no frame is open", phase: phaseEncoded}},
		{"open", "endFrame", func(on *scene) error { return on.device.endFrame() },
			outcome{err: "no frame is open", phase: phaseOpen}},
		{"idle", "Release", release, outcome{phase: phaseReleased}},
		{"open", "Release", release, outcome{phase: phaseReleased}},
		{"encoded", "Release", release, outcome{phase: phaseReleased}},
		{"lost encoded", "Release", release, outcome{phase: phaseReleased}},
		{"released", "Resize", resizeValid, outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "Begin", beginEvent, outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "End", endDrew, outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "Release", release, outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "NewOffscreen", func(on *scene) error { on.device.NewOffscreen(4, 4); return nil },
			outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "NewImage", func(on *scene) error { on.device.NewImage(image.NewRGBA(image.Rect(0, 0, 2, 2))); return nil },
			outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "a draw on an offscreen", func(on *scene) error { mark(on.offscreen, 0); return nil },
			outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "ReadPixels", func(on *scene) error { on.offscreen.ReadPixels(); return nil },
			outcome{panics: releasedPanic, phase: phaseReleased}},
		{"released", "a draw on the frame's canvas", drawOnUI, outcome{panics: releasedPanic, phase: phaseReleased}},
		{"encoded", "a draw on the ended canvas", drawOnUI,
			outcome{panics: "wgpurender: the frame of this canvas has ended", phase: phaseEncoded}},
	}
	for _, test := range tests {
		t.Run(test.from+"/"+test.name, func(t *testing.T) {
			fake := newFakeGPU()
			on := &scene{device: newEmbeddedDevice(fake, webgpu.TextureFormatBGRA8Unorm), fake: fake}
			on.offscreen = on.device.NewOffscreen(8, 8)
			states[test.from](t, on)

			var err error
			if test.want.panics != "" {
				expectPanic(t, test.want.panics, func() { err = test.event(on) })
			} else {
				err = test.event(on)
			}

			switch {
			case test.want.err == "" && err != nil:
				t.Errorf("error %v", err)
			case test.want.err != "" && (err == nil || !strings.Contains(err.Error(), test.want.err)):
				t.Errorf("error %v, want one saying %q", err, test.want.err)
			}
			if got := on.device.frame.phase; got != test.want.phase {
				t.Errorf("phase %d, want %d", got, test.want.phase)
			}
		})
	}
}

func TestEndWithDrewDrawsTheLayerThenComposites(t *testing.T) {
	device, fake := embedded(t)
	off := device.NewOffscreen(8, 8) // A
	canvas := begin(t, device)       // the layer is B
	mark(canvas, 0)
	mark(off, 1)

	end(t, device, true)

	work := lastEncode(t, fake, 0)
	if work.encoder != webgpu.CommandEncoder(hostEncoder.raw) {
		t.Errorf("encoder %d, want the host's", work.encoder)
	}
	if got, want := fake.passNames(work.submission), []string{"A 0+1", "B clear 1+1", "H 2+1"}; !slices.Equal(got, want) {
		t.Fatalf("passes %q, want %q", got, want)
	}
	// The frame's work is the host's to submit; the renderer submits the trial.
	if len(fake.submitted) != 0 || len(fake.trialsSubmitted) != 1 {
		t.Errorf("the renderer submitted work of the frame %v and %d trials, want none and 1", fake.submitted, len(fake.trialsSubmitted))
	}
	// The composite is the layer, texel for texel, over the whole view.
	composite := work.passes[2]
	if got := fake.views[fake.binds[composite.runs[0].bind]]; got != "B" {
		t.Errorf("the composite samples %q, want the layer", got)
	}
	want, _ := planImage(image.Pt(64, 64), 0, 0, 1, render.FilterNearest)
	// In clip space: the whole view.
	want.quad = [4]float32{-1, 1, 1, -1}
	if got := work.instances[2]; got != want {
		t.Errorf("the composite instance %+v, want %+v", got, want)
	}
	key := pipelineKey{program: programPicture, format: webgpu.TextureFormatBGRA8Unorm, samples: 1}
	if !slices.Contains(fake.created, key) {
		t.Errorf("pipelines %+v, want one for the host's format", fake.created)
	}
}

func TestADrawnFrameOfNothingClearsTheLayer(t *testing.T) {
	device, fake := embedded(t)
	drawnFrame(t, device)
	begin(t, device)
	before := len(fake.encoded)

	end(t, device, true)

	if got, want := fake.passNames(lastEncode(t, fake, before).submission), []string{"A clear 0+0", "H 0+1"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
}

func TestEndWithoutDrewKeepsTheLayer(t *testing.T) {
	device, fake := embedded(t)
	off := device.NewOffscreen(8, 8) // A, and the layer is B
	drawnFrame(t, device)
	canvas := begin(t, device)
	mark(off, 1)
	canvas.DrawImage(off, 0, 0, 1, render.FilterNearest)
	mark(canvas, 2)
	before := len(fake.encoded)

	end(t, device, false)

	work := lastEncode(t, fake, before)
	if got, want := fake.passNames(work.submission), []string{"A 0+1", "H 1+1"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
	if len(device.frame.mainRuns) != 0 || len(device.frame.mainInstances) != 0 {
		t.Errorf("%d runs and %d instances of the layer are left", len(device.frame.mainRuns), len(device.frame.mainInstances))
	}
	if off.(*offscreen).target.mainSampled {
		t.Error("the offscreen the dropped record sampled is still marked")
	}
	// The next drawn frame holds its own record alone.
	before = len(fake.encoded)
	drawnFrame(t, device)
	if got, want := fake.passNames(lastEncode(t, fake, before).submission), []string{"B clear 0+1", "H 1+1"}; !slices.Equal(got, want) {
		t.Errorf("the next drawn frame: passes %q, want %q", got, want)
	}
}

func TestNoCompositeBeforeTheFirstDrawnFrame(t *testing.T) {
	device, fake := embedded(t)
	keep := func(name string) {
		mark(begin(t, device), 0)
		before := len(fake.encoded)
		end(t, device, false)
		if len(fake.encoded) != before {
			t.Errorf("%s: encoded %q", name, fake.passNames(fake.encoded[before].submission))
		}
	}

	keep("the first frame")
	drawnFrame(t, device)
	if len(fake.encoded) != 1 {
		t.Fatalf("%d encodes after a drawn frame, want 1", len(fake.encoded))
	}
	resize(t, device, 32, 32)
	keep("the first frame of a new size")
}

// targetCount is how many textures newTarget has made.
func targetCount(fake *fakeGPU) int { return fake.names }

// releasedView reports whether view was released.
func releasedView(fake *fakeGPU, view webgpu.TextureView) bool {
	return slices.ContainsFunc(fake.released, func(gone release) bool { return gone.view == view })
}

// layerView is the view of the layer of the open frame.
func layerView(t *testing.T, device *Device) webgpu.TextureView {
	t.Helper()
	if device.frame.main == nil || device.frame.main.view == 0 {
		t.Fatal("no layer")
	}
	return device.frame.main.view
}

func TestBeginRemakesTheLayerOnlyWhenTheSizeChanged(t *testing.T) {
	device, fake := embedded(t)
	begin(t, device)
	first := layerView(t, device)
	end(t, device, true)

	resize(t, device, 64, 64)
	canvas := begin(t, device)
	if targetCount(fake) != 1 || layerView(t, device) != first || canvas.Bounds() != image.Rect(0, 0, 64, 64) {
		t.Fatalf("a Resize to the same size: %d targets, canvas %v", targetCount(fake), canvas.Bounds())
	}
	end(t, device, false)

	resize(t, device, 32, 16)
	if len(fake.released) != 0 || targetCount(fake) != 1 {
		t.Fatalf("a Resize released %v and made %d targets", fake.released, targetCount(fake))
	}
	canvas = begin(t, device)
	second := layerView(t, device)
	if targetCount(fake) != 2 || second == first || canvas.Bounds() != image.Rect(0, 0, 32, 16) {
		t.Fatalf("after a Resize: %d targets, canvas %v", targetCount(fake), canvas.Bounds())
	}
	if releasedView(fake, first) {
		t.Fatal("the old layer was released while the frame before may be pending")
	}
	end(t, device, true)
	begin(t, device)
	if !releasedView(fake, first) || releasedView(fake, second) {
		t.Errorf("released %v, want the old layer alone", fake.released)
	}
}

func TestTheFrameStaysPendingUntilTheNextBegin(t *testing.T) {
	device, fake := embedded(t)
	off, gone := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
	canvas := begin(t, device)
	mark(canvas, 0)
	mark(off, 1)
	gone.Release()
	epoch := device.atlas.epoch
	end(t, device, true)
	work := lastEncode(t, fake, 0)
	reached := work.offset + uint64(len(work.instances))*uint64(instanceSize)

	mark(off, 2)
	off.ReadPixels()

	if len(fake.submitted) != 1 || fake.submitted[0].offset < reached || reached == 0 {
		t.Errorf("the read wrote at %d, and the frame's instances reach %d", fake.submitted[0].offset, reached)
	}
	if len(fake.released) != 0 || device.atlas.epoch != epoch {
		t.Errorf("before the next Begin: released %v, epoch %d, was %d", fake.released, device.atlas.epoch, epoch)
	}
	begin(t, device)
	if device.frame.cursor != 0 || len(device.deferred) != 0 || len(fake.released) == 0 || device.atlas.epoch != epoch+1 {
		t.Errorf("after Begin: cursor %d, %d deferred, %d released, epoch %d, was %d",
			device.frame.cursor, len(device.deferred), len(fake.released), device.atlas.epoch, epoch)
	}
}

func TestAnEndErrorKeepsTheLayerState(t *testing.T) {
	broken := errors.New("validation failed")
	tests := []struct {
		name   string
		drawn  bool
		before layerState
	}{
		{"a blank layer", false, layerBlank},
		{"a drawn layer", true, layerDrawn},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			if test.drawn {
				drawnFrame(t, device)
			}
			mark(begin(t, device), 0)
			released := len(fake.released)
			fake.encodeErr = broken

			err := device.End(true)

			if !errors.Is(err, broken) || !strings.Contains(err.Error(), "release the encoder unsubmitted") {
				t.Errorf("End: %v", err)
			}
			if device.layer.state != test.before {
				t.Errorf("layer state %d, want %d", device.layer.state, test.before)
			}
			if len(fake.released) != released || len(device.frame.mainRuns) != 0 {
				t.Errorf("released %v, %d runs left", fake.released[released:], len(device.frame.mainRuns))
			}
			fake.encodeErr = nil
			before := len(fake.encoded)
			begin(t, device)
			end(t, device, false)
			if got := len(fake.encoded) - before; got != map[bool]int{false: 0, true: 1}[test.drawn] {
				t.Errorf("the frame after composited %d times", got)
			}
		})
	}
}

func TestLossDropsTheLayer(t *testing.T) {
	device, fake := embedded(t)
	begin(t, device)
	view := layerView(t, device)
	end(t, device, true)
	mark(begin(t, device), 0)
	fake.encodeErr = webgpu.DeviceError{Lost: true}

	err := device.End(true)

	if !errors.Is(err, errDeviceLost) {
		t.Errorf("End: %v, want %v", err, errDeviceLost)
	}
	if device.layer.state != layerNone || !releasedView(fake, view) {
		t.Errorf("layer state %d, released %v", device.layer.state, fake.released)
	}
	if _, err := device.Begin(hostEncoder, ViewTarget{View: hostView}); !errors.Is(err, errDeviceLost) {
		t.Errorf("Begin: %v, want %v", err, errDeviceLost)
	}
}

// A layer that cannot be made leaves the device as it was.
func TestABeginWhoseLayerFailsStartsNoFrame(t *testing.T) {
	tests := []struct {
		name string
		fail error
		want error
	}{
		{"refused", errors.New("out of memory"), nil},
		{"lost", webgpu.DeviceError{Lost: true}, errDeviceLost},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			fake.targetErr = test.fail

			_, err := device.Begin(hostEncoder, ViewTarget{View: hostView})

			want := test.want
			if want == nil {
				want = test.fail
			}
			if !errors.Is(err, want) || device.frame.phase != phaseIdle || device.layer.state != layerNone {
				t.Errorf("Begin: %v, phase %d, layer state %d", err, device.frame.phase, device.layer.state)
			}
		})
	}
}

func TestReleaseFreesTheLayerAndTheReferences(t *testing.T) {
	tests := []struct {
		name string
		// open leaves a frame open.
		open bool
	}{{"between frames", false}, {"in the middle of a frame", true}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			begin(t, device)
			view := layerView(t, device)
			end(t, device, true)
			if test.open {
				mark(begin(t, device), 0)
			}

			device.Release()

			if !releasedView(fake, view) || device.layer.state != layerNone {
				t.Errorf("released %v, layer state %d", fake.released, device.layer.state)
			}
			if !slices.ContainsFunc(fake.released, func(gone release) bool { return gone.buffer != 0 }) {
				t.Errorf("the instance buffer was not released: %v", fake.released)
			}
			if fake.disowned != 1 || fake.closed != 1 || len(device.deferred) != 0 || len(device.frame.mainRuns) != 0 {
				t.Errorf("disowned %d, closed %d, %d deferred, %d runs", fake.disowned, fake.closed, len(device.deferred), len(device.frame.mainRuns))
			}
		})
	}
}

// The design had Begin end the epoch and release what is deferred whatever was
// recorded. What a program draws on an offscreen after End, and does not read,
// is still recorded then: its pass would name a view that is gone, and a page
// of the atlas that the next frame may write over.
func TestBeginSubmitsWhatWasDrawnSinceEndBeforeItReleases(t *testing.T) {
	device, fake := embedded(t)
	off, gone := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8) // A, B
	drawnFrame(t, device)
	mark(gone, 1)
	gone.Release()
	mark(off, 2)
	released := len(fake.released)
	submitted := -1
	fake.onRelease = func() {
		if submitted < 0 {
			submitted = len(fake.submitted)
		}
	}

	begin(t, device)

	if len(fake.submitted) != 1 {
		t.Fatalf("%d submissions at Begin, want the pending passes", len(fake.submitted))
	}
	// The layer was made after A and B.
	if got, want := fake.passNames(fake.submitted[0]), []string{"B 0+1", "A 1+1"}; !slices.Equal(got, want) {
		t.Errorf("passes %q, want %q", got, want)
	}
	if len(fake.released) == released || submitted != 1 {
		t.Errorf("released %v; %d submissions before the first release, want 1", fake.released[released:], submitted)
	}
	// What Begin submitted is gone, so the new frame writes from the start.
	if device.frame.cursor != 0 {
		t.Errorf("the cursor is %d after Begin, want 0", device.frame.cursor)
	}
	before := len(fake.encoded)
	end(t, device, false)
	if got, want := fake.passNames(lastEncode(t, fake, before).submission), []string{"H 0+1"}; !slices.Equal(got, want) {
		t.Errorf("the next frame: passes %q, want %q", got, want)
	}
}

// What is wrong with a view stays in an encoder until it is finished, which End
// does not do to the host's. So a frame that composites is tried out on the view
// first.
func TestOnlyAFrameThatCompositesTriesTheViewOutFirst(t *testing.T) {
	tests := []struct {
		name string
		// before is whether a frame drew before the one under test.
		before, drew bool
		tried        bool
	}{
		{"the first frame draws", false, true, true},
		{"a later frame draws", true, true, true},
		{"a frame that does not draw keeps the UI", true, false, true},
		{"nothing was ever drawn", false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			off := device.NewOffscreen(8, 8)
			if test.before {
				drawnFrame(t, device)
			}
			canvas := begin(t, device)
			mark(off, 1)
			mark(canvas, 2)
			tried, submits, encoded := len(fake.tried), len(fake.trialsSubmitted), len(fake.encoded)

			end(t, device, test.drew)

			want := map[bool]int{false: 0, true: 1}[test.tried]
			if len(fake.tried)-tried != want || len(fake.trialsSubmitted)-submits != want {
				t.Fatalf("tried out %d times and submitted %d trials, want %d of each",
					len(fake.tried)-tried, len(fake.trialsSubmitted)-submits, want)
			}
			if !test.tried {
				return
			}
			// The view and the pipeline of the composite as it then goes to the
			// host's encoder, and submitted before anything goes there.
			trial, submit, work := fake.tried[tried], fake.trialsSubmitted[submits], lastEncode(t, fake, encoded)
			composite := work.passes[len(work.passes)-1]
			if trial.before != encoded || submit.before != encoded {
				t.Errorf("%d and %d encodes into the host's encoder before the trial and its submit, want %d",
					trial.before, submit.before, encoded)
			}
			if trial.view != webgpu.TextureView(hostView.raw) || trial.pipeline != composite.runs[0].pipeline {
				t.Errorf("tried out view %d with pipeline %d, want the composite's %+v", trial.view, trial.pipeline, composite)
			}
			if submit.commands != trial.commands || submit.commands == 0 {
				t.Errorf("submitted the commands %d, the trial made %d", submit.commands, trial.commands)
			}
			// No work of the frame is the renderer's to submit.
			if len(fake.submitted) != 0 {
				t.Errorf("the renderer submitted work of the frame: %v", fake.submitted)
			}
		})
	}
}

func TestARefusedViewLeavesTheHostEncoderUntouched(t *testing.T) {
	refused := errors.New("incompatible color attachments")
	tests := []struct {
		name         string
		before, drew bool
		layer        layerState
	}{
		{"a blank layer, drawing", false, true, layerBlank},
		{"a drawn layer, drawing", true, true, layerDrawn},
		{"a drawn layer, keeping it", true, false, layerDrawn},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fake := embedded(t)
			off, gone := device.NewOffscreen(8, 8), device.NewOffscreen(8, 8)
			if test.before {
				drawnFrame(t, device)
			}
			canvas := begin(t, device)
			mark(off, 1)
			canvas.DrawImage(off, 0, 0, 1, render.FilterNearest)
			gone.Release()
			encoded, released, epoch := len(fake.encoded), len(fake.released), device.atlas.epoch
			submits := len(fake.trialsSubmitted)
			cursor := device.frame.cursor
			fake.trialErr = refused

			err := device.End(test.drew)

			if !errors.Is(err, refused) || !strings.Contains(err.Error(), "the encoder was not touched") ||
				strings.Contains(err.Error(), "unsubmitted") {
				t.Errorf("End: %v", err)
			}
			if len(fake.encoded) != encoded || len(fake.submitted) != 0 {
				t.Errorf("%d encodes into the host's encoder and %d submits", len(fake.encoded)-encoded, len(fake.submitted))
			}
			if len(fake.trialsSubmitted) != submits {
				t.Errorf("a refused trial was submitted")
			}
			if device.frame.phase != phaseEncoded || device.layer.state != test.layer || device.frame.cursor != cursor {
				t.Errorf("phase %d, layer state %d, cursor %d", device.frame.phase, device.layer.state, device.frame.cursor)
			}
			if len(device.frame.mainRuns) != 0 || len(device.frame.offscreenPasses) != 0 || off.(*offscreen).target.mainSampled {
				t.Errorf("%d runs and %d offscreen passes are left", len(device.frame.mainRuns), len(device.frame.offscreenPasses))
			}
			if len(fake.released) != released || device.atlas.epoch != epoch {
				t.Errorf("released %v, epoch %d, was %d", fake.released[released:], device.atlas.epoch, epoch)
			}
			expectPanic(t, "wgpurender: the frame of this canvas has ended", func() { mark(canvas, 0) })
			// The next frame goes on, with the layer as it was.
			fake.trialErr = nil
			begin(t, device)
			end(t, device, false)
			if got := len(fake.encoded) - encoded; got != map[layerState]int{layerBlank: 0, layerDrawn: 1}[test.layer] {
				t.Errorf("the frame after encoded %d times", got)
			}
		})
	}
}

func TestALossFoundByTheTrialLosesTheDevice(t *testing.T) {
	device, fake := embedded(t)
	begin(t, device)
	fake.trialErr = webgpu.DeviceError{Lost: true}

	err := device.End(true)

	if !errors.Is(err, errDeviceLost) || !strings.Contains(err.Error(), "the encoder was not touched") {
		t.Errorf("End: %v", err)
	}
	if device.layer.state != layerNone || len(fake.encoded) != 0 || len(fake.trialsSubmitted) != 0 {
		t.Errorf("layer state %d, %d encodes, %d trials submitted", device.layer.state, len(fake.encoded), len(fake.trialsSubmitted))
	}
}

func TestATrialThatCannotBeSubmittedLeavesTheHostEncoderUntouched(t *testing.T) {
	device, fake := embedded(t)
	mark(begin(t, device), 0)
	broken := errors.New("submit refused")
	fake.trialSubmitErr = broken

	err := device.End(true)

	if !errors.Is(err, broken) || !strings.Contains(err.Error(), "the encoder was not touched") {
		t.Errorf("End: %v", err)
	}
	if len(fake.encoded) != 0 || device.layer.state != layerBlank {
		t.Errorf("%d encodes, layer state %d", len(fake.encoded), device.layer.state)
	}
}
