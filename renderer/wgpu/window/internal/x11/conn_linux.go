//go:build linux && (amd64 || arm64)

package x11

import (
	"encoding/binary"
	"fmt"
	"os"
	"sync/atomic"
	"unsafe"
)

// maxEventsPerDrain bounds one drain of the queue, so that a client that floods
// the window with events does not keep the program from drawing.
const maxEventsPerDrain = 1024

// maxText is the most one key press types; a commit past it is dropped.
const maxText = 16 << 10

// Conn is a connection to the X server with, after Create, its one window. It is
// used by one goroutine at a time.
type Conn struct {
	functions *xlib
	display   uintptr
	window    uint64
	// im and ic are the input method and the context of the window; both are
	// zero when none opens, and text is then read from the keysyms.
	im, ic uintptr
	// detectable is whether the server tells the system's key repeat from a
	// release and a press.
	detectable              bool
	deleteWindow, protocols uint64
	// cursors are the cursors made, by their glyph, zero until used. An array
	// indexed by glyph was chosen over making a cursor at each change, which
	// would leave one in the server each time.
	cursors [CursorGlyphs]uint64
	lost    atomic.Bool
	// stale is whether the keyboard mapping has to be read, and sent as a Remap,
	// before the next key.
	stale bool
	// toldLost is whether Events has reported the loss.
	toldLost bool
	// event and next hold the XEvent being read and the one peeked at. They are
	// fields, so they do not move while Xlib writes them.
	event, next [sizeofEvent]byte
	// record, when set by a test, is given the bytes of each event.
	record func([]byte)
}

// Connect connects to the server DISPLAY names.
func Connect() (*Conn, error) {
	functions, err := load()
	if err != nil {
		return nil, err
	}
	display := functions.openDisplay(0)
	if display == 0 {
		return nil, errNoDisplay
	}
	conn := &Conn{functions: functions, display: display, stale: true}
	if process.ioExit != 0 {
		process.lost.Store(display, &conn.lost)
		functions.setIOErrorExitHandler(display, process.ioExit, 0)
	}
	return conn, nil
}

// Resources is the resource string of the server (RESOURCE_MANAGER) as it was
// at Connect. Anyone connected to the server can write it.
func (conn *Conn) Resources() string { return conn.functions.resourceManagerString(conn.display) }

// Create makes the window of the connection, width by height pixels, not yet on
// screen. One that is not resizable tells the window manager to keep its size.
func (conn *Conn) Create(title string, width, height int, resizable bool) error {
	if conn.window != 0 {
		return fmt.Errorf("the connection has a window")
	}
	functions := conn.functions
	var attributes [sizeofSetWindowAttributes]byte
	const events = keyPressMask | keyReleaseMask | buttonPressMask | buttonReleaseMask |
		exposureMask | structureNotifyMask | focusChangeMask
	binary.LittleEndian.PutUint64(attributes[offsetAttributesMask:], events)
	conn.window = functions.createWindow(conn.display, functions.defaultRootWindow(conn.display),
		0, 0, uint32(width), uint32(height), 0, 0, inputOutput, 0, cwEventMask, &attributes[0])
	if conn.window == 0 {
		return fmt.Errorf("XCreateWindow made no window")
	}
	conn.deleteWindow = functions.internAtom(conn.display, "WM_DELETE_WINDOW", 0)
	conn.protocols = functions.internAtom(conn.display, "WM_PROTOCOLS", 0)
	protocols := []uint64{conn.deleteWindow}
	functions.setWMProtocols(conn.display, conn.window, &protocols[0], int32(len(protocols)))
	conn.describe(title)
	if !resizable {
		conn.fixSize(width, height)
	}
	var supported int32
	functions.setDetectableAutoRepeat(conn.display, 1, &supported)
	conn.detectable = supported != 0
	// Without asking, a connection that speaks XKB is not told of every change of
	// the keyboard mapping: none came for a keycode that had no keysym, after
	// keys had been typed. Asked, the MappingNotify comes.
	const keyboardChanges = xkbNewKeyboardNotifyMask | xkbMapNotifyMask
	functions.xkbSelectEvents(conn.display, xkbUseCoreKbd, keyboardChanges, keyboardChanges)
	conn.openInput(events)
	// The server has the window before another connection, as the one of the
	// Vulkan driver, is told of it.
	functions.sync(conn.display, 0)
	return nil
}

