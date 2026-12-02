package wgpuwindow

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// ReadInput is what the devices did up to the tick Host.Update is being called
// for. Call it from Update. The slices are the caller's.
func (window *Window) ReadInput() render.InputState {
	state := window.state
	state.Typed, state.Down = slices.Clone(state.Typed), slices.Clone(state.Down)
	return state
}

// Run shows the window and runs host in it until the window is asked to close,
// and returns nil, or until host, the window or its surface fails. It runs once.
//
// Each turn of the loop takes in what the window system reports, calls
// host.Layout with the size in logical pixels, calls host.Update and
// host.Cursor for each tick that is owed, sixty a second, and, while the window
// is on screen, draws a frame with host.Draw. The presentation waits for the
// screen (vsync), which paces the loop; a turn that presents nothing waits for
// the next tick. A frame that Draw reports nothing new for is presented too,
// with the UI of the last one.
func (window *Window) Run(host render.Host) error {
	if window.use != useNew {
		return errors.New("wgpu window: Run runs once, before Close")
	}
	// A refused config leaves the window new, so that Close still releases it.
	if err := checkConfig(window.windowSystem, window.config); err != nil {
		return err
	}
	window.use = useRunning
	// Deferred first, so it runs last, once nothing of the loop uses the window.
	defer window.stopRunning()
	if system, ok := window.platform.(liveResizer); ok {
		system.onLiveResize(func(happened []event) { window.liveResize(host, happened) })
		defer system.onLiveResize(nil)
	}
	window.platform.show()
	scheduler, _ := host.(render.Scheduler)
	if scheduler != nil {
		scheduler.SetWaker(window)
	}
	window.scheduler, window.mustDraw = scheduler, true
	defer func() { window.scheduler = nil }()
	window.waking.Store(true)
	defer window.waking.Store(false)
	window.owed, window.asked = true, time.Time{}
	deadline := window.now()
	for {
		window.takeIn(deadline)
		if window.phase == phaseClosed {
			return nil
		}
		presented := false
		if window.phase != phaseFailed && window.turnDue(scheduler != nil) {
			presented = window.turn(host)
			if scheduler != nil {
				window.asked = scheduler.NextFrame()
			}
		}
		if window.phase == phaseFailed {
			return fmt.Errorf("wgpu window: %w", window.failure)
		}
		// The host closed the window in the turn.
		if window.phase == phaseClosed {
			return nil
		}
		deadline = nextTurn(window.now(), window.owed, window.inputs.held(), window.asked, scheduler != nil, presented, window.pacer.next)
	}
}

// Wake implements render.Waker: the loop of the window runs a turn, though no
// event came. Calls made before the loop takes the wake coalesce into one wake
// of the window system. After Run has returned it does nothing.
func (window *Window) Wake() {
	if !window.waking.Load() || window.woken.Swap(true) {
		return
	}
	window.platform.wake()
}

// turnDue reports whether a turn runs now. A host that is no Scheduler has one at
// every poll, which returns at the tick. For one that is, a turn waits for the
// tick, so that ticks are the pace, and runs when something is owed, a key or a
// button is held, or the host's time has come.
func (window *Window) turnDue(scheduler bool) bool {
	if !scheduler {
		return true
	}
	now := window.now()
	if !window.pacer.next.IsZero() && now.Before(window.pacer.next) {
		return false
	}
	askedDue := !window.asked.IsZero() && !now.Before(window.asked)
	return window.owed || window.inputs.held() || askedDue
}

// stopRunning ends a Run, and releases the window when Close was called in it.
func (window *Window) stopRunning() {
	asked := window.use == useClosing
	window.use = useRan
	if asked {
		window.Close()
	}
}

// takeIn polls the window system, waiting until deadline for it.
func (window *Window) takeIn(deadline time.Time) {
	window.events = window.platform.poll(deadline, window.events[:0])
	if window.woken.Swap(false) {
		window.owed = true
	}
	window.apply(window.events)
}

// apply takes in what has happened.
func (window *Window) apply(events []event) {
	now := window.now()
	for _, happened := range events {
		switch happened := happened.(type) {
		case phaseEvent:
			window.phase = transitions[window.phase][happened.kind]
			window.owed, window.mustDraw = true, true
		case failureEvent:
			window.fail(happened.err)
		case resizeEvent:
			window.pixels, window.scale = happened.pixels, happened.scale
			window.owed, window.mustDraw = true, true
		default:
			if window.inputs.apply(happened, now) {
				window.owed = true
			}
		}
	}
}

// liveResize takes in what happened up to a change of size the system reports
// while it holds the loop up, and runs a turn, so the window is drawn while it is
// dragged. A change the host makes from inside a turn is only taken in: the host
// is not run inside itself, and the next frame has the new size.
func (window *Window) liveResize(host render.Host, happened []event) {
	window.apply(happened)
	if window.inTurn || window.phase == phaseClosed || window.phase == phaseFailed {
		return
	}
	window.turn(host)
}

