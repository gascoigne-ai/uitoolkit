//go:build linux && (amd64 || arm64)

package window

import (
	"context"
	"errors"
	"image"
	"image/color"
	"log"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11test"
)

// The live tests open windows on the X server DISPLAY names, which is Xvfb in
// make check, with no window manager. They skip without wgpu-native, a display
// or libXtst, unless webgputest.RequiredVariable asks for them.

// keycodes of an evdev server (testdata/xkb-keycodes.txt).
const (
	liveKeyA       = 38
	liveKeyEqual   = 21
	liveKeyShift   = 50
	liveKeyControl = 37
)

// liveTicks is how many ticks a live test waits for the server, ten seconds of
// them, before it fails.
const liveTicks = 600

// holdServer keeps a connection to the server open while the tests run. Xvfb,
// as xvfb-run starts it, resets when its last client leaves, as between two
// tests, and refuses a connection made meanwhile. The tests of other packages
// share the server, so it may be resetting when these start: the connection is
// tried for a while. Without a server or libXtst the tests that need one say so
// themselves.
func holdServer() (release func()) {
	if os.Getenv("DISPLAY") == "" {
		return func() {}
	}
	const tries, pause = 100, 100 * time.Millisecond
	for range tries {
		if held, err := x11test.Open(); err == nil {
			return held.Close
		}
		time.Sleep(pause)
	}
	log.Print("no connection to the X server to hold")
	return func() {}
}

func skipOrFail(t *testing.T, what string, err error) {
	t.Helper()
	if os.Getenv(webgputest.RequiredVariable) == "1" {
		t.Fatalf("%s=1: %s: %v", webgputest.RequiredVariable, what, err)
	}
	t.Skipf("%s: %v", what, err)
}

type liveWindow struct {
	*Window
	t      *testing.T
	server *x11test.Server
	id     uint64
}

