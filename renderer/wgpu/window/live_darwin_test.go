//go:build darwin && (amd64 || arm64)

package wgpuwindow

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoatest"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// The live tests open windows on the screen of whoever runs them, small ones
// and for a moment each. They post events to the queue of their own process
// only. They skip without wgpu-native, unless webgputest.RequiredVariable asks
// for them.

// mainThread is what the tests have the main thread run: AppKit is used from it
// only, and the tests run on other goroutines.
var mainThread = make(chan func())

// runSuite runs the tests on a goroutine of their own while the main one, which
// init keeps on the main thread, runs what they hand it.
func runSuite(suite *testing.M) int {
	done := make(chan int)
	go func() { done <- suite.Run() }()
	for {
		select {
		case run := <-mainThread:
			run()
		case code := <-done:
			return code
		}
	}
}

// liveDeadline is how long one test may hold the main thread. A window stuck in
// a loop of AppKit ends the tests, and so the process and its windows.
const liveDeadline = time.Minute

// onMain runs run on the main thread. run reports with t.Error and returns:
// t.Fatal and t.Skip would end the main goroutine.
func onMain(run func()) {
	finished := make(chan struct{})
	mainThread <- func() {
		defer close(finished)
		watchdog := time.AfterFunc(liveDeadline, func() { panic("a live test held the main thread too long") })
		defer watchdog.Stop()
		run()
	}
	<-finished
}

// liveTicks is how many ticks a live test waits for AppKit, ten seconds of
// them, before it fails.
const liveTicks = 600

var errTimedOut = errors.New("the test waited too long for AppKit")

type liveWindow struct {
	*Window
	t  *testing.T
	id uintptr
}

// liveConfig is the resizable window of 320 by 240 points the live tests open.
func liveConfig(extra ...window.Option) window.Config {
	return window.NewConfig(append([]window.Option{window.Title("uitoolkit test"), window.Size(320, 240), window.Resizable()}, extra...)...)
}

// withWindow runs run on the main thread with a window of 320 by 240 points.
func withWindow(t *testing.T, run func(liveWindow), opts ...Option) {
	t.Helper()
	withConfig(t, liveConfig(), run, opts...)
}

// withConfig is withWindow with the window config asks for.
func withConfig(t *testing.T, config window.Config, run func(liveWindow), opts ...Option) {
	t.Helper()
	required := os.Getenv(webgputest.RequiredVariable) == "1"
	var made *Window
	var err error
	onMain(func() {
		opts = append([]Option{LibraryPath(os.Getenv(webgputest.LibraryVariable))}, opts...)
		made, err = New(config, opts...)
		if err != nil {
			return
		}
		defer made.Close()
		conn := made.platform.(*cocoaPlatform).conn
		run(liveWindow{Window: made, t: t, id: conn.Handle()})
	})
	if err != nil {
		if required {
			t.Fatalf("%s=1: %v", webgputest.RequiredVariable, err)
		}
		t.Skipf("no window with wgpu-native: %v", err)
	}
}

// pixelsOf is a length in points in pixels of the window.
func (window liveWindow) pixelsOf(points int) int {
	return int(float64(points) * cocoatest.BackingScale(window.id))
}

// run runs the window until host.update says it is done.
func (window liveWindow) runUntilDone(host *liveHost) {
	window.t.Helper()
	if err := window.Run(host); !errors.Is(err, errDone) {
		window.t.Errorf("Run returned %v", err)
	}
}

// step is declared with the shared helpers. runSteps runs the steps in the
// window, one after the other, and then ends Run.
func (window liveWindow) runSteps(host *liveHost, steps ...step) {
	t := window.t
	t.Helper()
	current, started, waited := 0, false, 0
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
			started, typed, wheelX, wheelY, waited = true, nil, 0, 0, 0
			return nil
		}
		last = window.ReadInput()
		typed = append(typed, last.Typed...)
		wheelX, wheelY = wheelX+last.WheelX, wheelY+last.WheelY
		state := last
		state.Typed, state.WheelX, state.WheelY = typed, wheelX, wheelY
		if steps[current].until(state) {
			current, started = current+1, false
			return nil
		}
		if waited++; waited > liveTicks {
			return errTimedOut
		}
		return nil
	}
	if err := window.Run(host); !errors.Is(err, errDone) {
		name := "after the last step"
		if current < len(steps) {
			name = steps[current].name
		}
		t.Errorf("%s: Run returned %v; the last input was %+v, typed %q", name, err, last, string(typed))
	}
}