// fail moves to the failed phase. The first error is the one Run returns; after
// a request to close, none is.
func (window *Window) fail(err error) {
	if window.failure == nil {
		window.failure = err
	}
	window.phase = transitions[window.phase][eventFailed]
}

// turn runs the ticks that are owed and draws a frame, and reports whether one
// was presented.
func (window *Window) turn(host render.Host) bool {
	window.inTurn = true
	defer func() { window.inTurn = false }()
	// Every turn, as a host may change what it draws by what Layout is given.
	// The canvas it asks for is not used: the surface is the size of the window.
	host.Layout(window.logical(window.pixels.X), window.logical(window.pixels.Y), window.scale)
	for range window.pacer.due(window.now()) {
		// The host may have closed the window, in Layout or in the tick before.
		if window.phase == phaseClosed {
			return false
		}
		window.state = window.inputs.tick()
		if err := host.Update(); err != nil {
			window.fail(fmt.Errorf("update: %w", err))
			return false
		}
		if cursor := host.Cursor(); cursor != window.lastCursor {
			window.platform.setCursor(cursor)
			window.lastCursor = cursor
		}
	}
	if window.phase != phaseShown {
		// Nothing to draw: the frame is owed again when the window is shown.
		window.owed = false
		return false
	}
	if window.scheduler != nil && !window.mustDraw && window.configured == window.pixels && !window.scheduler.WantsDraw() {
		window.owed = false
		return false
	}
	presented, err := window.frame(host)
	if err != nil {
		window.fail(err)
	}
	if presented {
		window.owed, window.mustDraw = false, false
	}
	if watcher, ok := window.platform.(presentWatcher); ok && presented && err == nil {
		watcher.presented()
	}
	return presented
}

// logical is a length in pixels in logical ones, rounded up so that a canvas of
// that many covers the window.
func (window *Window) logical(pixels int) int { return int(math.Ceil(float64(pixels) / window.scale)) }

// frame draws one frame as the surface says to, and reports whether it was
// presented.
func (window *Window) frame(host render.Host) (bool, error) {
	if window.configured != window.pixels {
		if err := window.configure(); err != nil {
			return false, err
		}
	}
	action, err := window.presenter.acquire()
	if err != nil {
		return false, fmt.Errorf("acquire: %w", err)
	}
	switch action {
	case webgpu.SurfaceSkip:
		return false, nil
	case webgpu.SurfaceReconfigureThenSkip:
		return false, window.configure()
	case webgpu.SurfaceDraw, webgpu.SurfaceDrawThenReconfigure:
		drew := false
		draw := func(screen render.Canvas) bool {
			drew = host.Draw(screen)
			return drew
		}
		if err := window.presenter.present(draw); err != nil {
			return false, fmt.Errorf("present: %w", err)
		}
		// The surface is presented at every refresh; only a frame the host drew
		// is one the user sees change, which is what the rate counts.
		if drew {
			window.countFrame()
		}
		if action == webgpu.SurfaceDrawThenReconfigure {
			return true, window.configure()
		}
		return true, nil
	}
	return false, fmt.Errorf("acquire: surface action %d", action)
}

// framesWindow is how long frames the host drew are counted before the rate is
// renewed.
const framesWindow = time.Second

// countFrame notes a frame the host drew at the window's clock.
func (window *Window) countFrame() {
	now := window.now()
	window.framesLast = now
	if window.framesStart.IsZero() {
		window.framesStart = now
	}
	window.framesCount++
	elapsed := now.Sub(window.framesStart)
	if elapsed < framesWindow {
		return
	}
	window.framesPerSecond = float64(window.framesCount) / elapsed.Seconds()
	window.framesStart, window.framesCount = now, 0
}

func (window *Window) configure() error {
	if err := window.presenter.configure(window.pixels); err != nil {
		return fmt.Errorf("configure the surface: %w", err)
	}
	window.configured = window.pixels
	return nil
}

// Close releases the device, the surface, the window and what New opened.
// Release the offscreens of the Device first. A second call does nothing.
//
// Called inside Run, as by a host that quits, it releases nothing yet: the turn
// is using it all. It ends Run as a request to close does: the host's Update is
// not called again, nor Draw unless the call came from it, and Run releases
// everything as it returns nil. A host releases its offscreens before it calls
// Close.
func (window *Window) Close() {
	switch window.use {
	case useClosing, useClosed:
		return
	case useRunning:
		window.use = useClosing
		window.phase = transitions[window.phase][eventCloseRequested]
		return
	}
	window.use = useClosed
	if window.device != nil {
		window.device.Release()
	}
	window.presenter.close()
	window.platform.close()
}
