package host

import (
	"image"
	"time"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// platform is the window system, as the loop uses it: an X11 window, an AppKit
// one, and a fake in tests.
type platform interface {
	// poll appends what has happened to into, where the pointer is now among it.
	// With nothing to report it first waits until deadline: a deadline that is
	// not after now does not wait, and the zero time waits until the window
	// system reports something or wake is called. A wake ends the wait without
	// an event.
	poll(deadline time.Time, into []event) []event
	// wake ends the wait of a poll, or the next one if none is waiting. It may be
	// called from any goroutine at any time, also after close, and does nothing
	// then.
	wake()
	// show puts the window on screen.
	show()
	// setCursor sets the shape of the pointer over the window.
	setCursor(cursor render.Cursor)
	// close destroys the window and leaves the window system.
	close()
}

// presenter is the surface of the window, as the loop uses it: that of
// wgpu-native, and a fake in tests.
//
// wgpu-native ends the process on much misuse of a surface, so the calls come in
// one order: configure before the first acquire; after an acquire that draws,
// present, which gives the texture back, before another acquire or configure.
type presenter interface {
	// configure sets the size of the surface in pixels. It fails, rather than
	// let the process end, when the surface takes nothing any more, as when its
	// window is gone.
	configure(pixels image.Point) error
	// acquire gets the texture of the next frame and says what the frame does.
	// A texture is held when the action draws.
	acquire() (webgpu.SurfaceAction, error)
	// present lets draw paint the frame on the held texture and shows it. What
	// draw returns is what render.Host's Draw did: false lays the UI of the last
	// frame that drew. After an error nothing is shown and nothing is held.
	present(draw func(render.Canvas) bool) error
	// describe is the adapter the surface presents with and the release of
	// wgpu-native behind it.
	describe() (webgpu.AdapterInfo, string)
	// close releases the surface and what draws on it.
	close()
}

// liveResizer is a platform whose poll does not return while the user resizes
// the window, as on macOS, where AppKit runs a loop of its own for the drag.
type liveResizer interface {
	// onLiveResize sets what the platform calls, from inside a poll or any other
	// call of it, when the size of the window has changed, with what happened up
	// to then, which the poll does not report again. Nil sets none.
	onLiveResize(redraw func(happened []event))
}

// presentWatcher is a platform that wants to know of each frame the loop
// presented, as AppKit does: a window enters full screen only after one buffer
// swap, so the first presented frame is what it waits for.
type presentWatcher interface {
	// presented is called inside the turn that presented a frame, after the frame
	// and what it needed, as the surface configured again, are done. The system
	// may deliver a change of size from inside it, which is taken in like one
	// inside a poll: the host is not run again within this turn.
	presented()
}
