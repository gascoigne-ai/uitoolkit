package wgpuwindow

import (
	"image"
	"reflect"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoa"
)

// The virtual key codes the tests use (testdata/virtual-keycodes.txt).
const (
	vkA            = 0x00
	vkC            = 0x08
	vkCommand      = 0x37
	vkRightCommand = 0x36
	vkShift        = 0x38
	vkRightShift   = 0x3C
	vkCapsLock     = 0x39
	vkOption       = 0x3A
	vkControl      = 0x3B
	vkFunction     = 0x3F
)

// translated is what one translator makes of the events, in order.
func translated(translator *cocoaTranslator, happened ...cocoa.Event) []event {
	var into []event
	for _, one := range happened {
		into = translator.translate(into, one)
	}
	return into
}

func wantEvents(t *testing.T, got []event, want ...event) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("translated to %#v, want %#v", got, want)
	}
}

func vkDown(code uint16, flags uint64) cocoa.Key {
	return cocoa.Key{Down: true, Code: code, Flags: flags}
}

func vkUp(code uint16, flags uint64) cocoa.Key { return cocoa.Key{Code: code, Flags: flags} }

func flagsChanged(code uint16, flags uint64) cocoa.FlagsChanged {
	return cocoa.FlagsChanged{Code: code, Flags: flags}
}

func TestACocoaKeyGoesDownAndUp(t *testing.T) {
	tests := []struct {
		name     string
		happened []cocoa.Event
		want     []event
	}{
		{"down and up", []cocoa.Event{vkDown(vkA, 0), vkUp(vkA, 0)},
			[]event{press(render.KeyA), release(render.KeyA)}},
		{"the system's repeat is one press", []cocoa.Event{vkDown(vkA, 0), vkDown(vkA, 0), vkDown(vkA, 0)},
			[]event{press(render.KeyA)}},
		{"up of a key that never went down", []cocoa.Event{vkUp(vkA, 0)}, nil},
		{"a code with no key", []cocoa.Event{vkDown(vkFunction, 0), vkDown(0x7F, 0)}, nil},
		{"a code past the table", []cocoa.Event{vkDown(0x80, 0), vkDown(0xFFFF, 0)}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened...), test.want...)
		})
	}
}

// AppKit says that a modifier changed, not which way. Ebitengine takes the flag
// of that kind of modifier: while it is set the key goes the other way than it
// last went, and once it is clear the key is up. So Caps Lock is held while the
// lock is on.
func TestCocoaFlagsChangedTellsPressFromRelease(t *testing.T) {
	tests := []struct {
		name     string
		happened []cocoa.Event
		want     []event
	}{
		{"one side down and up", []cocoa.Event{
			flagsChanged(vkShift, cocoa.FlagShift), flagsChanged(vkShift, 0)},
			[]event{press(render.KeyShiftLeft), release(render.KeyShiftLeft)}},
		{"the second side goes up while the first holds the flag", []cocoa.Event{
			flagsChanged(vkShift, cocoa.FlagShift), flagsChanged(vkRightShift, cocoa.FlagShift),
			flagsChanged(vkRightShift, cocoa.FlagShift), flagsChanged(vkShift, 0)},
			[]event{
				press(render.KeyShiftLeft), press(render.KeyShiftRight),
				release(render.KeyShiftRight), release(render.KeyShiftLeft),
			}},
		{"caps lock is held while the lock is on", []cocoa.Event{
			flagsChanged(vkCapsLock, cocoa.FlagCapsLock), flagsChanged(vkCapsLock, 0)},
			[]event{press(render.KeyCapsLock), release(render.KeyCapsLock)}},
		{"the flag of another modifier does not count", []cocoa.Event{flagsChanged(vkControl, cocoa.FlagShift)},
			// Control is not down, so nothing goes up either; the Shift the flags
			// report is not in them for a key event to reconcile.
			nil},
		{"a key with no modifier flag", []cocoa.Event{flagsChanged(vkFunction, 1<<23)}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened...), test.want...)
		})
	}
}

