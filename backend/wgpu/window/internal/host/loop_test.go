package host

import (
	"errors"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// fakeWindow is a window system that reports a script, one batch of events for
// each turn of the loop, and then asks to close. Its clock moves one tick a
// turn.
type fakeWindow struct {
	script  [][]event
	turns   int
	clock   time.Time
	shown   bool
	cursors []render.Cursor
	waits   []time.Duration
	// live is what onLiveResize set, and during what the poll of a turn gives it
	// before it returns.
	live   func([]event)
	during map[int][]event
	// inside is set while live runs.
	inside bool
	log    *[]string
	// watching makes the fake a presentWatcher that logs each presented frame;
	// whenPresented runs in it.
	watching      bool
	whenPresented func()
}

func (fake *fakeWindow) presented() {
	if !fake.watching {
		return
	}
	*fake.log = append(*fake.log, "presented")
	if fake.whenPresented != nil {
		fake.whenPresented()
	}
}

func (fake *fakeWindow) poll(deadline time.Time, into []event) []event {
	fake.waits = append(fake.waits, max(deadline.Sub(fake.clock), 0))
	if fake.turns > 0 {
		fake.clock = fake.clock.Add(tickPeriod)
	}
	turn := fake.turns
	fake.turns++
	if happened, ok := fake.during[turn]; ok {
		if fake.live != nil {
			fake.inside = true
			fake.live(happened)
			fake.inside = false
		}
		*fake.log = append(*fake.log, "poll returns")
	}
	if turn < len(fake.script) {
		return append(into, fake.script[turn]...)
	}
	if turn > len(fake.script)+1 {
		panic("the loop went on after the window asked to close")
	}
	return append(into, phaseEvent{kind: eventCloseRequested})
}

func (fake *fakeWindow) wake() {}

func (fake *fakeWindow) onLiveResize(redraw func([]event)) { fake.live = redraw }

func (fake *fakeWindow) show()                          { fake.shown = true }
func (fake *fakeWindow) setCursor(cursor render.Cursor) { fake.cursors = append(fake.cursors, cursor) }
func (fake *fakeWindow) close()                         { *fake.log = append(*fake.log, "close the window") }

// fakeSurface logs its calls. actions are what its acquires say, then
// SurfaceDraw.
type fakeSurface struct {
	actions []webgpu.SurfaceAction
	// configureErr and presentErr, when set, fail those calls.
	configureErr, acquireErr, presentErr error
	log                                  *[]string
	// adapter and version are what describe tells.
	adapter webgpu.AdapterInfo
	version string
}

func (fake *fakeSurface) describe() (webgpu.AdapterInfo, string) { return fake.adapter, fake.version }

func (fake *fakeSurface) configure(pixels image.Point) error {
	*fake.log = append(*fake.log, fmt.Sprintf("configure %dx%d", pixels.X, pixels.Y))
	return fake.configureErr
}

func (fake *fakeSurface) acquire() (webgpu.SurfaceAction, error) {
	*fake.log = append(*fake.log, "acquire")
	if fake.acquireErr != nil {
		return webgpu.SurfaceFail, fake.acquireErr
	}
	if len(fake.actions) == 0 {
		return webgpu.SurfaceDraw, nil
	}
	action := fake.actions[0]
	fake.actions = fake.actions[1:]
	return action, nil
}

func (fake *fakeSurface) present(draw func(render.Canvas) bool) error {
	drew := draw(nil)
	*fake.log = append(*fake.log, fmt.Sprintf("present drew=%v", drew))
	return fake.presentErr
}

func (fake *fakeSurface) close() { *fake.log = append(*fake.log, "close the surface") }

// fakeHost logs what the loop calls. update, when set, is called in Update with
// its number, from 1.
type fakeHost struct {
	log      *[]string
	layouts  []string
	updates  int
	cursor   render.Cursor
	skipDraw bool
	update   func(tick int) error
	// draw, when set, is called in Draw, and layout in Layout.
	draw, layout func()
}

func (host *fakeHost) Layout(width, height int, scale float64) (int, int) {
	host.layouts = append(host.layouts, fmt.Sprintf("%dx%d at %v", width, height, scale))
	if host.layout != nil {
		host.layout()
	}
	// A canvas a pixel larger than the window, which must not reach the surface.
	return int(float64(width)*scale) + 1, int(float64(height)*scale) + 1
}

func (host *fakeHost) Update() error {
	host.updates++
	if host.update != nil {
		return host.update(host.updates)
	}
	return nil
}

func (host *fakeHost) Draw(render.Canvas) bool {
	*host.log = append(*host.log, "draw")
	if host.draw != nil {
		host.draw()
	}
	return !host.skipDraw
}

func (host *fakeHost) Cursor() render.Cursor { return host.cursor }

type loopTest struct {
	window  *Loop
	system  *fakeWindow
	surface *fakeSurface
	host    *fakeHost
	log     []string
}

// newLoopTest is a 640 by 480 window at scale 1 whose system reports script.
func newLoopTest(script ...[]event) *loopTest {
	test := &loopTest{}
	test.system = &fakeWindow{script: script, clock: epoch, log: &test.log}
	test.surface = &fakeSurface{log: &test.log}
	test.host = &fakeHost{log: &test.log}
	test.window = newWindow(test.system, test.surface, image.Pt(640, 480), 1,
		func() time.Time { return test.system.clock })
	return test
}

func (test *loopTest) run(t *testing.T) {
	t.Helper()
	if err := test.window.Run(test.host); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func (test *loopTest) wantLog(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(test.log, want) {
		t.Errorf("calls:\n  %s\nwant:\n  %s", strings.Join(test.log, "\n  "), strings.Join(want, "\n  "))
	}
}

var mapped = []event{phaseEvent{kind: eventMapped}}

func TestRunShowsTheWindow(t *testing.T) {
	test := newLoopTest()

	test.run(t)

	if !test.system.shown {
		t.Error("the window was not shown")
	}
}

func TestRunCallsLayoutEveryFrame(t *testing.T) {
	test := newLoopTest(mapped, nil, []event{resizeEvent{pixels: image.Pt(301, 200), scale: 1.5}})

	test.run(t)

	// The logical size is rounded up, so the canvas covers the window.
	want := []string{"640x480 at 1", "640x480 at 1", "201x134 at 1.5"}
	if !slices.Equal(test.host.layouts, want) {
		t.Errorf("Layout %v, want %v", test.host.layouts, want)
	}
}

func TestResizeGetsTheSurfaceSizeNotTheCanvas(t *testing.T) {
	test := newLoopTest(mapped, nil, []event{resizeEvent{pixels: image.Pt(300, 200), scale: 1}})

	test.run(t)

	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=true",
		"acquire", "draw", "present drew=true",
		"configure 300x200", "acquire", "draw", "present drew=true")
}

func TestTheSurfaceActionDecidesTheFrame(t *testing.T) {
	tests := []struct {
		name   string
		action webgpu.SurfaceAction
		want   []string
	}{
		{"a timeout skips draw and present", webgpu.SurfaceSkip, []string{"configure 640x480", "acquire"}},
		{"an outdated surface is configured again and skips", webgpu.SurfaceReconfigureThenSkip,
			[]string{"configure 640x480", "acquire", "configure 640x480"}},
		{"a suboptimal one draws, presents, then is configured again", webgpu.SurfaceDrawThenReconfigure,
			[]string{"configure 640x480", "acquire", "draw", "present drew=true", "configure 640x480"}},
		{"an optimal one draws", webgpu.SurfaceDraw,
			[]string{"configure 640x480", "acquire", "draw", "present drew=true"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loop := newLoopTest(mapped)
			loop.surface.actions = []webgpu.SurfaceAction{test.action}

			loop.run(t)

			loop.wantLog(t, test.want...)
		})
	}
}

// A system that does not hold a loop back while it presents nothing must not
// make it spin.
func TestASkippedFrameWaitsForTheNextTick(t *testing.T) {
	test := newLoopTest(mapped, nil, nil)
	test.surface.actions = []webgpu.SurfaceAction{webgpu.SurfaceDraw, webgpu.SurfaceSkip}

	test.run(t)

	want := []time.Duration{0, 0, tickPeriod, 0}
	if !slices.Equal(test.system.waits, want) {
		t.Errorf("waits %v, want %v", test.system.waits, want)
	}
}

// A platform that wants to know of the first frame, as AppKit does to enter full
// screen, is told after the frame is on its way, not after a skipped one.
func TestThePlatformHearsOfEachPresentedFrameInsideTheTurn(t *testing.T) {
	tests := []struct {
		name    string
		actions []webgpu.SurfaceAction
		want    []string
	}{
		{"a drawn frame", nil, []string{"configure 640x480", "acquire", "draw", "present drew=true", "presented"}},
		{"a skipped one is not told", []webgpu.SurfaceAction{webgpu.SurfaceSkip},
			[]string{"configure 640x480", "acquire"}},
		{"an outdated surface is not told", []webgpu.SurfaceAction{webgpu.SurfaceReconfigureThenSkip},
			[]string{"configure 640x480", "acquire", "configure 640x480"}},
		{"a suboptimal frame is told once the surface is configured again", []webgpu.SurfaceAction{webgpu.SurfaceDrawThenReconfigure},
			[]string{"configure 640x480", "acquire", "draw", "present drew=true", "configure 640x480", "presented"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loop := newLoopTest(mapped)
			loop.system.watching = true
			loop.surface.actions = test.actions

			loop.run(t)

			loop.wantLog(t, test.want...)
		})
	}
}

// A change of size the system delivers from inside the call is taken in, and
// drawn by the next turn: the host is not run inside its own turn.
func TestAChangeOfSizeInsideThePresentedCallIsTakenInWithoutANestedTurn(t *testing.T) {
	test := newLoopTest(mapped, nil)
	test.system.watching = true
	layoutsInside, layoutsBefore := -1, -1
	test.system.whenPresented = func() {
		if layoutsBefore >= 0 {
			return
		}
		layoutsBefore = len(test.host.layouts)
		test.system.live([]event{resizeEvent{pixels: image.Pt(300, 200), scale: 1}})
		layoutsInside = len(test.host.layouts)
	}

	test.run(t)

	if layoutsInside != layoutsBefore {
		t.Errorf("Layout ran %d times inside presented, want no nested turn", layoutsInside-layoutsBefore)
	}
	if want := []string{"640x480 at 1", "300x200 at 1"}; !slices.Equal(test.host.layouts[:2], want) {
		t.Errorf("Layout %v, want the next turn to have the new size: %v", test.host.layouts, want)
	}
}

func TestDrawFalseIsStillPresented(t *testing.T) {
	test := newLoopTest(mapped)
	test.host.skipDraw = true

	test.run(t)

	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=false")
}

func TestFailuresEndRun(t *testing.T) {
	broken := errors.New("broken")
	tests := []struct {
		name  string
		brake func(*loopTest)
		log   []string
	}{
		{"configure", func(test *loopTest) { test.surface.configureErr = broken }, []string{"configure 640x480"}},
		{"acquire", func(test *loopTest) { test.surface.acquireErr = broken },
			[]string{"configure 640x480", "acquire"}},
		{"present", func(test *loopTest) { test.surface.presentErr = broken },
			[]string{"configure 640x480", "acquire", "draw", "present drew=true"}},
		{"the host's Update", func(test *loopTest) { test.host.update = func(int) error { return broken } }, nil},
		{"the window system", func(test *loopTest) {
			test.system.script = [][]event{mapped, {failureEvent{err: broken}}}
		}, []string{"configure 640x480", "acquire", "draw", "present drew=true"}},
		// What comes after a failure changes nothing.
		{"a failure before a request to close", func(test *loopTest) {
			test.system.script = [][]event{{failureEvent{err: broken}, phaseEvent{kind: eventCloseRequested}}}
		}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loop := newLoopTest(mapped, nil, nil)
			test.brake(loop)

			err := loop.window.Run(loop.host)

			if !errors.Is(err, broken) {
				t.Errorf("Run returned %v, want the error %v", err, broken)
			}
			loop.wantLog(t, test.log...)
		})
	}
}

