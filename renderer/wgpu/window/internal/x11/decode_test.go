package x11

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

// The window and the atoms of the server testdata/xevents.txt was recorded on,
// as its first line says.
const (
	recordedWindow    = 2097153
	recordedDelete    = 233
	recordedProtocols = 234
)

// recorded reads testdata/xevents.txt, which TestRecordXEvents wrote under Xvfb
// 21.1.22 with libX11 1.8.13 (Ubuntu 26.04, amd64). The MappingNotify line was
// recorded later, under Xvfb with xkeyboard-config 2.49 (amd64).
func recorded(t testing.TB) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile("testdata/xevents.txt")
	if err != nil {
		t.Fatal(err)
	}
	events := map[string][]byte{}
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		name, encoded, _ := strings.Cut(strings.TrimSpace(line), " ")
		raw, err := hex.DecodeString(encoded)
		if err != nil || len(raw) != sizeofEvent {
			t.Fatalf("%s: %d bytes: %v", name, len(raw), err)
		}
		events[name] = raw
	}
	return events
}

func TestDecodeRecordedXEvents(t *testing.T) {
	events := recorded(t)
	// What the recorder did: it moved the pointer in, gave the window the
	// focus, pressed key 38 and button 1, resized the window to 400 by 300,
	// asked it to close, took the focus away, unmapped and destroyed it.
	want := map[string]Event{
		"MapNotify": Map{Mapped: true},
		// The first FocusOut is the one of the pointer, as the focus left the
		// root.
		"FocusOut":        Focus{},
		"FocusIn":         Focus{In: true},
		"KeyPress":        Key{Down: true, Keycode: 38, Time: 358703574},
		"KeyRelease":      Key{Keycode: 38, Time: 358703712},
		"ButtonPress":     Button{Down: true, Button: 1},
		"ButtonRelease":   Button{Button: 1},
		"ConfigureNotify": Configure{Width: 400, Height: 300},
		"ClientMessage":   ClientMessage{Type: recordedProtocols, Data: recordedDelete},
		// Recorded after a second connection rebound keycode 8.
		"MappingNotify": keyboardRemapped{},
		"UnmapNotify":   Map{},
		"DestroyNotify": Destroy{},
	}
	if len(events) != len(want) {
		t.Errorf("%d events recorded, %d expected", len(events), len(want))
	}
	for name, wanted := range want {
		t.Run(name, func(t *testing.T) {
			got, window, ok := decode(events[name])

			wantWindow := uint64(recordedWindow)
			if name == "MappingNotify" { // It is for every client and names no window.
				wantWindow = 0
			}
			if !ok || window != wantWindow || got != wanted {
				t.Errorf("decoded %#v of window %d (%v), want %#v of window %d", got, window, ok, wanted, wantWindow)
			}
		})
	}
}

// The state of a key is the modifiers before it: no recorded event has one held,
// so a recorded press is given the bits.
func TestDecodeReadsAKeyboardRemap(t *testing.T) {
	raw := recorded(t)["MappingNotify"]

	got, _, ok := decode(raw)

	if !ok || got != (keyboardRemapped{}) {
		t.Errorf("decoded %#v, ok %v", got, ok)
	}
}

func TestDecodeReadsTheModifiers(t *testing.T) {
	raw := recorded(t)["KeyPress"]
	binary.LittleEndian.PutUint32(raw[offsetState:], ControlMask|Mod1Mask)

	got, _, _ := decode(raw)

	if key, ok := got.(Key); !ok || key.State != ControlMask|Mod1Mask {
		t.Errorf("decoded %#v, want the state %d", got, ControlMask|Mod1Mask)
	}
}

// The bytes come from the server, which any client of it can send events
// through.
func TestDecodeIgnoresWhatItDoesNotKnow(t *testing.T) {
	message := recorded(t)["ClientMessage"]
	binary.LittleEndian.PutUint32(message[offsetMessageFormat:], 8)
	unknown := make([]byte, sizeofEvent)
	unknown[0] = 200
	for name, raw := range map[string][]byte{
		"nothing": nil, "short": make([]byte, sizeofEvent-1), "an unknown type": unknown,
		"a message of bytes": message, "an empty event": make([]byte, sizeofEvent),
	} {
		if got, _, ok := decode(raw); ok {
			t.Errorf("%s: decoded %#v", name, got)
		}
	}
}

func FuzzDecode(f *testing.F) {
	for _, raw := range recorded(f) {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if got, _, ok := decode(raw); ok == (got == nil) {
			t.Errorf("decoded %#v, ok %v", got, ok)
		}
	})
}

func TestKeysymRune(t *testing.T) {
	tests := []struct {
		name   string
		keysym uint64
		want   rune
		typed  bool
	}{
		{"a Latin letter", 0x61, 'a', true},
		{"space", 0x20, ' ', true},
		{"Latin-1", 0xe9, 'é', true},
		{"a Unicode keysym", 0x01000000 + 0x20ac, '€', true},
		{"the last code point", 0x0110ffff, 0x10ffff, true},
		{"past the code points", 0x01110000, 0, false},
		{"a keypad digit", 0xffb7, '7', true},
		{"the keypad's plus", 0xffab, '+', true},
		{"the keypad's decimal point", 0xffae, '.', true},
		{"the keypad's equals", 0xffbd, '=', true},
		{"no symbol", 0, 0, false},
		{"delete as Latin-1", 0x7f, 0, false},
		{"Return", 0xff0d, 0, false},
		{"Shift", 0xffe1, 0, false},
		{"far past any keysym", 1 << 40, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, typed := keysymRune(test.keysym)

			if got != test.want || typed != test.typed {
				t.Errorf("keysym %#x: %q %v, want %q %v", test.keysym, got, typed, test.want, test.typed)
			}
		})
	}
}

func TestRepeatsRelease(t *testing.T) {
	release := Key{Keycode: 38, Time: 100}
	tests := []struct {
		name string
		next Event
		want bool
	}{
		{"a press of the key at once", Key{Down: true, Keycode: 38, Time: 100}, true},
		{"a press of the key within 20ms", Key{Down: true, Keycode: 38, Time: 119}, true},
		{"a press of the key 20ms later", Key{Down: true, Keycode: 38, Time: 120}, false},
		{"a press of another key", Key{Down: true, Keycode: 39, Time: 100}, false},
		{"another release", Key{Keycode: 38, Time: 100}, false},
		{"another event", Focus{}, false},
		{"nothing", nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := repeatsRelease(release, test.next); got != test.want {
				t.Errorf("repeats %v, want %v", got, test.want)
			}
		})
	}
}