// focused is the step that waits for the window to be on screen with the
// keyboard, which posted key events need.
func (window liveWindow) focused() step {
	waited := 0
	return step{"the window has the keyboard", func() {},
		// A few ticks more, for what AppKit still has to say about the window.
		func(render.InputState) bool {
			if window.phase == phaseShown && cocoatest.IsKey(window.id) {
				waited++
			}
			return waited > 5
		}}
}

func (window liveWindow) post(kind cocoatest.EventType, code uint16, flags uint64, characters string, repeat bool) {
	cocoatest.PostKey(window.id, cocoatest.KeyEvent{
		Type: kind, Code: code, Flags: flags, Characters: characters, IgnoringModifiers: characters, Repeat: repeat,
	})
}

func TestNewOffTheMainThreadFails(t *testing.T) {
	made, err := New(window.NewConfig())

	if made != nil || err == nil || !strings.Contains(err.Error(), "main thread") {
		t.Errorf("New off the main thread returned %v, %v", made, err)
	}
}

// A frame of the window is what an offscreen of its device draws, over opaque
// black, byte for byte; a frame the host draws nothing new for is the last UI.
func TestWindowPresentsWhatAnOffscreenDraws(t *testing.T) {
	reader := &frameReader{t: t}
	withWindow(t, func(window liveWindow) {
		reader.window = window.Window
		width, height := window.pixelsOf(320), window.pixelsOf(240)
		offscreen := window.Device().NewOffscreen(width, height)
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
		waited := 0
		host.update = func() error {
			if waited++; len(reader.frames) >= 4 {
				return errDone
			} else if waited > liveTicks {
				return errTimedOut
			}
			return nil
		}

		window.runUntilDone(host)

		if host.size != image.Pt(width, height) {
			t.Errorf("the canvas is %v, want %dx%d", host.size, width, height)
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
	}, captured(reader))
}

type layoutHost struct {
	liveHost
	logical image.Point
	scale   float64
}

func (host *layoutHost) Layout(width, height int, scale float64) (int, int) {
	host.logical, host.scale = image.Pt(width, height), scale
	return host.liveHost.Layout(width, height, scale)
}

func TestLayoutGetsTheBackingScale(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		host := &layoutHost{}
		host.window = window
		ticks := 0
		host.update = func() error {
			if ticks++; ticks > 10 {
				return errDone
			}
			return nil
		}

		if err := window.Run(host); !errors.Is(err, errDone) {
			t.Errorf("Run: %v", err)
		}

		scale := cocoatest.BackingScale(window.id)
		if host.scale != scale || host.logical != image.Pt(320, 240) {
			t.Errorf("Layout was given %v at %v, want 320x240 at %v", host.logical, host.scale, scale)
		}
		if want := image.Pt(window.pixelsOf(320), window.pixelsOf(240)); window.pixels != want {
			t.Errorf("the window is %v pixels, want %v", window.pixels, want)
		}
		t.Logf("backing scale %v", scale)
	})
}

// The virtual key codes and modifier flags the posted events carry.
const (
	liveVKA       = 0x00
	liveVKC       = 0x08
	liveVKQ       = 0x0C
	liveVKPeriod  = 0x2F
	liveVKTab     = 0x30
	liveVKShift   = 0x38
	liveVKCommand = 0x37

	liveShift   uint64 = 1 << 17
	liveControl uint64 = 1 << 18
	liveCommand uint64 = 1 << 20
)

func TestPostedKeyEventReachesReadInput(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		held := 0
		window.runSteps(&liveHost{},
			window.focused(),
			step{"a key goes down and types", func() { window.post(cocoatest.KeyDown, liveVKA, 0, "a", false) },
				func(state render.InputState) bool { return isDown(state, render.KeyA) && string(state.Typed) == "a" }},
			step{"the system's repeat types again and the key stays held",
				func() { window.post(cocoatest.KeyDown, liveVKA, 0, "a", true) },
				func(state render.InputState) bool {
					held = ticksOf(state, render.KeyA)
					return string(state.Typed) == "a" && held > 1
				}},
			step{"the key goes up", func() { window.post(cocoatest.KeyUp, liveVKA, 0, "a", false) },
				func(state render.InputState) bool { return !isDown(state, render.KeyA) }},
		)
	})
}