// describe tells the window manager the title, the class and the process.
func (conn *Conn) describe(title string) {
	functions := conn.functions
	functions.storeName(conn.display, conn.window, title)
	utf8 := functions.internAtom(conn.display, "UTF8_STRING", 0)
	conn.setProperty(functions.internAtom(conn.display, "_NET_WM_NAME", 0), utf8, []byte(title))
	class := title
	if class == "" {
		class = "uitoolkit"
	}
	conn.setProperty(atomWMClass, atomString, []byte(class+"\x00"+class+"\x00"))
	// A property of format 32 is an array of C longs.
	process := binary.LittleEndian.AppendUint64(nil, uint64(os.Getpid()))
	functions.changeProperty(conn.display, conn.window, functions.internAtom(conn.display, "_NET_WM_PID", 0),
		atomCardinal, 32, propModeReplace, &process[0], 1)
}

// setProperty sets a property of bytes on the window.
func (conn *Conn) setProperty(property, kind uint64, value []byte) {
	var data *byte
	if len(value) > 0 {
		data = &value[0]
	}
	conn.functions.changeProperty(conn.display, conn.window, property, kind, 8, propModeReplace, data, int32(len(value)))
}

func (conn *Conn) fixSize(width, height int) {
	hints := make([]byte, sizeofSizeHints)
	binary.LittleEndian.PutUint64(hints[offsetHintFlags:], pMinSize|pMaxSize)
	for offset, value := range map[int]int{
		offsetHintMinWidth: width, offsetHintMaxWidth: width,
		offsetHintMinHeight: height, offsetHintMaxHeight: height,
	} {
		binary.LittleEndian.PutUint32(hints[offset:], uint32(value))
	}
	conn.functions.setWMNormalHints(conn.display, conn.window, &hints[0])
}

// openInput opens the input method of the user (XMODIFIERS), or the one built
// into Xlib, which composes and takes dead keys. It shows no text that is not
// committed. Where none opens the window goes on without one.
func (conn *Conn) openInput(events int64) {
	functions := conn.functions
	if functions.supportsLocale() == 0 {
		return
	}
	functions.setLocaleModifiers("")
	conn.im = functions.openIM(conn.display, 0, 0, 0)
	if conn.im == 0 {
		return
	}
	// Without this callback, the end of the input method's server leaves the
	// window with pointers to freed memory. Xlib copies the value.
	process.inputMethods.Store(conn.im, conn)
	functions.setIMValues(conn.im, "destroyCallback", &imCallback{callback: process.imGone}, 0)
	conn.ic = functions.createIC(conn.im, "inputStyle", preeditNothing|statusNothing,
		"clientWindow", conn.window, "focusWindow", conn.window, 0)
	if conn.ic == 0 {
		return
	}
	// The events the input method wants to see.
	var wanted uint64
	if functions.getICValues(conn.ic, "filterEvents", &wanted, 0) == 0 {
		functions.selectInput(conn.display, conn.window, events|int64(wanted))
	}
}

// Show puts the window on screen.
func (conn *Conn) Show() {
	conn.functions.mapWindow(conn.display, conn.window)
	conn.functions.flush(conn.display)
}

// Handles are the Display of Xlib and the window, which a surface is made of.
func (conn *Conn) Handles() (display uintptr, window uint64) { return conn.display, conn.window }

// Atoms are WM_DELETE_WINDOW and WM_PROTOCOLS, which a ClientMessage that asks
// the window to close holds.
func (conn *Conn) Atoms() (deleteWindow, protocols uint64) { return conn.deleteWindow, conn.protocols }

