package wgpuwindow

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// timedWindow is a window system on a clock of its own: a poll moves the clock
// to the deadline it is given, a second for one that has none, and reports what
// at says for the time it is then. It asks to close at closeAt.
type timedWindow struct {
	clock time.Time
	start time.Time
	// at is what happens at an offset from start, in the order of the offsets; an
	// entry is taken in the first poll that reaches its time.
	at      []timedEvents
	closeAt time.Duration
	// deadlines are the deadlines of the polls; a blocking one is the zero time.
	deadlines []time.Time
	// blocked is a poll that waits for a wake: it takes the signal, then
	// returns, on the clock as it was.
	signal   chan struct{}
	wakes    int
	whenWoke func()
	// runaway is set when the loop polled maxPolls times without the clock
	// reaching closeAt: a loop that never blocks would otherwise grow deadlines
	// and the log until the machine is out of memory.
	runaway bool
}

// maxPolls bounds a simulated run; the longest test needs a few hundred.
const maxPolls = 5000

type timedEvents struct {
	after  time.Duration
	events []event
}

func newTimedWindow(closeAt time.Duration, at ...timedEvents) *timedWindow {
	return &timedWindow{clock: epoch, start: epoch, at: at, closeAt: closeAt, signal: make(chan struct{}, 1)}
}

func (fake *timedWindow) poll(deadline time.Time, into []event) []event {
	if len(fake.deadlines) >= maxPolls {
		fake.runaway = true
		return append(into, phaseEvent{kind: eventCloseRequested})
	}
	fake.deadlines = append(fake.deadlines, deadline)
	switch {
	case deadline.IsZero():
		fake.clock = fake.clock.Add(time.Second)
	case deadline.After(fake.clock):
		fake.clock = deadline
	case len(fake.deadlines) > 1:
		// A poll that does not wait follows a present, which waits for the screen
		// (the first poll follows none).
		fake.clock = fake.clock.Add(tickPeriod)
	}
	for len(fake.at) > 0 && !fake.clock.Before(fake.start.Add(fake.at[0].after)) {
		into = append(into, fake.at[0].events...)
		fake.at = fake.at[1:]
	}
	if fake.clock.Sub(fake.start) >= fake.closeAt {
		into = append(into, phaseEvent{kind: eventCloseRequested})
	}
	return into
}

func (fake *timedWindow) wake()                   { fake.wakes++ }
func (fake *timedWindow) show()                   {}
func (fake *timedWindow) setCursor(render.Cursor) {}
func (fake *timedWindow) close()                  {}

// blocking is how many polls were given no deadline.
func (fake *timedWindow) blocking() int {
	return len(slices.DeleteFunc(slices.Clone(fake.deadlines), func(deadline time.Time) bool { return !deadline.IsZero() }))
}

// schedulerHost is a host that asks for frames as ask says, and counts what the
// loop does.
type schedulerHost struct {
	fakeHost
	// wants says whether a draw would show anything new; nil says yes.
	wants  func() bool
	ask    func(now time.Time) time.Time
	clock  func() time.Time
	waker  render.Waker
	asked  int
	frames int
}

func (host *schedulerHost) NextFrame() time.Time {
	host.asked++
	if host.ask == nil {
		return time.Time{}
	}
	return host.ask(host.clock())
}

func (host *schedulerHost) SetWaker(waker render.Waker) { host.waker = waker }

func (host *schedulerHost) WantsDraw() bool { return host.wants == nil || host.wants() }

type timedTest struct {
	window  *Window
	system  *timedWindow
	surface *fakeSurface
	host    *schedulerHost
	log     []string
}

func newTimedTest(closeAt time.Duration, at ...timedEvents) *timedTest {
	test := &timedTest{}
	test.system = newTimedWindow(closeAt, at...)
	test.surface = &fakeSurface{log: &test.log}
	test.host = &schedulerHost{fakeHost: fakeHost{log: &test.log}, clock: func() time.Time { return test.system.clock }}
	test.window = newWindow(test.system, test.surface, image.Pt(640, 480), 1, func() time.Time { return test.system.clock })
	return test
}