// A modifier pressed through flagsChanged: is reported. The system, asked after
// each poll, says no key is held, so it goes up at once, and is reported for the
// tick it was down in.
func TestPostedFlagsChangedReachesReadInput(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		seen := false
		window.runSteps(&liveHost{},
			window.focused(),
			step{"shift is seen", func() { window.post(cocoatest.FlagsChanged, liveVKShift, liveShift, "", false) },
				func(state render.InputState) bool {
					seen = seen || isDown(state, render.KeyShiftLeft) && isDown(state, render.KeyShift)
					return seen && !isDown(state, render.KeyShiftLeft)
				}},
		)
	})
}

// AppKit sends a keyUp: with Command held to no view; without the pump handing
// it to the window the key would stay down for ever. A chord with Command types
// nothing.
func TestACommandChordTypesNothingAndItsKeyGoesUp(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		var typed []rune
		window.runSteps(&liveHost{},
			window.focused(),
			step{"Command+C", func() { window.post(cocoatest.KeyDown, liveVKC, liveCommand, "c", false) },
				func(state render.InputState) bool {
					typed = state.Typed
					return isDown(state, render.KeyC)
				}},
			step{"C goes up", func() { window.post(cocoatest.KeyUp, liveVKC, liveCommand, "c", false) },
				func(state render.InputState) bool { return !isDown(state, render.KeyC) && len(state.Typed) == 0 }},
		)
		if len(typed) != 0 {
			t.Errorf("Command+C typed %q", string(typed))
		}
	})
}

func TestTheChordsAppKitKeepsReachReadInput(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		window.runSteps(&liveHost{},
			window.focused(),
			step{"Control+Tab", func() { window.post(cocoatest.KeyDown, liveVKTab, liveControl, "\t", false) },
				func(state render.InputState) bool { return isDown(state, render.KeyTab) }},
			step{"Tab goes up", func() { window.post(cocoatest.KeyUp, liveVKTab, liveControl, "\t", false) },
				func(state render.InputState) bool { return !isDown(state, render.KeyTab) }},
			step{"Command+Period", func() { window.post(cocoatest.KeyDown, liveVKPeriod, liveCommand, ".", false) },
				func(state render.InputState) bool { return isDown(state, render.KeyPeriod) }},
			step{"Period goes up", func() { window.post(cocoatest.KeyUp, liveVKPeriod, liveCommand, ".", false) },
				func(state render.InputState) bool { return !isDown(state, render.KeyPeriod) }},
		)
	})
}

// The middle button is not here: the event AppKit makes for an other button
// says buttonNumber 0, where one of a mouse says 2.
func TestPostedMouseButtonsReachReadInput(t *testing.T) {
	buttons := []struct {
		name     string
		down, up cocoatest.EventType
		want     render.MouseButtons
	}{
		{"left", cocoatest.LeftMouseDown, cocoatest.LeftMouseUp, render.MouseLeft},
		{"right", cocoatest.RightMouseDown, cocoatest.RightMouseUp, render.MouseRight},
	}
	for _, button := range buttons {
		t.Run(button.name, func(t *testing.T) {
			withWindow(t, func(window liveWindow) {
				window.runSteps(&liveHost{},
					window.focused(),
					step{"down", func() { cocoatest.PostMouse(window.id, button.down, 100, 100) },
						func(state render.InputState) bool { return state.Buttons == button.want }},
					step{"up", func() { cocoatest.PostMouse(window.id, button.up, 100, 100) },
						func(state render.InputState) bool { return state.Buttons == 0 }},
				)
			})
		})
	}
}

func TestLosingTheKeyboardReleasesTheKeys(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		var closeOther func()
		window.runSteps(&liveHost{},
			window.focused(),
			step{"a key is held", func() { window.post(cocoatest.KeyDown, liveVKA, 0, "a", false) },
				func(state render.InputState) bool { return ticksOf(state, render.KeyA) > 2 }},
			step{"another window takes the keyboard", func() { closeOther = cocoatest.OpenOtherWindow() },
				func(state render.InputState) bool { return !isDown(state, render.KeyA) }},
		)
		if closeOther != nil {
			closeOther()
		}
	})
}