// On macOS the modifiers are held to the flags of every key event, as a release
// that went elsewhere is never reported. Ebitengine does so at a press, and
// after every poll; at a release the window does it a poll's end earlier, which
// no tick can tell.
func TestACocoaKeyEventReconcilesTheModifiers(t *testing.T) {
	tests := []struct {
		name     string
		happened []cocoa.Event
		want     []event
	}{
		{"a flag with neither side down presses the left", []cocoa.Event{vkDown(vkA, cocoa.FlagShift)},
			[]event{press(render.KeyA), press(render.KeyShiftLeft)}},
		{"or the side pressed last", []cocoa.Event{
			flagsChanged(vkRightCommand, cocoa.FlagCommand), flagsChanged(vkRightCommand, 0),
			vkDown(vkA, cocoa.FlagCommand)},
			[]event{
				press(render.KeyMetaRight), release(render.KeyMetaRight),
				press(render.KeyA), press(render.KeyMetaRight),
			}},
		{"a clear flag lets both sides go", []cocoa.Event{
			flagsChanged(vkShift, cocoa.FlagShift), flagsChanged(vkRightShift, cocoa.FlagShift), vkDown(vkA, 0)},
			[]event{
				press(render.KeyShiftLeft), press(render.KeyShiftRight), press(render.KeyA),
				release(render.KeyShiftLeft), release(render.KeyShiftRight),
			}},
		{"each of the four", []cocoa.Event{
			vkDown(vkA, cocoa.FlagControl|cocoa.FlagShift|cocoa.FlagOption|cocoa.FlagCommand)},
			[]event{
				press(render.KeyA), press(render.KeyControlLeft), press(render.KeyShiftLeft),
				press(render.KeyAltLeft), press(render.KeyMetaLeft),
			}},
		{"not Caps Lock", []cocoa.Event{vkDown(vkA, cocoa.FlagCapsLock)}, []event{press(render.KeyA)}},
		{"a repeat reconciles nothing", []cocoa.Event{vkDown(vkA, 0), vkDown(vkA, cocoa.FlagShift)},
			[]event{press(render.KeyA)}},
		{"a key up does", []cocoa.Event{vkDown(vkA, 0), vkUp(vkA, cocoa.FlagOption)},
			[]event{press(render.KeyA), release(render.KeyA), press(render.KeyAltLeft)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened...), test.want...)
		})
	}
}

// Ebitengine asks the system for the modifiers after every poll, so one held
// through Command+Tab is down again, and one released in another program goes
// up.
func TestTheSystemsModifiersAreReconciledEveryPoll(t *testing.T) {
	translator := &cocoaTranslator{}
	steps := []struct {
		name     string
		happened cocoa.Event
		want     []event
	}{
		{"held now", cocoa.Modifiers{Flags: cocoa.FlagCommand}, []event{press(render.KeyMetaLeft)}},
		{"held still", cocoa.Modifiers{Flags: cocoa.FlagCommand}, nil},
		{"the focus goes", cocoa.Focus{}, []event{focusEvent{}}},
		{"held through it", cocoa.Modifiers{Flags: cocoa.FlagCommand}, []event{press(render.KeyMetaLeft)}},
		{"let go", cocoa.Modifiers{}, []event{release(render.KeyMetaLeft)}},
		{"gone", cocoa.Modifiers{}, nil},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			wantEvents(t, translated(translator, step.happened), step.want...)
		})
	}
}

func TestALostFocusForgetsTheCocoaKeys(t *testing.T) {
	translator := &cocoaTranslator{}
	translated(translator, vkDown(vkA, 0), flagsChanged(vkShift, cocoa.FlagShift))

	wantEvents(t, translated(translator, cocoa.Focus{}), focusEvent{})
	// The keys are up: a press counts again, and Shift goes down.
	wantEvents(t, translated(translator, vkDown(vkA, 0)), press(render.KeyA))
	wantEvents(t, translated(translator, flagsChanged(vkShift, cocoa.FlagShift)), press(render.KeyShiftLeft))
	wantEvents(t, translated(translator, cocoa.Focus{In: true}), focusEvent{focused: true})
}

// Command+A must type nothing. Ebitengine drops the text that comes while
// Command is held; Option types its characters.
func TestOnlyCommandKeepsACocoaTextFromBeingTyped(t *testing.T) {
	tests := []struct {
		name  string
		flags uint64
		want  []event
	}{
		{"alone", 0, []event{textEvent{text: []rune("å é")}}},
		{"with Option and Shift", cocoa.FlagOption | cocoa.FlagShift, []event{textEvent{text: []rune("å é")}}},
		{"with Control", cocoa.FlagControl, []event{textEvent{text: []rune("å é")}}},
		{"with Command", cocoa.FlagCommand, nil},
		{"with Command and Option", cocoa.FlagCommand | cocoa.FlagOption, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, cocoa.Text{Text: "å é", Flags: test.flags}), test.want...)
		})
	}
	wantEvents(t, translated(&cocoaTranslator{}, cocoa.Text{}))
}