// Events appends the events that have arrived to into. It does not wait.
func (conn *Conn) Events(into []Event) []Event {
	functions := conn.functions
	for range maxEventsPerDrain {
		if conn.lost.Load() || functions.pending(conn.display) <= 0 {
			break
		}
		functions.nextEvent(conn.display, &conn.event[0])
		// Lost while reading: see Close.
		if conn.lost.Load() {
			break
		}
		if conn.record != nil {
			conn.record(conn.event[:])
		}
		into = conn.take(into)
	}
	into = conn.remap(into)
	if conn.lost.Load() && !conn.toldLost {
		conn.toldLost = true
		into = append(into, Lost{})
	}
	return into
}

// take appends what the event read into conn.event says to into.
func (conn *Conn) take(into []Event) []Event {
	// Read before the filter: some input methods clear the keycode.
	happened, window, ok := decode(conn.event[:])
	filtered := conn.ic != 0 && conn.functions.filterEvent(&conn.event[0], 0) != 0
	// A MappingNotify is for every client and names no window. The mapping is
	// read once for a burst of them.
	if _, remapped := happened.(keyboardRemapped); ok && remapped {
		conn.stale = true
		return into
	}
	if !ok || window != conn.window {
		return into
	}
	switch event := happened.(type) {
	case Key:
		if event.Down && !filtered {
			event.Text = conn.typed()
		}
		if !event.Down && !conn.detectable && conn.repeats(event) {
			return into
		}
		return append(conn.remap(into), event)
	case Focus:
		conn.focusInput(event)
	case ClientMessage:
		if filtered {
			return into
		}
	}
	return append(into, happened)
}

// remap appends the keyboard mapping if it has to be read. When the server
// gives none, the one sent last stays.
func (conn *Conn) remap(into []Event) []Event {
	if !conn.stale || conn.lost.Load() {
		return into
	}
	conn.stale = false
	keysyms, ok := conn.keysyms()
	if !ok {
		return into
	}
	return append(into, Remap{Keysyms: &keysyms})
}

func (conn *Conn) keysyms() (Keysyms, bool) {
	functions := conn.functions
	var first, last, perKeycode int32
	functions.displayKeycodes(conn.display, &first, &last)
	// A keycode has 8 bits.
	if first < 8 || last < first || last > 255 {
		return Keysyms{}, false
	}
	count := last - first + 1
	data := functions.getKeyboardMapping(conn.display, uint8(first), count, &perKeycode)
	if data == nil {
		return Keysyms{}, false
	}
	defer functions.free(data)
	// The protocol gives the keysyms of a keycode 8 bits.
	if perKeycode < 1 || perKeycode > 255 {
		return Keysyms{}, false
	}
	return keysymsOf(int(first), int(perKeycode), unsafe.Slice(data, int(count*perKeycode)))
}

// typed is what the key press in conn.event types.
func (conn *Conn) typed() string {
	functions := conn.functions
	if conn.ic == 0 {
		var keysym uint64
		functions.lookupString(&conn.event[0], nil, 0, &keysym, 0)
		if typed, ok := keysymRune(keysym); ok {
			return string(typed)
		}
		return ""
	}
	buffer := make([]byte, 64)
	var status int32
	count := functions.utf8LookupString(conn.ic, &conn.event[0], &buffer[0], int32(len(buffer)), 0, &status)
	if status == bufferOverflow && count > 0 && count <= maxText {
		buffer = make([]byte, count)
		count = functions.utf8LookupString(conn.ic, &conn.event[0], &buffer[0], int32(len(buffer)), 0, &status)
	}
	if (status != lookupChars && status != lookupBoth) || count < 0 || int(count) > len(buffer) {
		return ""
	}
	return string(buffer[:count])
}

