package render

import "time"

// Scheduler is a Host that says when it next wants a frame, so that a renderer
// draws nothing while it has nothing to show. A Host that is not a Scheduler is
// run as it always was: a turn at every tick, whether or not anything changed.
//
// A renderer runs a turn when the host asked for one that is due, and also, with
// no ask, whenever the input changed, the window had an event (a resize, a map
// or unmap, an expose, a close request) or Wake was called, and on every tick
// while any key or mouse button is held (InputState.Down counts ticks, so a
// held key needs them). A turn is Layout, one or more ticks (Update, then
// Cursor) and one Draw. While a Scheduler host is idle there are no ticks:
// Update is not called sixty times a second, and a host that counts ticks for a
// timer must ask for the time it needs.
type Scheduler interface {
	// NextFrame is when the host next wants a turn. The zero time says never: the
	// renderer sleeps until the input changes, the window reports something or
	// Wake is called. A time that is not after now says as soon as the pace of
	// the renderer allows; a later one, at that time. The renderer calls it on
	// the goroutine that calls the host, before each sleep, and does not keep the
	// answer: the host is asked again after every turn and every wake.
	NextFrame() time.Time
	// SetWaker hands the host the Waker of the window, once, before the first
	// turn.
	SetWaker(waker Waker)
	// WantsDraw is whether a Draw now would show anything new. It is called after
	// the ticks of a turn, before the renderer takes a frame from the screen;
	// false makes the renderer take none, draw none and present none, so a window
	// that shows nothing new costs the compositor nothing. It is not asked for a
	// frame the window system makes necessary, as the first after a map or a
	// resize. It must not change what Draw draws.
	WantsDraw() bool
}

// Waker makes a sleeping renderer run a turn. It is how a goroutine of the host
// says that something changed, as the end of a read it started.
type Waker interface {
	// Wake ends the sleep of the renderer. It may be called from any goroutine.
	// Calls made while a turn is owed coalesce into it. After the renderer's Run
	// has returned it does nothing.
	Wake()
}