// runsToANil runs the window, does act once it has the keyboard, and asks that
// Run returns nil.
func (window liveWindow) runsToANil(act func(), during func(render.InputState)) {
	t := window.t
	t.Helper()
	ticks, focused := 0, window.focused()
	acted := false
	host := &liveHost{window: window}
	host.update = func() error {
		if ticks++; ticks > liveTicks {
			return errTimedOut
		}
		if acted {
			during(window.ReadInput())
		} else if focused.until(window.ReadInput()) {
			acted = true
			act()
		}
		return nil
	}

	if err := window.Run(host); err != nil {
		t.Errorf("Run returned %v, want nil", err)
	}
}

func TestPerformCloseEndsRun(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		window.runsToANil(func() { cocoatest.PerformClose(window.id) }, func(render.InputState) {})
	})
}

// Command+Q is the menu's, which asks the application to quit: the window asks
// the host's loop to end and the process lives. The menu takes the key, so Q is
// not reported, as in Ebitengine.
func TestCommandQEndsRun(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		window.runsToANil(func() { window.post(cocoatest.KeyDown, liveVKQ, liveCommand, "q", false) },
			func(state render.InputState) {
				if isDown(state, render.KeyQ) {
					t.Error("Command+Q reported Q")
				}
			})
	})
}

func TestRunFollowsAResize(t *testing.T) {
	reader := &frameReader{t: t}
	withWindow(t, func(window liveWindow) {
		reader.window = window.Window
		larger := image.Pt(window.pixelsOf(400), window.pixelsOf(300))
		green := color.RGBA{0, 128, 0, 255}
		host := &liveHost{draw: func(screen render.Canvas) bool {
			screen.FillRect(box(0, 0, 4000, 4000), green)
			return true
		}}
		ticks := 0
		host.update = func() error {
			if ticks++; ticks == 10 {
				cocoatest.SetContentSize(window.id, 400, 300)
			}
			if frames := reader.frames; len(frames) > 0 && frames[len(frames)-1].Rect.Max == larger {
				return errDone
			}
			if ticks > liveTicks {
				return errTimedOut
			}
			return nil
		}

		window.runUntilDone(host)

		if host.size != larger {
			t.Errorf("the canvas is %v, want %v", host.size, larger)
		}
		if len(reader.frames) == 0 {
			t.Error("no frame was read back")
			return
		}
		last := reader.frames[len(reader.frames)-1]
		if got := last.RGBAAt(larger.X-1, larger.Y-1); got != green {
			t.Errorf("the far corner is %v, want %v", got, green)
		}
	}, captured(reader))
}

// A size that changes while a poll has not returned, as while the user drags an
// edge, is drawn from inside the poll.
func TestAResizeInsideAPollIsDrawnFromInsideIt(t *testing.T) {
	reader := &frameReader{t: t}
	withWindow(t, func(window liveWindow) {
		reader.window = window.Window
		larger := image.Pt(window.pixelsOf(360), window.pixelsOf(270))
		inside := false
		host := &liveHost{}
		host.draw = func(screen render.Canvas) bool {
			screen.FillRect(box(0, 0, 8, 8), color.RGBA{255, 255, 255, 255})
			if host.size == larger && strings.Contains(string(debug.Stack()), "(*Window).liveResize") {
				inside = true
			}
			return true
		}
		ticks := 0
		host.update = func() error {
			if ticks++; ticks == 10 {
				cocoatest.EnlargeFromTheRunLoop(window.id)
			}
			if inside {
				return errDone
			}
			if ticks > liveTicks {
				return errTimedOut
			}
			return nil
		}

		window.runUntilDone(host)

		if !inside {
			t.Error("no frame of the new size was drawn from inside a poll")
		}
	}, captured(reader))
}

