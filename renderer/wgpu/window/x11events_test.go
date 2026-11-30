package window

import (
	"errors"
	"image"
	"reflect"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

const (
	testDelete    = 300
	testProtocols = 301
	// keycodeA and keycodeEqual are those of the keys A and = on an evdev
	// server (testdata/xkb-keycodes.txt).
	keycodeA     = 38
	keycodeEqual = 21
)

func TestX11EventsBecomeWindowEvents(t *testing.T) {
	tests := []struct {
		name     string
		happened []x11.Event
		want     []event
	}{
		{"a key press types", []x11.Event{x11.Key{Down: true, Keycode: keycodeA, Time: 5, Text: "a"}},
			[]event{keyEvent{key: render.KeyA, down: true}, textEvent{text: []rune("a")}}},
		{"a shifted press types", []x11.Event{x11.Key{Down: true, Keycode: keycodeA, State: x11.ShiftMask, Time: 5, Text: "A"}},
			[]event{keyEvent{key: render.KeyA, down: true}, textEvent{text: []rune("A")}}},
		{"a release", []x11.Event{x11.Key{Keycode: keycodeA, Time: 5}}, []event{keyEvent{key: render.KeyA}}},
		// What an input method commits may come with no key.
		{"a commit without a key", []x11.Event{x11.Key{Down: true, Time: 5, Text: "かな"}},
			[]event{textEvent{text: []rune("かな")}}},
		{"an unknown key", []x11.Event{x11.Key{Down: true, Keycode: 255, Time: 5}}, nil},
		{"a keycode past the table", []x11.Event{x11.Key{Down: true, Keycode: 1 << 31, Time: 5}}, nil},
		// An input method that has looked at a press sends it again.
		{"a press sent twice counts once and types", []x11.Event{
			x11.Key{Down: true, Keycode: keycodeA, Time: 5},
			x11.Key{Down: true, Keycode: keycodeA, Time: 5, Text: "a"},
		}, []event{keyEvent{key: render.KeyA, down: true}, textEvent{text: []rune("a")}}},
		{"an older press sent late counts once", []x11.Event{
			x11.Key{Down: true, Keycode: keycodeA, Time: 50},
			x11.Key{Down: true, Keycode: keycodeA, Time: 49},
		}, []event{keyEvent{key: render.KeyA, down: true}}},
		{"the clock of the server wraps", []x11.Event{
			x11.Key{Down: true, Keycode: keycodeA, Time: 1<<32 - 2},
			x11.Key{Down: true, Keycode: keycodeA, Time: 3},
		}, []event{keyEvent{key: render.KeyA, down: true}, keyEvent{key: render.KeyA, down: true}}},
		{"buttons 1 to 3", []x11.Event{
			x11.Button{Down: true, Button: 1}, x11.Button{Down: true, Button: 2}, x11.Button{Button: 3},
		}, []event{
			buttonEvent{button: render.MouseLeft, down: true}, buttonEvent{button: render.MouseMiddle, down: true},
			buttonEvent{button: render.MouseRight},
		}},
		{"buttons 4 to 7 step the wheel once", []x11.Event{
			x11.Button{Down: true, Button: 4}, x11.Button{Button: 4}, x11.Button{Down: true, Button: 5},
			x11.Button{Down: true, Button: 6}, x11.Button{Down: true, Button: 7}, x11.Button{Button: 7},
		}, []event{wheelEvent{dy: 1}, wheelEvent{dy: -1}, wheelEvent{dx: 1}, wheelEvent{dx: -1}}},
		{"the buttons past 7 do nothing", []x11.Event{x11.Button{Down: true, Button: 8}, x11.Button{Down: true}}, nil},
		{"focus", []x11.Event{x11.Focus{In: true}, x11.Focus{}}, []event{focusEvent{focused: true}, focusEvent{}}},
		// A keyboard grab, as a window manager makes to move a window, does not
		// take the focus away.
		{"a grab keeps the focus", []x11.Event{x11.Focus{Mode: x11.NotifyGrab}, x11.Focus{In: true, Mode: x11.NotifyUngrab}}, nil},
		{"a size", []x11.Event{x11.Configure{Width: 300, Height: 200}},
			[]event{resizeEvent{pixels: image.Pt(300, 200), scale: 1.5}}},
		{"a size is at least 1 a side", []x11.Event{x11.Configure{Width: 0, Height: -4}},
			[]event{resizeEvent{pixels: image.Pt(1, 1), scale: 1.5}}},
		{"map and unmap", []x11.Event{x11.Map{Mapped: true}, x11.Map{}},
			[]event{phaseEvent{kind: eventMapped}, phaseEvent{kind: eventUnmapped}}},
		{"a key only the keyboard mapping names", []x11.Event{remap93(0xffd5), x11.Key{Down: true, Keycode: 93, Time: 5}},
			[]event{keyEvent{key: render.KeyF24, down: true}}},
		{"a remap takes the key away", []x11.Event{remap93(0xffd5), remap93(0), x11.Key{Down: true, Keycode: 93, Time: 5}},
			nil},
		{"the request to close", []x11.Event{x11.ClientMessage{Type: testProtocols, Data: testDelete}},
			[]event{phaseEvent{kind: eventCloseRequested}}},
		{"another message", []x11.Event{
			x11.ClientMessage{Type: testProtocols, Data: 1}, x11.ClientMessage{Type: 1, Data: testDelete},
		}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			translator := &x11Translator{deleteWindow: testDelete, protocols: testProtocols, scale: 1.5}

			var got []event
			for _, happened := range test.happened {
				got = translator.translate(got, happened)
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("events %#v, want %#v", got, test.want)
			}
		})
	}
}

