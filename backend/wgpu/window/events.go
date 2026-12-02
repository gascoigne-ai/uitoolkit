package wgpuwindow

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// event is what a platform reports. The set is closed, a type for each kind, so
// no kind carries the fields of another.
type event interface{ isEvent() }

// keyEvent is a physical key going down or up. The system's key repeat is a
// keyEvent that goes down again, which inputs tells by the key being down
// already.
type keyEvent struct {
	key  render.Key
	down bool
}

// textEvent is committed text.
type textEvent struct{ text []rune }

// pointerEvent is where the pointer is, in pixels of the surface from its top
// left; outside the window it is negative or past the size.
type pointerEvent struct{ at image.Point }

// buttonEvent is one mouse button going down or up.
type buttonEvent struct {
	button render.MouseButtons
	down   bool
}

// wheelEvent is wheel movement: up and left are positive, as Ebitengine has
// them.
type wheelEvent struct{ dx, dy float64 }

// focusEvent is the window getting or losing the keyboard.
type focusEvent struct{ focused bool }

// resizeEvent is the size of the surface in pixels, at least 1 a side, and the
// device scale factor.
type resizeEvent struct {
	pixels image.Point
	scale  float64
}

// phaseEvent moves the window to another phase.
type phaseEvent struct{ kind phaseEventKind }

// failureEvent is what the platform cannot go on after: the window or the
// connection to the window system is gone. Run returns err.
type failureEvent struct{ err error }

func (keyEvent) isEvent()     {}
func (textEvent) isEvent()    {}
func (pointerEvent) isEvent() {}
func (buttonEvent) isEvent()  {}
func (wheelEvent) isEvent()   {}
func (focusEvent) isEvent()   {}
func (resizeEvent) isEvent()  {}
func (phaseEvent) isEvent()   {}
func (failureEvent) isEvent() {}