// openLive makes a window of 320 by 240 and the second connection that works
// on it.
func openLive(t *testing.T, opts ...Option) liveWindow {
	t.Helper()
	path := os.Getenv(webgputest.LibraryVariable)
	if _, err := webgpu.Load(path); err != nil {
		skipOrFail(t, "no wgpu-native (run make wgpu-native)", err)
	}
	if os.Getenv("DISPLAY") == "" {
		skipOrFail(t, "no display (run under xvfb-run)", errors.New("DISPLAY is not set"))
	}
	probe, err := x11.Connect()
	if err != nil {
		skipOrFail(t, "no X server", err)
	}
	probe.Close()
	server, err := x11test.Open()
	if err != nil {
		skipOrFail(t, "no XTEST", err)
	}
	t.Cleanup(server.Close)
	made, err := New(append([]Option{Title("live test"), Size(320, 240), Resizable(), LibraryPath(path)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(made.Close)
	_, id := made.platform.(*x11Platform).conn.Handles()
	// The tests before this one may have left the pointer or a key anywhere.
	server.Move(1000, 1000)
	return liveWindow{Window: made, t: t, server: server, id: id}
}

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

var (
	errTimedOut = errors.New("the test waited too long for the X server")
	errDone     = errors.New("the test is done")
)

// step is one thing done to a window, and how the test knows it has arrived.
// until is given the input of each tick, with what was typed and how far the
// wheel moved since the step began.
type step struct {
	name  string
	do    func()
	until func(render.InputState) bool
}

// runSteps runs the steps in the window, one after the other, and then ends Run.
func (window liveWindow) runSteps(host *liveHost, steps ...step) {
	t := window.t
	t.Helper()
	current, started := 0, false
	var typed []rune
	var wheelX, wheelY float64
	var last render.InputState
	host.window = window
	host.update = func() error {
		if current == len(steps) {
			return errDone
		}
		if !started {
			steps[current].do()
			started, typed, wheelX, wheelY = true, nil, 0, 0
			return nil
		}
		last = window.ReadInput()
		typed = append(typed, last.Typed...)
		wheelX, wheelY = wheelX+last.WheelX, wheelY+last.WheelY
		state := last
		state.Typed, state.WheelX, state.WheelY = typed, wheelX, wheelY
		if steps[current].until(state) {
			current, started = current+1, false
		}
		return nil
	}
	if err := window.Run(host); !errors.Is(err, errDone) {
		name := "after the last step"
		if current < len(steps) {
			name = steps[current].name
		}
		t.Fatalf("%s: Run returned %v; the last input was %+v, typed %q", name, err, last, string(typed))
	}
}

// focused is the step that waits for the window to be on screen and gives it the
// keyboard.
func (window liveWindow) focused() []step {
	waited := 0
	return []step{
		{"the window is on screen", func() {}, func(render.InputState) bool { return window.phase == phaseShown }},
		{"the focus arrives", func() { window.server.Focus(window.id) },
			// The server's focus events take a few turns.
			func(render.InputState) bool { waited++; return waited > 5 }},
	}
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

func TestXTestKeyReachesReadInput(t *testing.T) {
	window := openLive(t)
	server := window.server
	steps := append(window.focused(),
		step{"A goes down, types and is held",
			func() { server.Key(liveKeyA, true) },
			func(state render.InputState) bool {
				return ticksOf(state, render.KeyA) >= 3 && string(state.Typed) == "a"
			}},
		step{"A goes up",
			func() { server.Key(liveKeyA, false) },
			func(state render.InputState) bool { return len(state.Down) == 0 }},
		step{"Shift+A types A",
			func() {
				server.Key(liveKeyShift, true)
				server.Key(liveKeyA, true)
				server.Key(liveKeyA, false)
				server.Key(liveKeyShift, false)
			},
			func(state render.InputState) bool { return string(state.Typed) == "A" && len(state.Down) == 0 }},
	)
	var chordTyped []rune
	waited := 0
	steps = append(steps,
		step{"Control+= is held and types nothing",
			func() {
				server.Key(liveKeyControl, true)
				server.Key(liveKeyEqual, true)
			},
			func(state render.InputState) bool {
				chordTyped = state.Typed
				if isDown(state, render.KeyEqual) && isDown(state, render.KeyControl) {
					waited++
				}
				return waited > 5
			}},
		step{"the chord goes up",
			func() {
				server.Key(liveKeyEqual, false)
				server.Key(liveKeyControl, false)
			},
			func(state render.InputState) bool { return len(state.Down) == 0 }},
		step{"the pointer moves",
			func() { server.Move(50, 60) },
			func(state render.InputState) bool { return state.X == 50 && state.Y == 60 }},
		step{"the pointer leaves the window",
			func() { server.Move(700, 500) },
			func(state render.InputState) bool { return state.X == 700 && state.Y == 500 }},
		step{"a button goes down",
			func() { server.Move(10, 20); server.Button(3, true) },
			func(state render.InputState) bool {
				return state.Buttons == render.MouseRight && state.X == 10 && state.Y == 20
			}},
		step{"the button goes up",
			func() { server.Button(3, false) },
			func(state render.InputState) bool { return state.Buttons == 0 }},
		step{"two steps of the wheel",
			func() {
				for range 2 {
					server.Button(4, true)
					server.Button(4, false)
				}
			},
			func(state render.InputState) bool { return state.WheelY == 2 && state.WheelX == 0 }},
		step{"a key is held",
			func() { server.Key(liveKeyA, true) },
			func(state render.InputState) bool { return ticksOf(state, render.KeyA) >= 2 }},
		step{"the focus goes, which releases the key",
			func() { server.Unfocus() },
			func(state render.InputState) bool { return !isDown(state, render.KeyA) }},
	)

	window.runSteps(&liveHost{}, steps...)

	server.Key(liveKeyA, false)
	if len(chordTyped) != 0 {
		t.Errorf("Control+= typed %q", string(chordTyped))
	}
}

// Dead keys, compose and what an input method commits need the locale of the
// user, which a Go program has not set by itself: TestMain gives the tests
// C.UTF-8, as a user's environment names a locale. In the C locale a dead key
// composes only what Latin-1 has.
func TestADeadKeyComposesTheNextCharacter(t *testing.T) {
	// <ZEHA>, which has no keysym on an evdev server.
	const spare, deadAcute, keyE, keyC = 93, 0xfe51, 26, 54
	tests := []struct {
		name    string
		keycode uint32
		want    string
	}{
		{"a letter of Latin-1", keyE, "é"},
		{"a letter past Latin-1", keyC, "ć"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			window := openLive(t)
			t.Cleanup(func() { window.server.Bind(spare, 0) })
			// Bound while the window is open, as when the layout changes.
			steps := append(window.focused(), step{"a dead key then a letter",
				func() {
					window.server.Bind(spare, deadAcute)
					for _, keycode := range []uint32{spare, test.keycode} {
						window.server.Key(keycode, true)
						window.server.Key(keycode, false)
					}
				},
				func(state render.InputState) bool { return string(state.Typed) == test.want && len(state.Down) == 0 }})

			window.runSteps(&liveHost{}, steps...)
		})
	}
}

func TestTheOptionsReachTheWindowManager(t *testing.T) {
	tests := []struct {
		name      string
		resources string
		opts      []Option
		pixels    image.Point
		fixed     bool
	}{
		{"resizable", "", nil, image.Pt(320, 240), false},
		{"a fixed size at the scale of Xft.dpi", "Xft.dpi:\t144\n", []Option{fixedSize(300, 201)},
			image.Pt(450, 302), true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setup, err := x11test.Open()
			if err != nil {
				skipOrFail(t, "no XTEST", err)
			}
			// The server of xvfb-run starts with no resources.
			setup.SetResources(test.resources)
			t.Cleanup(func() {
				setup.SetResources("")
				setup.Close()
			})
			window := openLive(t, test.opts...)

			title := window.server.Title(window.id)
			width, height := window.server.Size(window.id)
			minWidth, minHeight, maxWidth, maxHeight := window.server.SizeLimits(window.id)

			if title != "live test" {
				t.Errorf("title %q", title)
			}
			if got := image.Pt(width, height); got != test.pixels || window.pixels != test.pixels {
				t.Errorf("the window is %v and is held to be %v, want %v", got, window.pixels, test.pixels)
			}
			limits, want := [4]int{minWidth, minHeight, maxWidth, maxHeight}, [4]int{}
			if test.fixed {
				want = [4]int{test.pixels.X, test.pixels.Y, test.pixels.X, test.pixels.Y}
			}
			if limits != want {
				t.Errorf("size limits %v, want %v", limits, want)
			}
		})
	}
}

// fixedSize is Size without the Resizable that openLive asks for.
func fixedSize(width, height int) Option {
	return func(asked *settings) { asked.width, asked.height, asked.resizable = width, height, false }
}

func TestWMDeleteEndsRun(t *testing.T) {
	window := openLive(t)
	host := &liveHost{}
	host.update = func() error {
		if host.ticks == 10 {
			window.server.AskToClose(window.id)
		}
		return nil
	}

	if err := window.Run(host); err != nil {
		t.Errorf("Run: %v", err)
	}
	if host.draws == 0 {
		t.Error("no frame was drawn")
	}
}

func TestAMinimizedWindowTicksWithoutDrawing(t *testing.T) {
	window := openLive(t)
	host := &liveHost{}
	hiddenTicks, drawsWhenHidden, drawsLater := 0, 0, 0
	window.runSteps(host,
		step{"on screen", func() {}, func(render.InputState) bool { return host.draws > 2 }},
		step{"off screen", func() { window.server.Unmap(window.id) }, func(render.InputState) bool {
			if window.phase != phaseHidden {
				return false
			}
			if hiddenTicks++; hiddenTicks == 1 {
				drawsWhenHidden = host.draws
			}
			drawsLater = host.draws
			return hiddenTicks > 20
		}},
		step{"back", func() { window.server.Map(window.id) },
			func(render.InputState) bool { return host.draws > drawsLater+2 }},
	)

	if drawsLater != drawsWhenHidden {
		t.Errorf("%d frames drawn while the window was off screen", drawsLater-drawsWhenHidden)
	}
}

// frameReader reads back the textures of the surface, between the submit of
// their frame and the present.
type frameReader struct {
	t      *testing.T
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
		t.Fatal(err)
	}
	defer library.ReleaseBuffer(buffer)
	encoder, err := library.CreateCommandEncoder(native.device)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandEncoder(encoder)
	library.CopyTextureToBuffer(encoder, texture, buffer, webgpu.CopyRegion{
		Width: uint32(size.X), Height: uint32(size.Y), BytesPerRow: uint32(padded),
	})
	commands, err := library.Finish(encoder)
	if err != nil {
		t.Fatal(err)
	}
	defer library.ReleaseCommandBuffer(commands)
	if err := native.reported(); err != nil {
		t.Fatal(err)
	}
	library.Submit(native.queue, commands)
	data, err := library.MapRead(context.Background(), native.device, buffer, 0, length)
	if err != nil {
		t.Fatal(err)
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

// A frame of the window is what an offscreen of its device draws, over opaque
// black, byte for byte; a frame the host draws nothing new for is the last UI.
func TestWindowPresentsWhatAnOffscreenDraws(t *testing.T) {
	reader := &frameReader{t: t}
	window := openLive(t, captured(reader))
	reader.window = window.Window
	offscreen := window.Device().NewOffscreen(320, 240)
	liveScene(offscreen)
	want := offscreen.ReadPixels()
	offscreen.Release()
	// The colors of the offscreen are premultiplied: over black they stay.
	for i := 3; i < len(want.Pix); i += 4 {
		want.Pix[i] = 255
	}
	host := &liveHost{}
	host.draw = func(screen render.Canvas) bool {
		if host.draws > 1 {
			// Drawn on the canvas and reported as nothing new, so never shown.
			screen.FillRect(box(0, 0, 320, 240), color.RGBA{255, 0, 255, 255})
			return false
		}
		liveScene(screen)
		return true
	}
	host.update = func() error {
		if len(reader.frames) >= 4 {
			return errDone
		}
		return nil
	}

	if err := window.Run(host); !errors.Is(err, errDone) {
		t.Fatalf("Run: %v", err)
	}

	if host.size != image.Pt(320, 240) {
		t.Fatalf("the canvas is %v", host.size)
	}
	for number, got := range reader.frames {
		if got.Rect != want.Rect || !slices.Equal(got.Pix, want.Pix) {
			differ := 0
			for i := range min(len(got.Pix), len(want.Pix)) {
				if got.Pix[i] != want.Pix[i] {
					differ++
				}
			}
			t.Errorf("frame %d is %v with %d bytes unlike the offscreen's", number, got.Rect, differ)
		}
	}
}

// wait polls the window system until done, outside Run.
func (window liveWindow) wait(what string, done func([]event) bool) {
	window.t.Helper()
	for range liveTicks {
		if done(window.platform.poll(tickPeriod, nil)) {
			return
		}
	}
	window.t.Fatalf("%s: %v", what, errTimedOut)
}

// A window resized before the surface is configured again, which Run cannot be
// made to do for certain, so the surface is driven by hand.
func TestResizeWithoutReconfigureRecovers(t *testing.T) {
	reader := &frameReader{t: t}
	window := openLive(t, captured(reader))
	reader.window = window.Window
	surface := window.presenter
	window.platform.show()
	window.wait("the window is on screen", func(happened []event) bool {
		return slices.Contains(happened, event(phaseEvent{kind: eventMapped}))
	})
	draws := 0
	draw := func(screen render.Canvas) bool {
		draws++
		screen.FillRect(box(0, 0, 8, 8), color.RGBA{255, 255, 255, 255})
		return true
	}
	frame := func() webgpu.SurfaceAction {
		t.Helper()
		action, err := surface.acquire()
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		if action == webgpu.SurfaceDraw || action == webgpu.SurfaceDrawThenReconfigure {
			if err := surface.present(draw); err != nil {
				t.Fatalf("present: %v", err)
			}
		}
		return action
	}
	if err := surface.configure(image.Pt(320, 240)); err != nil {
		t.Fatal(err)
	}
	if action := frame(); action != webgpu.SurfaceDraw {
		t.Fatalf("the first frame: action %d", action)
	}

	window.server.Resize(window.id, 400, 300)
	var seen []webgpu.SurfaceAction
	// A swapchain may hand out a few more images before it says it is stale.
	for range 5 {
		seen = append(seen, frame())
		if last := seen[len(seen)-1]; last != webgpu.SurfaceDraw {
			break
		}
	}
	stale := seen[len(seen)-1]
	if stale != webgpu.SurfaceReconfigureThenSkip && stale != webgpu.SurfaceDrawThenReconfigure {
		t.Errorf("after a resize the actions were %v, want one that says Outdated or Suboptimal", seen)
	}
	t.Logf("actions of the stale surface: %v (draw %d, draw then reconfigure %d, reconfigure then skip %d)",
		seen, webgpu.SurfaceDraw, webgpu.SurfaceDrawThenReconfigure, webgpu.SurfaceReconfigureThenSkip)
	drawsBefore := draws
	if err := surface.configure(image.Pt(400, 300)); err != nil {
		t.Fatalf("configure again: %v", err)
	}
	if draws != drawsBefore {
		t.Error("configuring drew")
	}
	if action := frame(); action != webgpu.SurfaceDraw {
		t.Errorf("the frame after: action %d, want a draw", action)
	}
	if last := reader.frames[len(reader.frames)-1]; last.Rect.Max != image.Pt(400, 300) {
		t.Errorf("the frame after is %v, want 400x300", last.Rect.Max)
	}
}

func TestRunFollowsAResize(t *testing.T) {
	reader := &frameReader{t: t}
	window := openLive(t, captured(reader))
	reader.window = window.Window
	host := &liveHost{draw: func(screen render.Canvas) bool {
		screen.FillRect(box(0, 0, 4000, 4000), color.RGBA{0, 128, 0, 255})
		return true
	}}
	sizes := []image.Point{{400, 300}, {200, 120}, {640, 480}, {321, 241}}
	var steps []step
	for _, size := range sizes {
		steps = append(steps, step{size.String(),
			func() { window.server.Resize(window.id, size.X, size.Y) },
			func(render.InputState) bool {
				if len(reader.frames) == 0 || host.size != size {
					return false
				}
				last := reader.frames[len(reader.frames)-1]
				return last.Rect.Max == size && last.RGBAAt(size.X-1, size.Y-1) == color.RGBA{0, 128, 0, 255}
			}})
	}

	window.runSteps(host, steps...)
}

// wgpu-native ends the process when a surface whose window is gone is
// configured. The window is destroyed in Update, so the frame of that turn runs
// before anything has told the loop.
func TestDestroyedWindowEndsRunWithAnError(t *testing.T) {
	tests := []struct {
		name string
		// reconfigure makes the frame of that turn configure the surface.
		reconfigure bool
	}{
		{"with the surface as it is", false},
		{"with a reconfigure owed", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			window := openLive(t)
			host := &liveHost{draw: func(render.Canvas) bool { return true }}
			host.update = func() error {
				if host.ticks == 20 {
					window.server.Destroy(window.id)
					if test.reconfigure {
						window.configured = image.Point{}
					}
				}
				return nil
			}

			err := window.Run(host)

			if err == nil || errors.Is(err, errTimedOut) {
				t.Fatalf("Run returned %v, want an error of the window", err)
			}
			t.Log(err)
			window.Close()
		})
	}
}

func TestALostConnectionEndsRunWithAnError(t *testing.T) {
	window := openLive(t)
	host := &liveHost{draw: func(render.Canvas) bool { return true }}
	host.update = func() error {
		if host.ticks == 20 {
			window.server.Kill(window.id)
		}
		return nil
	}

	err := window.Run(host)

	if err == nil || errors.Is(err, errTimedOut) {
		t.Fatalf("Run returned %v, want an error of the connection", err)
	}
	t.Log(err)
	window.Close()
}

func TestNewWithoutADisplayFails(t *testing.T) {
	if _, err := x11.Connect(); err != nil && os.Getenv("DISPLAY") != "" {
		skipOrFail(t, "no X server", err)
	}
	t.Setenv("DISPLAY", "")

	made, err := New()

	if err == nil {
		made.Close()
		t.Fatal("New made a window with no display")
	}
}