func TestAMinimizedWindowTicksWithoutDrawing(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		host := &liveHost{}
		ticks, hiddenTicks, drawsHidden, drawsBack := 0, 0, 0, 0
		asked := false
		host.update = func() error {
			switch ticks++; {
			case ticks > liveTicks:
				return errTimedOut
			case ticks == 10:
				cocoatest.Miniaturize(window.id)
			case window.phase == phaseHidden:
				if hiddenTicks++; hiddenTicks == 1 {
					drawsHidden = host.draws
				}
				if hiddenTicks == 30 {
					if host.draws != drawsHidden {
						t.Errorf("a window in the Dock drew %d frames in 30 ticks", host.draws-drawsHidden)
					}
					asked, drawsBack = true, host.draws
					cocoatest.Deminiaturize(window.id)
				}
			case asked && window.phase == phaseShown && host.draws > drawsBack+3:
				return errDone
			}
			return nil
		}

		window.runUntilDone(host)
	})
}

// A window resized before the surface is configured again, which Run cannot be
// made to do for certain, so the surface is driven by hand. Metal sizes the
// layer's drawables from the configuration, so what it says of a stale one is
// logged: it must not fail, and the surface must draw the new size afterwards.
func TestResizeWithoutReconfigureRecovers(t *testing.T) {
	reader := &frameReader{t: t}
	withWindow(t, func(window liveWindow) {
		reader.window = window.Window
		surface := window.presenter
		window.platform.show()
		shown := false
		for range liveTicks {
			if shown = slices.Contains(pollFor(window.platform, tickPeriod, nil), event(phaseEvent{kind: eventMapped})); shown {
				break
			}
		}
		if !shown {
			t.Errorf("the window is on screen: %v", errTimedOut)
			return
		}
		draw := func(screen render.Canvas) bool {
			screen.FillRect(box(0, 0, 8, 8), color.RGBA{255, 255, 255, 255})
			return true
		}
		frame := func() webgpu.SurfaceAction {
			action, err := surface.acquire()
			if err != nil {
				t.Errorf("acquire: %v", err)
				return webgpu.SurfaceFail
			}
			if action == webgpu.SurfaceDraw || action == webgpu.SurfaceDrawThenReconfigure {
				if err := surface.present(draw); err != nil {
					t.Errorf("present: %v", err)
				}
			}
			return action
		}
		old := image.Pt(window.pixelsOf(320), window.pixelsOf(240))
		if err := surface.configure(old); err != nil {
			t.Error(err)
			return
		}
		// Until the window server counts the window as visible, frames are
		// skipped; Run waits a tick after each.
		skipped := 0
		action := frame()
		for ; action == webgpu.SurfaceSkip && skipped < liveTicks; action = frame() {
			skipped++
			pollFor(window.platform, tickPeriod, nil)
		}
		if action != webgpu.SurfaceDraw {
			t.Errorf("the first frame: action %d after %d skipped", action, skipped)
			return
		}
		t.Logf("frames skipped before the first draw: %d", skipped)

		cocoatest.SetContentSize(window.id, 400, 300)
		var seen []webgpu.SurfaceAction
		for range 5 {
			pollFor(window.platform, tickPeriod, nil)
			seen = append(seen, frame())
		}
		t.Logf("actions of the stale surface: %v (draw %d, draw then reconfigure %d, skip %d, reconfigure then skip %d)",
			seen, webgpu.SurfaceDraw, webgpu.SurfaceDrawThenReconfigure, webgpu.SurfaceSkip, webgpu.SurfaceReconfigureThenSkip)
		if slices.Contains(seen, webgpu.SurfaceFail) {
			return
		}
		larger := image.Pt(window.pixelsOf(400), window.pixelsOf(300))
		if err := surface.configure(larger); err != nil {
			t.Errorf("configure again: %v", err)
			return
		}
		if action := frame(); action != webgpu.SurfaceDraw {
			t.Errorf("the frame after: action %d, want a draw", action)
			return
		}
		if len(reader.frames) == 0 {
			t.Error("no frame was read back")
		} else if last := reader.frames[len(reader.frames)-1]; last.Rect.Max != larger {
			t.Errorf("the frame after is %v, want %v", last.Rect.Max, larger)
		}
	}, captured(reader))
}

// A title is any string a program has, which AppKit takes only as valid UTF-8.
func TestAnyTitleOpensAWindow(t *testing.T) {
	titles := []struct{ title, want string }{
		{"zażółć ✓", "zażółć ✓"},
		{"bad \xff\xfe bytes", "bad � bytes"},
		{"cut\x00here", "cut"},
		{"", ""},
	}
	for _, title := range titles {
		withConfig(t, liveConfig(window.Title(title.title)), func(window liveWindow) {
			if got := cocoatest.Title(window.id); got != title.want {
				t.Errorf("the title of %q is %q, want %q", title.title, got, title.want)
			}
		})
	}
}