func TestCloseRequestEndsRunWithNil(t *testing.T) {
	test := newLoopTest(mapped, []event{
		phaseEvent{kind: eventCloseRequested}, failureEvent{err: errors.New("after the close")},
	})

	if err := test.window.Run(test.host); err != nil {
		t.Errorf("Run: %v", err)
	}

	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=true")
	if test.system.turns != 2 {
		t.Errorf("the loop turned %d times, want 2", test.system.turns)
	}
}

func TestHiddenWindowTicksButDoesNotDraw(t *testing.T) {
	test := newLoopTest(nil, mapped, []event{phaseEvent{kind: eventUnmapped}}, nil)

	test.run(t)

	if test.host.updates != 4 {
		t.Errorf("%d updates in 4 turns of a tick each, want 4", test.host.updates)
	}
	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=true")
	// The loop waits for the next tick unless the frame before was presented.
	want := []time.Duration{0, tickPeriod, 0, tickPeriod, tickPeriod}
	if !slices.Equal(test.system.waits, want) {
		t.Errorf("waits %v, want %v", test.system.waits, want)
	}
}

func TestCursorIsSetOnlyOnChange(t *testing.T) {
	test := newLoopTest(nil, nil, nil, nil, nil)
	cursors := []render.Cursor{
		render.CursorDefault, render.CursorMove, render.CursorMove, render.CursorDefault, render.CursorDefault,
	}
	test.host.update = func(tick int) error {
		test.host.cursor = cursors[min(tick, len(cursors))-1]
		return nil
	}

	test.run(t)

	if want := []render.Cursor{render.CursorMove, render.CursorDefault}; !slices.Equal(test.system.cursors, want) {
		t.Errorf("cursors set %v, want %v", test.system.cursors, want)
	}
}

