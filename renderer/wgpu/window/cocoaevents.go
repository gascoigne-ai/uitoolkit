package wgpuwindow

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoa"
)

// cocoaTranslator says what the events of a Cocoa window mean, as Ebitengine
// 2.10.5 does on macOS (its GLFW, in internal/glfw, and internal/ui).
//
// It remembers the keys as two things report them. The events of the view say
// which keys go down and up. The flags, of every key event and of the system
// after every poll, say which kinds of modifier are held, and the sides of a
// modifier are held to them, as macOS may keep a release to itself.
// (Ebitengine reads the flags of an event at a press only; those of a release
// are read again at the end of the same poll.)
type cocoaTranslator struct {
	// byEvent are the keys the view's events have down. An array indexed by
	// render.Key.
	byEvent [render.KeyMax + 1]bool
	// reported are the keys that were last reported down, and pressedAt when
	// each was, counted in presses; zero is never.
	reported  [render.KeyMax + 1]bool
	pressedAt [render.KeyMax + 1]uint64
	presses   uint64
}

// cocoaModifiers are the kinds of modifier the flags say are held, with the keys
// of each, in the order they are reconciled.
var cocoaModifiers = []struct {
	flag        uint64
	left, right render.Key
}{
	{cocoa.FlagControl, render.KeyControlLeft, render.KeyControlRight},
	{cocoa.FlagShift, render.KeyShiftLeft, render.KeyShiftRight},
	{cocoa.FlagOption, render.KeyAltLeft, render.KeyAltRight},
	{cocoa.FlagCommand, render.KeyMetaLeft, render.KeyMetaRight},
}

// cocoaFlagOf is the flag that says a key's kind of modifier is held, or that
// Caps Lock is on; zero for a key that is neither.
func cocoaFlagOf(key render.Key) uint64 {
	if key == render.KeyCapsLock {
		return cocoa.FlagCapsLock
	}
	for _, modifier := range cocoaModifiers {
		if key == modifier.left || key == modifier.right {
			return modifier.flag
		}
	}
	return 0
}

// translate appends what happened means to into.
func (translator *cocoaTranslator) translate(into []event, happened cocoa.Event) []event {
	switch happened := happened.(type) {
	case cocoa.Key:
		return translator.key(into, cocoaKey(happened.Code), happened.Down, happened.Flags)
	case cocoa.FlagsChanged:
		key := cocoaKey(happened.Code)
		// While the flag is set, the key goes the other way than it last went.
		down := happened.Flags&cocoaFlagOf(key) != 0 && !translator.byEvent[key]
		return translator.key(into, key, down, happened.Flags)
	case cocoa.Modifiers:
		return translator.reconcile(into, happened.Flags)
	case cocoa.Text:
		// What comes while Command is held is a shortcut, which types nothing.
		if happened.Flags&cocoa.FlagCommand != 0 || happened.Text == "" {
			return into
		}
		return append(into, textEvent{text: []rune(happened.Text)})
	case cocoa.Button:
		return translateCocoaButton(into, happened)
	case cocoa.Scroll:
		return translateCocoaScroll(into, happened)
	case cocoa.Pointer:
		// Cut toward zero, as Ebitengine cuts its pointer.
		at := image.Pt(int(happened.X*happened.Scale), int((happened.Height-happened.Y)*happened.Scale))
		return append(into, pointerEvent{at: at})
	case cocoa.Focus:
		if !happened.In {
			// inputs releases every key at this event.
			translator.byEvent, translator.reported = [render.KeyMax + 1]bool{}, [render.KeyMax + 1]bool{}
		}
		return append(into, focusEvent{focused: happened.In})
	case cocoa.Resize:
		pixels := image.Pt(max(int(happened.Width), 1), max(int(happened.Height), 1))
		scale := happened.Scale
		if scale <= 0 {
			scale = 1
		}
		return append(into, resizeEvent{pixels: pixels, scale: scale})
	case cocoa.Visibility:
		if happened.Visible {
			return append(into, phaseEvent{kind: eventMapped})
		}
		return append(into, phaseEvent{kind: eventUnmapped})
	case cocoa.CloseRequest:
		return append(into, phaseEvent{kind: eventCloseRequested})
	}
	return into
}