func (test *timedTest) run(t *testing.T, host render.Host) {
	t.Helper()
	if err := test.window.Run(host); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if test.system.runaway {
		t.Fatalf("the loop polled %d times and the clock did not reach the end: it never waits", maxPolls)
	}
}

func (test *timedTest) presents() int {
	count := 0
	for _, line := range test.log {
		if len(line) >= 7 && line[:7] == "present" {
			count++
		}
	}
	return count
}

func after(offset time.Duration, events ...event) timedEvents {
	return timedEvents{after: offset, events: events}
}

// A host that is a Scheduler and wants nothing was drawn and ticked sixty times
// a second, whether or not anything changed; with nothing asked for, nothing
// happens after the first frame.
func TestAnIdleSchedulerHostDrawsNothing(t *testing.T) {
	test := newTimedTest(10*time.Second, after(0, phaseEvent{kind: eventMapped}))
	var updatesAtFirstBlock, drawsAtFirstBlock int
	updates, draws := 0, 0
	test.host.update = func(int) error { updates++; return nil }
	test.host.draw = func() { draws++ }
	seen := false
	test.window.platform = &watchedWindow{timedWindow: test.system, before: func(deadline time.Time) {
		if deadline.IsZero() && !seen {
			seen = true
			updatesAtFirstBlock, drawsAtFirstBlock = updates, draws
		}
	}}

	test.run(t, test.host)

	if updatesAtFirstBlock == 0 || drawsAtFirstBlock != 1 {
		t.Fatalf("the first frame: %d updates and %d draws, want a tick and a draw", updatesAtFirstBlock, drawsAtFirstBlock)
	}
	if updates != updatesAtFirstBlock || draws != drawsAtFirstBlock || test.presents() != 1 {
		t.Errorf("an idle host got %d updates, %d draws and %d presents in 10 simulated seconds, want none after the first frame (%d, %d, 1)",
			updates-updatesAtFirstBlock, draws-drawsAtFirstBlock, test.presents()-1, updatesAtFirstBlock, drawsAtFirstBlock)
	}
	if blocking := test.system.blocking(); blocking < 9 {
		t.Errorf("%d of %d polls blocked, want every one after the first frame", blocking, len(test.system.deadlines))
	}
}

// watchedWindow calls before at the start of each poll.
type watchedWindow struct {
	*timedWindow
	before func(deadline time.Time)
}

func (watched *watchedWindow) poll(deadline time.Time, into []event) []event {
	watched.before(deadline)
	return watched.timedWindow.poll(deadline, into)
}

// A host that is no Scheduler is drawn by every turn, as before.
func TestAHostWithoutSchedulerIsDrawnEveryTurn(t *testing.T) {
	test := newTimedTest(time.Second, after(0, phaseEvent{kind: eventMapped}))

	test.run(t, &test.host.fakeHost)

	if presents := test.presents(); presents < 55 {
		t.Errorf("%d frames in a second, want one a tick", presents)
	}
	if test.system.blocking() != 0 {
		t.Errorf("%d polls blocked, want none", test.system.blocking())
	}
}

func TestNextTurn(t *testing.T) {
	now := epoch.Add(time.Hour)
	next := now.Add(10 * time.Millisecond)
	cases := []struct {
		name      string
		owed      bool
		held      bool
		asked     time.Time
		scheduler bool
		presented bool
		next      time.Time
		want      time.Time
	}{
		{"no scheduler waits for the next tick", false, false, time.Time{}, false, false, next, next},
		{"no scheduler after a present does not wait", false, false, time.Time{}, false, true, next, now},
		{"nothing wanted blocks", false, false, time.Time{}, true, false, next, time.Time{}},
		{"owed input waits for the tick", true, false, time.Time{}, true, false, next, next},
		{"a held key ticks on", false, true, time.Time{}, true, true, next, next},
		{"a frame asked for now waits for the tick", false, false, now, true, false, next, next},
		{"a frame asked for in the past waits for the tick", false, false, now.Add(-time.Second), true, false, next, next},
		{"a frame asked for later is at that time", false, false, now.Add(time.Second), true, false, next, now.Add(time.Second)},
		{"a frame asked for sooner than the tick is at the tick", false, false, now.Add(time.Millisecond), true, false, next, next},
		{"before the first tick the turn is now", true, false, time.Time{}, true, false, time.Time{}, now},
		{"later asked with no tick yet is at that time", false, false, now.Add(time.Second), true, false, time.Time{}, now.Add(time.Second)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := nextTurn(now, test.owed, test.held, test.asked, test.scheduler, test.presented, test.next)

			if !got.Equal(test.want) {
				t.Errorf("deadline %v, want %v", got.Sub(now), test.want.Sub(now))
			}
		})
	}
}