// AppKit gives the function keys as text of its private code points, from
// U+F700; U+F8FF ends the range.
func TestFunctionKeyCodePointsAreNotTyped(t *testing.T) {
	in := &inputs{}
	feed(in, translated(&cocoaTranslator{}, cocoa.Text{Text: "a\uf700\uf704\uf7ff\uf800\uf8ff\x7f\x03\x1b\rb"})...)

	if got := string(in.tick().Typed); got != "ab" {
		t.Errorf("typed %q, want %q", got, "ab")
	}
}

func TestPreciseScrollIsScaledByATenth(t *testing.T) {
	tests := []struct {
		name     string
		happened cocoa.Scroll
		want     []event
	}{
		{"steps of a wheel", cocoa.Scroll{DX: -1, DY: 3}, []event{wheelEvent{dx: -1, dy: 3}}},
		{"precise", cocoa.Scroll{DX: 5, DY: -20, Precise: true}, []event{wheelEvent{dx: 0.5, dy: -2}}},
		{"nothing", cocoa.Scroll{Precise: true}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened), test.want...)
		})
	}
}

func TestCocoaButtons(t *testing.T) {
	tests := []struct {
		number int
		want   render.MouseButtons
	}{{0, render.MouseLeft}, {1, render.MouseRight}, {2, render.MouseMiddle}, {3, 0}, {31, 0}, {-1, 0}}
	for _, test := range tests {
		var want []event
		if test.want != 0 {
			want = []event{buttonEvent{button: test.want, down: true}, buttonEvent{button: test.want}}
		}
		got := translated(&cocoaTranslator{},
			cocoa.Button{Number: test.number, Down: true}, cocoa.Button{Number: test.number})
		wantEvents(t, got, want...)
	}
}

// AppKit counts from the bottom in points; the window counts from the top in
// pixels, cut toward zero as Ebitengine cuts its pointer.
func TestCocoaPointerIsInPixelsFromTheTopLeft(t *testing.T) {
	tests := []struct {
		name     string
		happened cocoa.Pointer
		want     image.Point
	}{
		{"inside", cocoa.Pointer{X: 10, Y: 100, Height: 240, Scale: 2}, image.Pt(20, 280)},
		{"between pixels", cocoa.Pointer{X: 10.75, Y: 0.3, Height: 240, Scale: 1}, image.Pt(10, 239)},
		{"left of and above the window", cocoa.Pointer{X: -2.25, Y: 242.75, Height: 240, Scale: 2}, image.Pt(-4, -5)},
		{"just outside is cut to the edge", cocoa.Pointer{X: -0.25, Y: 240.25, Height: 240, Scale: 1}, image.Pt(0, 0)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened), pointerEvent{at: test.want})
		})
	}
}

func TestCocoaWindowEvents(t *testing.T) {
	tests := []struct {
		name     string
		happened cocoa.Event
		want     event
	}{
		{"a resize", cocoa.Resize{Width: 640, Height: 480, Scale: 2}, resizeEvent{pixels: image.Pt(640, 480), scale: 2}},
		{"an empty view keeps a pixel", cocoa.Resize{Scale: 2}, resizeEvent{pixels: image.Pt(1, 1), scale: 2}},
		{"no scale is 1", cocoa.Resize{Width: 3, Height: 4}, resizeEvent{pixels: image.Pt(3, 4), scale: 1}},
		{"on screen", cocoa.Visibility{Visible: true}, phaseEvent{kind: eventMapped}},
		{"into the Dock", cocoa.Visibility{}, phaseEvent{kind: eventUnmapped}},
		{"a request to close", cocoa.CloseRequest{}, phaseEvent{kind: eventCloseRequested}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantEvents(t, translated(&cocoaTranslator{}, test.happened), test.want)
		})
	}
}

// The cursors are the ones Ebitengine shows on macOS.
func TestCocoaCursors(t *testing.T) {
	want := map[render.Cursor]cocoa.CursorShape{
		render.CursorDefault:    {Fallback: "arrowCursor"},
		render.CursorResizeH:    {Private: "_windowResizeEastWestCursor", Fallback: "resizeLeftRightCursor"},
		render.CursorResizeV:    {Private: "_windowResizeNorthSouthCursor", Fallback: "resizeUpDownCursor"},
		render.CursorResizeNWSE: {Private: "_windowResizeNorthWestSouthEastCursor", Fallback: "arrowCursor"},
		render.CursorResizeNESW: {Private: "_windowResizeNorthEastSouthWestCursor", Fallback: "arrowCursor"},
		render.CursorMove:       {Image: "move", Fallback: "closedHandCursor"},
		render.CursorMove + 1:   {Fallback: "arrowCursor"},
	}
	for cursor, shape := range want {
		if got := cocoaCursor(cursor); got != shape {
			t.Errorf("cursor %d is %+v, want %+v", cursor, got, shape)
		}
	}
}