// Every cursor of the table is there on this macOS, and setting each as the host
// changes its cursor does no harm.
func TestEveryCursorIsThere(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		conn := window.platform.(*cocoaPlatform).conn
		for cursor := render.CursorDefault; cursor <= render.CursorMove; cursor++ {
			shape := cocoaCursor(cursor)
			from := conn.CursorSource(shape)
			want := "fallback"
			if shape.Private != "" {
				want = "private"
			} else if shape.Image != "" {
				want = "image"
			}
			// A later macOS may drop a private method; the fallback then shows.
			if from != want {
				t.Errorf("cursor %d comes from the %q of %+v, want the %s", cursor, from, shape, want)
			}
		}
		host := &liveHost{window: window}
		ticks := 0
		host.update = func() error {
			if ticks++; ticks > 70 {
				return errDone
			}
			return nil
		}
		window.runUntilDone(host)
	})
}

func TestAWindowNeverRunCloses(t *testing.T) {
	for range 5 {
		withWindow(t, func(liveWindow) {})
	}
}

// What a turn of the loop leaves to an autorelease pool goes with the next
// poll; without that it would stay for as long as the window runs.
func TestEachPollDrainsThePoolOfTheOneBefore(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		for turn := range 3 {
			pollFor(window.platform, 0, nil)
			drained := cocoatest.Autoreleased()
			if drained() {
				t.Errorf("turn %d: drained before the next poll", turn)
			}
			pollFor(window.platform, 0, nil)
			if !drained() {
				t.Errorf("turn %d: the next poll did not drain the pool", turn)
			}
		}
	})
}

// What an input method does with the view: it marks text, which is not typed,
// and commits it, which is. No input method of the user's is used: the test
// sends the messages itself.
func TestTheViewTakesTextAsAnInputMethodGivesIt(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		view := cocoatest.ViewOf(window.id)
		if !view.ConformsToTextInput() {
			t.Error("the view does not conform to NSTextInputClient")
		}
		x, y := view.CandidateOrigin()
		if wantX, wantY := cocoatest.Origin(window.id); x != wantX || y != wantY {
			t.Errorf("the list of an input method goes to %v, %v, want the window at %v, %v", x, y, wantX, wantY)
		}
		marked := func(when string, want uint64) {
			if got := view.MarkedLength(); got != want {
				t.Errorf("%s: %d characters marked, want %d", when, got, want)
			}
		}
		marked("at first", 0)
		window.runSteps(&liveHost{},
			window.focused(),
			step{"text is marked", func() {
				view.SetMarkedText("にほ")
				marked("after marking", 2)
				view.UnmarkText()
				marked("after unmarking", 0)
				view.SetMarkedText("にほん")
			}, func(state render.InputState) bool { return len(state.Typed) == 0 }},
			step{"it is committed", func() {
				view.InsertAttributedText("日本")
				marked("after the commit", 0)
			}, func(state render.InputState) bool { return string(state.Typed) == "日本" }},
		)
	})
}

// Closing a window drained the autorelease pool of the turn whoever had started
// it. A New that failed after another window had polled closes its window inside
// a pool of its own, newer than that of the turn: draining the older one took
// the newer with it, and ending that one then was a second drain.
func TestAFailedNewLeavesThePoolOfAnotherWindow(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		pollFor(window.platform, 0, nil)
		drained := cocoatest.Autoreleased()

		made, err := New(liveConfig(), LibraryPath(t.TempDir()+"/no-such-library.dylib"))

		if made != nil || err == nil {
			t.Errorf("New with no wgpu-native returned %v, %v", made, err)
		}
		if drained() {
			t.Error("the failed New drained the pool of the other window's turn")
		}
		pollFor(window.platform, 0, nil)
		if !drained() {
			t.Error("the next poll did not drain it")
		}
	})
}

// recordedFailures reports as testing.T does, Fatal ending the goroutine that
// calls it, and keeps what it was told.
type recordedFailures struct{ messages []string }

func (failures *recordedFailures) Error(args ...any) {
	failures.messages = append(failures.messages, fmt.Sprint(args...))
}

