package window

import (
	"errors"
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

// x11Translator says what the events of an X11 window mean.
type x11Translator struct {
	// deleteWindow and protocols are the atoms WM_DELETE_WINDOW and
	// WM_PROTOCOLS.
	deleteWindow, protocols uint64
	// scale is the device scale factor, read once from the resources.
	scale float64
	// pressedAt is the time of the last press of each keycode that counted. An
	// input method sends a press it has looked at a second time, with the same
	// time. It is an array indexed by keycode.
	pressedAt [256]uint32
	// remapped is the key of each keycode under the keyboard mapping of the last
	// Remap; nil, before one, stands for x11Keys.
	remapped *[256]render.Key
}

// translate appends what happened means to into.
func (translator *x11Translator) translate(into []event, happened x11.Event) []event {
	switch happened := happened.(type) {
	case x11.Key:
		return translator.key(into, happened)
	case x11.Remap:
		keys := x11KeysOf(happened.Keysyms)
		translator.remapped = &keys
	case x11.Button:
		return translateButton(into, happened)
	case x11.Focus:
		// A keyboard grab, as a window manager makes while the window is moved
		// or its menu is open, does not take the focus away.
		if happened.Mode == x11.NotifyGrab || happened.Mode == x11.NotifyUngrab {
			return into
		}
		return append(into, focusEvent{focused: happened.In})
	case x11.Configure:
		pixels := image.Pt(max(int(happened.Width), 1), max(int(happened.Height), 1))
		return append(into, resizeEvent{pixels: pixels, scale: translator.scale})
	case x11.Map:
		if happened.Mapped {
			return append(into, phaseEvent{kind: eventMapped})
		}
		return append(into, phaseEvent{kind: eventUnmapped})
	case x11.ClientMessage:
		if happened.Type == translator.protocols && happened.Data == translator.deleteWindow {
			return append(into, phaseEvent{kind: eventCloseRequested})
		}
	case x11.Destroy:
		return append(into, failureEvent{err: errWindowDestroyed})
	case x11.Lost:
		return append(into, failureEvent{err: errConnectionLost})
	}
	return into
}

func (translator *x11Translator) key(into []event, happened x11.Key) []event {
	keys := &x11Keys
	if translator.remapped != nil {
		keys = translator.remapped
	}
	var key render.Key
	if happened.Keycode < uint32(len(keys)) {
		key = keys[happened.Keycode]
	}
	if !happened.Down {
		if key == render.KeyUnknown {
			return into
		}
		return append(into, keyEvent{key: key})
	}
	if key != render.KeyUnknown && translator.counts(happened.Keycode, happened.Time) {
		into = append(into, keyEvent{key: key, down: true})
	}
	// A press with Control or Alt is a shortcut, which types nothing.
	if happened.State&(x11.ControlMask|x11.Mod1Mask) != 0 || happened.Text == "" {
		return into
	}
	return append(into, textEvent{text: []rune(happened.Text)})
}

// counts reports whether a press at time is a new one, and not one an input
// method sends again after it has looked at it. The clock of the server wraps,
// so a time is later when it is less than half the clock ahead. The server
// never sends the time 0, which stands for no press yet.
func (translator *x11Translator) counts(keycode, time uint32) bool {
	last := translator.pressedAt[keycode]
	if last != 0 && int32(time-last) <= 0 {
		return false
	}
	translator.pressedAt[keycode] = time
	return true
}

// x11Buttons is the mouse button of each X button, zero where it is none.
//
// It is looked up by the number of the button on each button event, and the
// numbers are small and fixed by the protocol, so it is an array indexed by
// them; a map was rejected. Look again when the window reports more buttons
// than render has now, as the side buttons 8 and 9.
var x11Buttons = [...]render.MouseButtons{1: render.MouseLeft, 2: render.MouseMiddle, 3: render.MouseRight}

// x11Wheel is the step of the wheel each X button is, zero where it is none:
// X reports the wheel as buttons 4 to 7.
//
// It is looked up by the number of the button on each button event that is no
// mouse button, and is an array indexed by that number, as x11Buttons is; a map
// was rejected. Look again at a source of wheel movement that is not whole
// steps of buttons, as XInput 2's.
var x11Wheel = [...]wheelEvent{4: {dy: 1}, 5: {dy: -1}, 6: {dx: 1}, 7: {dx: -1}}

func translateButton(into []event, happened x11.Button) []event {
	// The number is the server's, so it is checked against each array.
	number := uint64(happened.Button)
	if number < uint64(len(x11Buttons)) && x11Buttons[number] != 0 {
		return append(into, buttonEvent{button: x11Buttons[number], down: happened.Down})
	}
	// A step of the wheel is a press and a release at once.
	if happened.Down && number < uint64(len(x11Wheel)) && x11Wheel[number] != (wheelEvent{}) {
		return append(into, x11Wheel[number])
	}
	return into
}

// cursorShapes is the glyph of the X cursor font (<X11/cursorfont.h>) that
// shows each cursor, indexed by render.Cursor: left_ptr, sb_h_double_arrow,
// sb_v_double_arrow, bottom_right_corner, bottom_left_corner and fleur. The
// array is looked up when the cursor changes; a map was rejected. Look again at
// a new render.Cursor. Ebitengine shows the cursors of the theme where
// libXcursor has them; these are the ones built into the server.
var cursorShapes = [render.CursorMove + 1]uint32{
	render.CursorDefault:    68,
	render.CursorResizeH:    108,
	render.CursorResizeV:    116,
	render.CursorResizeNWSE: 14,
	render.CursorResizeNESW: 12,
	render.CursorMove:       52,
}

// cursorShape is the glyph that shows cursor; an unknown one is shown as the
// default.
func cursorShape(cursor render.Cursor) uint32 {
	if int(cursor) >= len(cursorShapes) {
		cursor = render.CursorDefault
	}
	return cursorShapes[cursor]
}

// What the window cannot go on after.
var (
	errWindowDestroyed = errors.New("the window was destroyed")
	errConnectionLost  = errors.New("the connection to the X server is lost")
)
