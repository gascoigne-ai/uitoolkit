//go:build linux && (amd64 || arm64)

package x11

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11test"
)

// recordVariable names a file TestRecordXEvents writes the events of a real
// server to.
const recordVariable = "UITOOLKIT_X11_RECORD"

// recordedNames are the names the events are recorded under, by their type.
var recordedNames = map[byte]string{
	keyPress: "KeyPress", keyRelease: "KeyRelease", buttonPress: "ButtonPress", buttonRelease: "ButtonRelease",
	focusIn: "FocusIn", focusOut: "FocusOut", destroyNotify: "DestroyNotify", unmapNotify: "UnmapNotify",
	mappingNotify: "MappingNotify",
	mapNotify:     "MapNotify", configureNotify: "ConfigureNotify", clientMessage: "ClientMessage",
}

// TestRecordXEvents makes the fixture of TestDecodeRecordedXEvents: it opens a
// window, does one thing of each kind to it through a second connection and
// writes the first XEvent of each type as Xlib gave it. Run it on Xvfb with
//
//	UITOOLKIT_X11_RECORD=$PWD/testdata/xevents.txt xvfb-run -a go test -run RecordXEvents
func TestRecordXEvents(t *testing.T) {
	path := os.Getenv(recordVariable)
	if path == "" {
		t.Skip(recordVariable + " names no file to record into")
	}
	conn, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	seen := map[byte]bool{}
	conn.record = func(raw []byte) {
		if name, ok := recordedNames[raw[0]]; ok && !seen[raw[0]] {
			seen[raw[0]] = true
			lines = append(lines, name+" "+hex.EncodeToString(raw))
		}
	}
	if err := conn.Create("record", 320, 240, true); err != nil {
		t.Fatal(err)
	}
	server, err := x11test.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	_, window := conn.Handles()
	conn.Show()
	var events []Event
	step := func(do func()) {
		do()
		for range 20 {
			events = conn.Events(events)
			time.Sleep(5 * time.Millisecond)
		}
	}
	step(func() {})
	step(func() { server.Move(10, 20); server.Focus(window) })
	step(func() { server.Key(38, true) })
	step(func() { server.Key(38, false) })
	step(func() { server.Button(1, true) })
	step(func() { server.Button(1, false) })
	step(func() { server.Resize(window, 400, 300) })
	step(func() { server.AskToClose(window) })
	// Keycode 8 has no key on an evdev server.
	step(func() { server.Bind(8, 0xffd5) })
	step(func() { server.Bind(8, 0) })
	step(func() { server.Unfocus() })
	step(func() { server.Unmap(window) })
	step(func() { server.Destroy(window) })
	deleteWindow, protocols := conn.Atoms()
	conn.Close()
	for _, event := range events {
		t.Logf("%T %+v", event, event)
	}
	header := fmt.Sprintf("# window %d WM_DELETE_WINDOW %d WM_PROTOCOLS %d\n", window, deleteWindow, protocols)
	if err := os.WriteFile(path, []byte(header+strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// recordKeysymsVariable names a file TestRecordKeysyms writes the keyboard
// mapping of a real server to.
const recordKeysymsVariable = "UITOOLKIT_X11_RECORD_KEYSYMS"

// TestRecordKeysyms makes the fixtures of the keyboard mapping: the first
// keycode, the keysyms per keycode, and a line per keycode, as
// XGetKeyboardMapping gave them. The mapping is the server's own, so run it on
// an Xvfb that nothing has rebound:
//
//	UITOOLKIT_X11_RECORD_KEYSYMS=$PWD/testdata/<name>.txt xvfb-run -a go test -run RecordKeysyms
func TestRecordKeysyms(t *testing.T) {
	path := os.Getenv(recordKeysymsVariable)
	if path == "" {
		t.Skip(recordKeysymsVariable + " names no file to record into")
	}
	conn, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var first, last, width int32
	conn.functions.displayKeycodes(conn.display, &first, &last)
	count := last - first + 1
	data := conn.functions.getKeyboardMapping(conn.display, uint8(first), count, &width)
	if data == nil {
		t.Fatal("XGetKeyboardMapping gave nothing")
	}
	defer conn.functions.free(data)
	values := unsafe.Slice(data, int(count*width))
	var written strings.Builder
	fmt.Fprintf(&written, "first %d width %d\n", first, width)
	for i := range int(count) {
		fmt.Fprintf(&written, "%d", int(first)+i)
		for _, keysym := range values[i*int(width) : (i+1)*int(width)] {
			fmt.Fprintf(&written, " %x", keysym)
		}
		written.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(written.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