func TestReadInputIsThatOfTheTick(t *testing.T) {
	typed := []event{textEvent{text: []rune("a")}, press(render.KeyA), pointerEvent{at: image.Pt(7, 8)}}
	test := newLoopTest(typed, nil)
	var read []render.InputState
	test.host.update = func(int) error {
		read = append(read, test.window.ReadInput())
		// A second read in the same tick says the same, whatever the caller did
		// to the first.
		again := test.window.ReadInput()
		clear(read[len(read)-1].Typed)
		if string(again.Typed) != string(test.window.ReadInput().Typed) {
			t.Error("ReadInput gave away its own slice")
		}
		read[len(read)-1] = again
		return nil
	}

	test.run(t)

	want := []render.InputState{
		{X: 7, Y: 8, Typed: []rune("a"), Down: []render.KeyDown{{Key: render.KeyA, Ticks: 1}}, TPS: 60},
		{X: 7, Y: 8, Down: []render.KeyDown{{Key: render.KeyA, Ticks: 2}}, TPS: 60},
	}
	if !reflect.DeepEqual(read, want) {
		t.Errorf("read %+v, want %+v", read, want)
	}
}

func TestReadInputBeforeTheFirstTickIsEmpty(t *testing.T) {
	if state := newLoopTest().window.ReadInput(); !reflect.DeepEqual(state, render.InputState{TPS: 60}) {
		t.Errorf("read %+v, want only the TPS", state)
	}
}

func TestRunRunsOnce(t *testing.T) {
	test := newLoopTest()
	test.run(t)
	turns := test.system.turns

	err := test.window.Run(test.host)

	if err == nil || test.system.turns != turns {
		t.Errorf("a second Run returned %v after %d more turns", err, test.system.turns-turns)
	}
}

// The surface goes before the window it draws into.
func TestCloseReleasesTheSurfaceThenTheWindowOnce(t *testing.T) {
	test := newLoopTest()

	test.window.Close()
	test.window.Close()

	test.wantLog(t, "close the surface", "close the window")
	if err := test.window.Run(test.host); err == nil {
		t.Error("Run after Close returned no error")
	}
}

func TestNewRefusesASizeNoWindowHas(t *testing.T) {
	for _, size := range []image.Point{{0, 10}, {10, -1}, {8193, 10}, {10, 1 << 40}} {
		made, err := New(window.NewConfig(window.Size(size.X, size.Y)))
		if err == nil {
			made.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "size") {
			t.Errorf("New of %v: %v, want a refusal of the size", size, err)
		}
	}
}