// A pointer that stays where it was is no event: an idle window polls it every
// time, and it must not draw each time.
func TestAPointerThatStaysIsNoEvent(t *testing.T) {
	var in inputs
	steps := []struct {
		name    string
		happens event
		want    bool
	}{
		{"the first position", pointerEvent{at: image.Pt(3, 4)}, true},
		{"the same one again", pointerEvent{at: image.Pt(3, 4)}, false},
		{"another", pointerEvent{at: image.Pt(3, 5)}, true},
		{"a key goes down", press(render.KeyA), true},
		{"the system's repeat of it", press(render.KeyA), false},
		{"it goes up", release(render.KeyA), true},
		{"a release of a key that is up", release(render.KeyA), false},
		{"a button goes down", buttonEvent{button: render.MouseLeft, down: true}, true},
		{"it goes up", buttonEvent{button: render.MouseLeft}, true},
		{"a button that is up goes up", buttonEvent{button: render.MouseLeft}, false},
		{"text", textEvent{text: []rune("x")}, true},
		{"text no tick takes", textEvent{text: []rune{0}}, false},
		{"the wheel", wheelEvent{dy: 1}, true},
		{"the focus", focusEvent{focused: true}, true},
	}
	for _, step := range steps {
		if got := in.apply(step.happens, epoch); got != step.want {
			t.Errorf("%s: apply says changed = %v, want %v", step.name, got, step.want)
		}
	}
}

// An input that changed the window draws one turn, and the window is idle again.
func TestInputWakesAnIdleHostForOneTurn(t *testing.T) {
	test := newTimedTest(10*time.Second,
		after(0, phaseEvent{kind: eventMapped}),
		after(4*time.Second, pointerEvent{at: image.Pt(5, 6)}),
	)
	var drawn []time.Time
	test.host.draw = func() { drawn = append(drawn, test.system.clock) }

	test.run(t, test.host)

	want := []time.Time{epoch, epoch.Add(4 * time.Second)}
	if !slices.EqualFunc(drawn, want, time.Time.Equal) {
		t.Errorf("frames at %v, want at the map and at the pointer move, %v", drawn, want)
	}
}

// A key that is down needs a tick each sixtieth of a second, as its duration is
// counted in them, and a turn draws with each; the release is one more turn and
// then nothing.
func TestHeldKeyTicksUntilReleased(t *testing.T) {
	test := newTimedTest(5*time.Second,
		after(0, phaseEvent{kind: eventMapped}),
		after(time.Second, press(render.KeyA)),
		after(2*time.Second, release(render.KeyA)),
	)
	var ticks []render.KeyDown
	test.host.update = func(int) error {
		for _, down := range test.window.ReadInput().Down {
			ticks = append(ticks, down)
		}
		return nil
	}

	test.run(t, test.host)

	if got := len(ticks); got < 58 || got > 62 {
		t.Errorf("the key was reported in %d ticks over one second, want about 60", got)
	}
	if len(ticks) > 0 && ticks[len(ticks)-1].Ticks < 58 {
		t.Errorf("the last tick says %d ticks held, want about 60", ticks[len(ticks)-1].Ticks)
	}
	if blocking := test.system.blocking(); blocking < 2 {
		t.Errorf("%d polls blocked, want the loop asleep again after the release", blocking)
	}
	if got := test.presents(); got > 70 {
		t.Errorf("%d frames, want the held second and a few more", got)
	}
}