// cocoaKey is the key of a virtual key code, KeyUnknown for one that has none.
func cocoaKey(code uint16) render.Key {
	if int(code) >= len(cocoaKeys) {
		return render.KeyUnknown
	}
	return cocoaKeys[code]
}

// key takes in an event of one key. The system's repeat, a press of a key that
// is down, and the release of one that is not, say nothing, not even by their
// flags.
func (translator *cocoaTranslator) key(into []event, key render.Key, down bool, flags uint64) []event {
	if key == render.KeyUnknown || down == translator.byEvent[key] {
		return into
	}
	translator.byEvent[key] = down
	into = translator.report(into, key, down)
	return translator.reconcile(into, flags)
}

// reconcile holds the modifiers to flags: where a kind is held and neither side
// is down, the side pressed last goes down, the left before any was; where it is
// not held, both sides go up.
func (translator *cocoaTranslator) reconcile(into []event, flags uint64) []event {
	for _, modifier := range cocoaModifiers {
		left, right := modifier.left, modifier.right
		if flags&modifier.flag == 0 {
			into = translator.report(into, left, false)
			into = translator.report(into, right, false)
			continue
		}
		if translator.reported[left] || translator.reported[right] {
			continue
		}
		side := left
		if translator.pressedAt[right] > translator.pressedAt[left] {
			side = right
		}
		into = translator.report(into, side, true)
	}
	return into
}

// report appends the key going down or up, unless that is what was last said of
// it.
func (translator *cocoaTranslator) report(into []event, key render.Key, down bool) []event {
	if translator.reported[key] == down {
		return into
	}
	translator.reported[key] = down
	if down {
		translator.presses++
		translator.pressedAt[key] = translator.presses
	}
	return append(into, keyEvent{key: key, down: down})
}

// cocoaButtons is the mouse button of each buttonNumber of AppKit; the ones past
// the middle are none.
var cocoaButtons = [...]render.MouseButtons{0: render.MouseLeft, 1: render.MouseRight, 2: render.MouseMiddle}

func translateCocoaButton(into []event, happened cocoa.Button) []event {
	if happened.Number < 0 || happened.Number >= len(cocoaButtons) {
		return into
	}
	return append(into, buttonEvent{button: cocoaButtons[happened.Number], down: happened.Down})
}

// preciseScrollStep is the wheel step a point of a precise scroll is, as of a
// touchpad.
const preciseScrollStep = 0.1

func translateCocoaScroll(into []event, happened cocoa.Scroll) []event {
	dx, dy := happened.DX, happened.DY
	if happened.Precise {
		dx, dy = dx*preciseScrollStep, dy*preciseScrollStep
	}
	if dx == 0 && dy == 0 {
		return into
	}
	return append(into, wheelEvent{dx: dx, dy: dy})
}

// cocoaCursors is the cursor of AppKit that shows each render.Cursor, the ones
// Ebitengine shows. An array indexed by render.Cursor. The class methods whose
// names start with _ are not in Apple's headers, so each has a public one to
// fall back to.
var cocoaCursors = [render.CursorMove + 1]cocoa.CursorShape{
	render.CursorDefault:    {Fallback: "arrowCursor"},
	render.CursorResizeH:    {Private: "_windowResizeEastWestCursor", Fallback: "resizeLeftRightCursor"},
	render.CursorResizeV:    {Private: "_windowResizeNorthSouthCursor", Fallback: "resizeUpDownCursor"},
	render.CursorResizeNWSE: {Private: "_windowResizeNorthWestSouthEastCursor", Fallback: "arrowCursor"},
	render.CursorResizeNESW: {Private: "_windowResizeNorthEastSouthWestCursor", Fallback: "arrowCursor"},
	render.CursorMove:       {Image: "move", Fallback: "closedHandCursor"},
}

// cocoaCursor is the cursor of AppKit that shows cursor; an unknown one is shown
// as the default.
func cocoaCursor(cursor render.Cursor) cocoa.CursorShape {
	if int(cursor) >= len(cocoaCursors) {
		cursor = render.CursorDefault
	}
	return cocoaCursors[cursor]
}