// repeats reports whether release is the one a server without detectable
// autorepeat sends ahead of each repeated press.
func (conn *Conn) repeats(release Key) bool {
	if conn.functions.eventsQueued(conn.display, queuedAfterReading) <= 0 {
		return false
	}
	conn.functions.peekEvent(conn.display, &conn.next[0])
	next, window, ok := decode(conn.next[:])
	return ok && window == conn.window && repeatsRelease(release, next)
}

func (conn *Conn) focusInput(focus Focus) {
	if conn.ic == 0 || focus.Mode == NotifyGrab || focus.Mode == NotifyUngrab {
		return
	}
	if focus.In {
		conn.functions.setICFocus(conn.ic)
		return
	}
	conn.functions.unsetICFocus(conn.ic)
}

// Pointer is where the pointer is, in pixels from the top left of the window,
// outside it too. ok is false when the server does not say, as for a window
// that is gone or a pointer on another screen.
func (conn *Conn) Pointer() (x, y int, ok bool) {
	if conn.lost.Load() {
		return 0, 0, false
	}
	var answer struct {
		root, child              uint64
		rootX, rootY, winX, winY int32
		mask                     uint32
	}
	if conn.functions.queryPointer(conn.display, conn.window, &answer.root, &answer.child,
		&answer.rootX, &answer.rootY, &answer.winX, &answer.winY, &answer.mask) == 0 {
		return 0, 0, false
	}
	return int(answer.winX), int(answer.winY), true
}

// connected has Xlib notice a lost connection and reports whether it is still
// there. It comes before a call that does not survive learning of the loss.
//
// Xlib shares the connection with xcb, which the threads of Mesa's presentation
// use. When xcb has read the end of it first, Xlib cannot take the socket back
// for its next request: it calls the exit handler, which returns, and its
// allocator gives NULL for the request, which XCreateGlyphCursor and
// XDefineCursor write through (libX11 1.8). XFlush makes no request, and of it,
// XPending and XEventsQueued it alone noticed such a loss also with events
// waiting, which the others answer from.
//
// After it Xlib holds the socket, and asks xcb for nothing while a request fits
// its buffer. What still ends the process is another user of xcb taking the
// socket back, and reading the loss, between XFlush and the request; nothing
// here holds it off.
func (conn *Conn) connected() bool {
	if conn.lost.Load() {
		return false
	}
	conn.functions.flush(conn.display)
	return !conn.lost.Load()
}

// SetCursor shows the glyph of the cursor font over the window.
func (conn *Conn) SetCursor(glyph uint32) {
	if glyph >= CursorGlyphs || !conn.connected() {
		return
	}
	if conn.cursors[glyph] == 0 {
		conn.cursors[glyph] = conn.functions.createFontCursor(conn.display, glyph)
	}
	conn.functions.defineCursor(conn.display, conn.window, conn.cursors[glyph])
	conn.functions.flush(conn.display)
}

// Close destroys the window and closes the connection. A window that is gone
// already is no failure. A second call does nothing.
//
// After the connection is lost no function of Xlib is called on it: the lock of
// the Display may be left held, and a call that takes it then never returns, as
// XFreeCursor and XCloseDisplay did not. The server has freed what was its own;
// the Display stays in memory.
func (conn *Conn) Close() {
	if conn.display == 0 {
		return
	}
	if conn.lost.Load() {
		conn.forget()
		return
	}
	functions := conn.functions
	if conn.ic != 0 {
		functions.destroyIC(conn.ic)
	}
	if conn.im != 0 {
		process.inputMethods.Delete(conn.im)
		functions.closeIM(conn.im)
	}
	for _, cursor := range conn.cursors {
		if cursor != 0 {
			functions.freeCursor(conn.display, cursor)
		}
	}
	if conn.window != 0 {
		functions.destroyWindow(conn.display, conn.window)
	}
	functions.closeDisplay(conn.display)
	conn.forget()
}

func (conn *Conn) forget() {
	process.lost.Delete(conn.display)
	if conn.im != 0 {
		process.inputMethods.Delete(conn.im)
	}
	conn.display, conn.window, conn.im, conn.ic = 0, 0, 0, 0
}