func (failures *recordedFailures) Fatal(args ...any) {
	failures.Error(args...)
	runtime.Goexit()
}

// A frame that could not be read back was reported with t.Fatal. On macOS the
// reader runs inside Run, on the main goroutine, which Fatal ended: the next
// live test then waited for it until the tests timed out. The reader runs here
// on a goroutine of its own, so the test fails instead of hanging.
func TestAFrameThatCannotBeReadBackLeavesItsGoroutineRunning(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		native := window.presenter.(*nativeSurface)
		// A texture nothing may copy from, as one of a surface without CopySrc:
		// the device refuses the copy.
		texture, err := native.library.CreateTexture(native.device, webgpu.TextureOptions{
			Width: 4, Height: 4, Format: webgpu.TextureFormatBGRA8Unorm, Usage: webgpu.TextureUsageRenderAttachment,
		})
		if err != nil {
			t.Error(err)
			return
		}
		defer native.library.ReleaseTexture(texture)
		failures := &recordedFailures{}
		reader := &frameReader{t: failures, window: window.Window}
		returned := make(chan bool, 1)

		go func() {
			ok := false
			defer func() { returned <- ok }()
			reader.capture(texture, webgpu.TextureFormatBGRA8Unorm, image.Pt(4, 4))
			ok = true
		}()

		select {
		case ok := <-returned:
			if !ok {
				t.Errorf("the reader ended its goroutine, which in Run is the main one: it reported %q", failures.messages)
			}
		case <-time.After(30 * time.Second):
			t.Error("the reader did not come back in 30s")
			return
		}
		if len(failures.messages) == 0 || len(reader.frames) != 0 {
			t.Errorf("the reader reported %q and read %d frames, want a failure and no frame",
				failures.messages, len(reader.frames))
		}
	})
}

// Holding a letter showed macOS's list of accents instead of repeating it:
// Ebitengine turns that off, unless a program asks for it, by registering the
// default, which leaves the choice to a user who has set it.
func TestPressAndHoldIsOffByARegisteredDefault(t *testing.T) {
	const key = "ApplePressAndHoldEnabled"
	withWindow(t, func(liveWindow) {
		if value, ok := cocoatest.RegisteredDefault(key); !ok || value {
			t.Errorf("registered %s: %v (set: %v), want false", key, value, ok)
		}
		if value, ok := cocoatest.StoredDefault(key); ok {
			t.Errorf("%s = %v is stored on disk for this process", key, value)
		}
	})
}

// The behaviours of a window in Spaces and full screen, as Ebitengine sets them
// (NSWindow.h: Managed 1<<2, FullScreenPrimary 1<<7, FullScreenNone 1<<9).
func TestTheCollectionBehaviourIsEbitengines(t *testing.T) {
	tests := []struct {
		name   string
		config window.Config
		want   uint64
	}{
		{"resizable", liveConfig(), 1<<2 | 1<<7},
		{"of a fixed size", fixedConfig(), 1 << 9},
	}
	for _, one := range tests {
		t.Run(one.name, func(t *testing.T) {
			withConfig(t, one.config, func(window liveWindow) {
				if got := cocoatest.CollectionBehavior(window.id); got != one.want {
					t.Errorf("collection behaviour %#x, want %#x", got, one.want)
				}
			})
		})
	}
}

// fixedConfig is liveConfig without the Resizable.
func fixedConfig() window.Config {
	return window.NewConfig(window.Title("uitoolkit test"), window.Size(320, 240))
}

// A MinSize of the config is the contentMinSize of the AppKit window, in points
// (the logical pixels of the config); without one AppKit keeps what it set.
func TestOpenSetsTheContentMinSize(t *testing.T) {
	tests := []struct {
		name          string
		config        window.Config
		width, height float64
	}{
		{"both sides", liveConfig(window.MinSize(150, 90)), 150, 90},
		{"one side", liveConfig(window.MinSize(150, 0)), 150, 0},
		{"none", liveConfig(), 0, 0},
	}
	for _, one := range tests {
		t.Run(one.name, func(t *testing.T) {
			withConfig(t, one.config, func(window liveWindow) {
				width, height := cocoatest.ContentMinSize(window.id)
				if width != one.width || height != one.height {
					t.Errorf("content minimum size %vx%v, want %vx%v", width, height, one.width, one.height)
				}
			})
		})
	}
}