// Ebitengine types nothing while Control or Alt is held: Ctrl+= zooms the
// showcase and must not also type = into a field.
func TestControlAndAltChordsTypeNothing(t *testing.T) {
	for name, state := range map[string]uint32{
		"Control": x11.ControlMask, "Alt": x11.Mod1Mask, "Control+Shift": x11.ControlMask | x11.ShiftMask,
	} {
		t.Run(name, func(t *testing.T) {
			translator := &x11Translator{}

			got := translator.translate(nil,
				x11.Key{Down: true, Keycode: keycodeEqual, State: state, Time: 5, Text: "="})

			if want := []event{keyEvent{key: render.KeyEqual, down: true}}; !reflect.DeepEqual(got, want) {
				t.Errorf("events %#v, want the key alone", got)
			}
		})
	}
}

// AltGr types the third character of a key, and Caps Lock and Num Lock are
// states and no shortcut: Ebitengine types with each of them in force. These
// rows pin what the translator did already.
func TestAltGrAndLockStatesStillType(t *testing.T) {
	const (
		lockMask = 1 << 1 // Caps Lock
		mod2Mask = 1 << 4 // Num Lock
		mod5Mask = 1 << 7 // AltGr
	)
	states := []struct {
		name  string
		state uint32
	}{{"AltGr (Mod5)", mod5Mask}, {"Caps Lock", lockMask}, {"Num Lock (Mod2)", mod2Mask}}
	for _, held := range states {
		for _, text := range []string{"@", "ć"} {
			t.Run(held.name+" "+text, func(t *testing.T) {
				translator := &x11Translator{}

				got := translator.translate(nil,
					x11.Key{Down: true, Keycode: keycodeA, State: held.state, Time: 5, Text: text})

				want := []event{keyEvent{key: render.KeyA, down: true}, textEvent{text: []rune(text)}}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("events %#v, want the key and %q", got, text)
				}
			})
		}
	}
}

func TestAWindowThatIsGoneFails(t *testing.T) {
	tests := []struct {
		name     string
		happened x11.Event
		want     error
	}{
		{"destroyed", x11.Destroy{}, errWindowDestroyed},
		{"the connection is lost", x11.Lost{}, errConnectionLost},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := (&x11Translator{}).translate(nil, test.happened)

			if len(got) != 1 {
				t.Fatalf("events %#v, want one failure", got)
			}
			if failure, ok := got[0].(failureEvent); !ok || !errors.Is(failure.err, test.want) {
				t.Errorf("event %#v, want the failure %v", got[0], test.want)
			}
		})
	}
}

// The numbers are those of <X11/cursorfont.h>.
func TestEveryCursorHasAFontShape(t *testing.T) {
	want := map[render.Cursor]uint32{
		render.CursorDefault: 68, render.CursorResizeH: 108, render.CursorResizeV: 116,
		render.CursorResizeNWSE: 14, render.CursorResizeNESW: 12, render.CursorMove: 52,
		render.CursorMove + 1: 68, 255: 68,
	}
	for cursor, shape := range want {
		if got := cursorShape(cursor); got != shape {
			t.Errorf("cursor %d: shape %d, want %d", cursor, got, shape)
		}
	}
}

// remap93 is a keyboard mapping that gives keycode 93 the keysym.
func remap93(keysym uint64) x11.Remap {
	var keysyms x11.Keysyms
	keysyms[93] = [2]uint64{keysym}
	return x11.Remap{Keysyms: &keysyms}
}