// A host that asks for a frame at a time is drawn then, not before and not
// each tick between.
func TestTheHostIsDrawnAtItsDeadline(t *testing.T) {
	test := newTimedTest(10*time.Second, after(0, phaseEvent{kind: eventMapped}))
	due := epoch.Add(2500 * time.Millisecond)
	test.host.ask = func(now time.Time) time.Time {
		if now.Before(due) {
			return due
		}
		return time.Time{}
	}
	var drawn []time.Time
	test.host.draw = func() { drawn = append(drawn, test.system.clock) }

	test.run(t, test.host)

	want := []time.Time{epoch, due}
	if !slices.EqualFunc(drawn, want, time.Time.Equal) {
		t.Errorf("frames at %v, want at %v", drawn, want)
	}
}

// What a goroutine of the host does ends the sleep of the loop and runs a turn.
func TestWakeFromAnotherGoroutineRunsATurn(t *testing.T) {
	test := newTimedTest(10*time.Second, after(0, phaseEvent{kind: eventMapped}))
	waking := &wakingWindow{timedWindow: test.system}
	test.window.platform = waking
	waking.host = test.host
	var draws int
	test.host.draw = func() { draws++ }

	test.run(t, test.host)

	if draws != 2 {
		t.Errorf("%d frames, want one for the map and one for the wake", draws)
	}
	if waking.woke != 1 {
		t.Errorf("the window system was woken %d times, want once: calls of Wake coalesce", waking.woke)
	}
}

// wakingWindow wakes the host from another goroutine in its first blocking poll,
// twice, and waits for the wake to reach it.
type wakingWindow struct {
	*timedWindow
	host *schedulerHost
	woke int
	done bool
}

func (waking *wakingWindow) poll(deadline time.Time, into []event) []event {
	if !deadline.IsZero() || waking.done {
		return waking.timedWindow.poll(deadline, into)
	}
	waking.done = true
	finished := make(chan struct{})
	go func() {
		waking.host.waker.Wake()
		waking.host.waker.Wake()
		close(finished)
	}()
	<-finished
	// The window system sees its wake: the poll returns without an event.
	return into
}

func (waking *wakingWindow) wake() { waking.woke++ }

func TestAWakeAfterRunDoesNothing(t *testing.T) {
	test := newTimedTest(time.Second, after(0, phaseEvent{kind: eventMapped}))
	test.run(t, test.host)
	wakes := test.system.wakes

	test.host.waker.Wake()
	test.host.waker.Wake()

	if test.system.wakes != wakes {
		t.Errorf("the window system was woken %d times after Run returned", test.system.wakes-wakes)
	}
}

// A surface that takes no frame, as an occluded window's, leaves the frame owed:
// the window tries again at the next tick until one is presented, and then goes
// idle.
func TestAnOccludedSkipKeepsTheFrameOwed(t *testing.T) {
	test := newTimedTest(5*time.Second, after(0, phaseEvent{kind: eventMapped}))
	test.surface.actions = []webgpu.SurfaceAction{webgpu.SurfaceSkip, webgpu.SurfaceSkip, webgpu.SurfaceDraw}

	test.run(t, test.host)

	acquires := 0
	for _, line := range test.log {
		if line == "acquire" {
			acquires++
		}
	}
	if acquires != 3 || test.presents() != 1 {
		t.Errorf("%d acquires and %d presents, want 3 and 1: two skips, then the owed frame", acquires, test.presents())
	}
	if test.system.blocking() == 0 {
		t.Error("the window never went idle after the frame")
	}
}

// The rate is read at the time of the read, over the presents since the last
// one: a window that stopped presenting shows 0.
func TestFPSFallsToZeroWhenIdle(t *testing.T) {
	test := newTimedTest(10*time.Second,
		after(0, phaseEvent{kind: eventMapped}),
		after(time.Second, press(render.KeyA)),
		after(2*time.Second, release(render.KeyA)),
	)
	var rates []float64
	test.window.platform = &watchedWindow{timedWindow: test.system, before: func(deadline time.Time) {
		// The first sleep, before the key goes down, is no busy second.
		if deadline.IsZero() && !test.system.clock.Before(epoch.Add(2*time.Second)) {
			rates = append(rates, test.window.ReadGraphics().FPS)
		}
	}}

	test.run(t, test.host)

	if len(rates) < 3 || rates[0] < 20 || rates[0] > 70 {
		t.Fatalf("the rates read while idle: %v, want the first of them that of the busy second", rates)
	}
	if rates[1] != 0 || rates[2] != 0 {
		t.Errorf("rates %v, want 0 once a second has passed with no frame", rates)
	}
}

