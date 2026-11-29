package window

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
	window.use = useRan
	window.platform.show()
	var wait time.Duration
	for {
		window.takeIn(wait)
		if window.phase == phaseClosed {
			return nil
		}
		presented := false
		if window.phase != phaseFailed {
			presented = window.turn(host)
		}
		if window.phase == phaseFailed {
			return fmt.Errorf("wgpu window: %w", window.failure)
		}
		wait = 0
		if !presented {
			wait = window.pacer.wait(window.now())
		}
	}
}

// takeIn polls the window system, waiting at most wait for it.
func (window *Window) takeIn(wait time.Duration) {
	window.events = window.platform.poll(wait, window.events[:0])
	now := window.now()
	for _, happened := range window.events {
		switch happened := happened.(type) {
		case phaseEvent:
			window.phase = transitions[window.phase][happened.kind]
		case failureEvent:
			window.fail(happened.err)
		case resizeEvent:
			window.pixels, window.scale = happened.pixels, happened.scale
		default:
			window.inputs.apply(happened, now)
		}
	}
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
	// Every turn, as a host may change what it draws by what Layout is given.
	// The canvas it asks for is not used: the surface is the size of the window.
	host.Layout(window.logical(window.pixels.X), window.logical(window.pixels.Y), window.scale)
	for range window.pacer.due(window.now()) {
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
		return false
	}
	presented, err := window.frame(host)
	if err != nil {
		window.fail(err)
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
		if err := window.presenter.present(host.Draw); err != nil {
			return false, fmt.Errorf("present: %w", err)
		}
		if action == webgpu.SurfaceDrawThenReconfigure {
			return true, window.configure()
		}
		return true, nil
	}
	return false, fmt.Errorf("acquire: surface action %d", action)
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
func (window *Window) Close() {
	if window.use == useClosed {
		return
	}
	window.use = useClosed
	if window.device != nil {
		window.device.Release()
	}
	window.presenter.close()
	window.platform.close()
}