func TestNapTime(t *testing.T) {
	now := epoch.Add(time.Hour)
	cases := []struct {
		name     string
		deadline time.Time
		want     time.Duration
	}{
		{"no deadline sleeps a slice", time.Time{}, idleSlice},
		{"a passed one does not sleep", now.Add(-time.Second), 0},
		{"now does not sleep", now, 0},
		{"a near one sleeps until it", now.Add(3 * time.Millisecond), 3 * time.Millisecond},
		{"a far one sleeps a slice", now.Add(time.Second), idleSlice},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := napTime(test.deadline, now); got != test.want {
				t.Errorf("slept %v, want %v", got, test.want)
			}
		})
	}
}

// readRateAt runs the window until closeAt and returns the FPS it reports to the
// host at the first poll at or after readAt.
func readRateAt(t *testing.T, test *timedTest, readAt time.Duration) float64 {
	t.Helper()
	rate := -1.0
	test.window.platform = &watchedWindow{timedWindow: test.system, before: func(time.Time) {
		if rate < 0 && !test.system.clock.Before(epoch.Add(readAt)) {
			rate = test.window.ReadGraphics().FPS
		}
	}}
	test.run(t, &test.host.fakeHost)
	return rate
}

// The rate counts the frames the host drew, not the presents: the surface is
// presented at every refresh, and a frame the host says is not new is no frame.
func TestFPSCountsFramesTheHostDrew(t *testing.T) {
	test := newTimedTest(3*time.Second, after(0, phaseEvent{kind: eventMapped}))
	calls := 0
	test.host.draw = func() { calls++; test.host.skipDraw = calls%2 == 0 }

	rate := readRateAt(t, test, 2500*time.Millisecond)

	if rate < 25 || rate > 35 {
		t.Errorf("FPS %v with one frame in two drawn (%d presents), want about 30", rate, test.presents())
	}
}

func TestFPSFallsToZeroWhenTheHostDrawsNothing(t *testing.T) {
	test := newTimedTest(3*time.Second, after(0, phaseEvent{kind: eventMapped}))
	calls := 0
	test.host.draw = func() { calls++; test.host.skipDraw = calls > 1 }

	rate := readRateAt(t, test, 2500*time.Millisecond)

	if rate != 0 || test.presents() < 100 {
		t.Errorf("FPS %v after %d presents, want 0 with the presents going on", rate, test.presents())
	}
}

func acquires(test *timedTest) int {
	count := 0
	for _, line := range test.log {
		if line == "acquire" {
			count++
		}
	}
	return count
}

// A frame the host says is not new is not acquired, drawn or presented: the
// window keeps what it showed, and nothing reaches the compositor.
func TestAFrameTheHostWantsNoMoreOfIsNotPresented(t *testing.T) {
	test := newTimedTest(5*time.Second, after(0, phaseEvent{kind: eventMapped}),
		after(2*time.Second, pointerEvent{at: image.Pt(5, 6)}))
	test.host.wants = func() bool { return false }
	test.host.ask = func(now time.Time) time.Time { return now.Add(100 * time.Millisecond) }

	test.run(t, test.host)

	if got := acquires(test); got != 1 || test.presents() != 1 {
		t.Errorf("%d acquires and %d presents in 5 s of a host with nothing new, want the first frame only", got, test.presents())
	}
	if test.host.updates < 20 {
		t.Errorf("%d updates, want the turns to go on at the host's pace", test.host.updates)
	}
}

// What the window system did to the window is shown, whatever the host says: a
// resize makes a new surface, and a map the first frame.
func TestAResizeIsPresentedWhateverTheHostWants(t *testing.T) {
	test := newTimedTest(3*time.Second, after(0, phaseEvent{kind: eventMapped}),
		after(time.Second, resizeEvent{pixels: image.Pt(800, 600), scale: 1}))
	test.host.wants = func() bool { return false }
	test.host.ask = func(now time.Time) time.Time { return now.Add(100 * time.Millisecond) }

	test.run(t, test.host)

	if got := test.presents(); got != 2 {
		t.Errorf("%d presents, want the map and the resize", got)
	}
}
