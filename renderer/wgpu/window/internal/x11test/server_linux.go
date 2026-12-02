//go:build linux && (amd64 || arm64)

package x11test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	revertToParent  = 2
	clientMessage   = 33
	sizeofEvent     = 192
	sizeofSizeHints = 80
	pMinSize        = 1 << 4
	pMaxSize        = 1 << 5
	// atomResourceManager and atomString are XA_RESOURCE_MANAGER and XA_STRING.
	atomResourceManager = 23
	atomString          = 31
	// utf8Max bounds a title that is read.
	utf8Max = 4096
	// atomAtom is XA_ATOM, and maxStates bounds the atoms of a property that are
	// read.
	atomAtom  = 4
	maxStates = 64
	// atomCardinal is XA_CARDINAL, and maxIconLongs the longs of _NET_WM_ICON
	// Icon reads at most: what the window package sets is bounded to 1<<21.
	atomCardinal = 6
	maxIconLongs = 1 << 21
)

// Server is the test's own connection to the server.
type Server struct {
	display uintptr

	closeDisplay  func(uintptr) int32
	sync          func(display uintptr, discard int32) int32
	setInputFocus func(display uintptr, window uint64, revert int32, time uint64) int32
	resizeWindow  func(display uintptr, window uint64, width, height uint32) int32
	destroyWindow func(display uintptr, window uint64) int32
	unmapWindow   func(display uintptr, window uint64) int32
	mapWindow     func(display uintptr, window uint64) int32
	killClient    func(display uintptr, resource uint64) int32
	internAtom    func(display uintptr, name string, onlyIfExists int32) uint64
	sendEvent     func(display uintptr, window uint64, propagate int32, mask int64, event *byte) int32
	geometry      func(display uintptr, window uint64, root *uint64, x, y *int32, width, height, border, depth *uint32) int32
	rootWindow    func(display uintptr) uint64
	fetchName     func(display uintptr, window uint64, name *unsafe.Pointer) int32
	free          func(data unsafe.Pointer) int32
	normalHints   func(display uintptr, window uint64, hints *byte, supplied *int64) int32
	changeText    func(display uintptr, window, property, kind uint64, format, mode int32, data *byte, count int32) int32
	deleteText    func(display uintptr, window, property uint64) int32
	changeKeys    func(display uintptr, first, perKeycode int32, keysyms *uint64, count int32) int32
	getProperty   func(display uintptr, window, property uint64, offset, length int64, remove int32, kind uint64,
		actualKind *uint64, format *int32, count, after *uint64, data *unsafe.Pointer) int32
	atomName   func(display uintptr, atom uint64) unsafe.Pointer
	fakeKey    func(display uintptr, keycode uint32, press int32, delay uint64) int32
	fakeButton func(display uintptr, button uint32, press int32, delay uint64) int32
	fakeMotion func(display uintptr, screen, x, y int32, delay uint64) int32
}

// Open connects to the server DISPLAY names.
func Open() (*Server, error) {
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load libX11.so.6: %w", err)
	}
	xtst, err := purego.Dlopen("libXtst.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load libXtst.so.6: %w", err)
	}
	server := &Server{}
	var openDisplay func(uintptr) uintptr
	for _, one := range []struct {
		library uintptr
		name    string
		target  any
	}{
		{x11, "XOpenDisplay", &openDisplay}, {x11, "XCloseDisplay", &server.closeDisplay},
		{x11, "XSync", &server.sync}, {x11, "XSetInputFocus", &server.setInputFocus},
		{x11, "XResizeWindow", &server.resizeWindow}, {x11, "XDestroyWindow", &server.destroyWindow},
		{x11, "XUnmapWindow", &server.unmapWindow}, {x11, "XMapWindow", &server.mapWindow},
		{x11, "XKillClient", &server.killClient}, {x11, "XInternAtom", &server.internAtom},
		{x11, "XSendEvent", &server.sendEvent},
		{x11, "XGetGeometry", &server.geometry}, {x11, "XDefaultRootWindow", &server.rootWindow},
		{x11, "XFetchName", &server.fetchName}, {x11, "XFree", &server.free},
		{x11, "XGetWMNormalHints", &server.normalHints}, {x11, "XChangeProperty", &server.changeText},
		{x11, "XDeleteProperty", &server.deleteText}, {x11, "XChangeKeyboardMapping", &server.changeKeys},
		{x11, "XGetWindowProperty", &server.getProperty}, {x11, "XGetAtomName", &server.atomName},
		{xtst, "XTestFakeKeyEvent", &server.fakeKey}, {xtst, "XTestFakeButtonEvent", &server.fakeButton},
		{xtst, "XTestFakeMotionEvent", &server.fakeMotion},
	} {
		address, err := purego.Dlsym(one.library, one.name)
		if err != nil {
			return nil, fmt.Errorf("symbol %s: %w", one.name, err)
		}
		purego.RegisterFunc(one.target, address)
	}
	if server.display = openDisplay(0); server.display == 0 {
		return nil, errors.New("no X display")
	}
	return server, nil
}

// Close closes the connection.
func (server *Server) Close() { server.closeDisplay(server.display) }

// done waits until the server has carried out what was asked of it.
func (server *Server) done() { server.sync(server.display, 0) }

// Focus gives window the keyboard.
func (server *Server) Focus(window uint64) {
	server.setInputFocus(server.display, window, revertToParent, 0)
	server.done()
}

// Unfocus takes the keyboard from every window.
func (server *Server) Unfocus() {
	server.setInputFocus(server.display, 0, revertToParent, 0)
	server.done()
}

// Key presses or releases the key of keycode, as a keyboard does.
func (server *Server) Key(keycode uint32, down bool) {
	server.fakeKey(server.display, keycode, flag(down), 0)
	server.done()
}

// Title is the name of window (WM_NAME).
func (server *Server) Title(window uint64) string {
	var name unsafe.Pointer
	if server.fetchName(server.display, window, &name) == 0 || name == nil {
		return ""
	}
	defer server.free(name)
	length := 0
	for length < utf8Max && *(*byte)(unsafe.Add(name, length)) != 0 {
		length++
	}
	return string(unsafe.Slice((*byte)(name), length))
}

// SizeLimits are the smallest and largest sizes window asks a window manager
// for, zero where it asks for none.
func (server *Server) SizeLimits(window uint64) (minWidth, minHeight, maxWidth, maxHeight int) {
	hints := make([]byte, sizeofSizeHints)
	var supplied int64
	if server.normalHints(server.display, window, &hints[0], &supplied) == 0 {
		return 0, 0, 0, 0
	}
	flags := binary.LittleEndian.Uint64(hints)
	read := func(flag uint64, offset int) int {
		if flags&flag == 0 {
			return 0
		}
		return int(int32(binary.LittleEndian.Uint32(hints[offset:])))
	}
	return read(pMinSize, 24), read(pMinSize, 28), read(pMaxSize, 32), read(pMaxSize, 36)
}

// States are the names of the atoms of _NET_WM_STATE of window, which a window
// manager keeps up to date once the window is mapped and the creator sets before;
// none when the window has no such property.
func (server *Server) States(window uint64) []string {
	var kind, count, after uint64
	var format int32
	var data unsafe.Pointer
	property := server.internAtom(server.display, "_NET_WM_STATE", 0)
	if server.getProperty(server.display, window, property, 0, maxStates, 0, atomAtom,
		&kind, &format, &count, &after, &data) != 0 || data == nil {
		return nil
	}
	defer server.free(data)
	if kind != atomAtom || format != 32 {
		return nil
	}
	var names []string
	// A property of format 32 is an array of C longs.
	for _, atom := range unsafe.Slice((*uint64)(data), min(count, maxStates)) {
		if name := server.atomName(server.display, atom); name != nil {
			names = append(names, cString(name))
			server.free(name)
		}
	}
	return names
}

// Icon is the longs of _NET_WM_ICON of window as a client reads them: width,
// height and the pixels of each image, one 0xAARRGGBB in the low 32 bits of a
// long. It is nil when the window has no such property, or one that is not of
// type CARDINAL and format 32, or too long to read whole: a cut-off read must
// fail a test, not pass as a shorter icon.
func (server *Server) Icon(window uint64) []uint64 {
	var kind, count, after uint64
	var format int32
	var data unsafe.Pointer
	property := server.internAtom(server.display, "_NET_WM_ICON", 0)
	// The length is in 32-bit units, whatever the size of a long.
	if server.getProperty(server.display, window, property, 0, maxIconLongs, 0, atomCardinal,
		&kind, &format, &count, &after, &data) != 0 || data == nil {
		return nil
	}
	defer server.free(data)
	if kind != atomCardinal || format != 32 || after != 0 {
		return nil
	}
	read := make([]uint64, 0, count)
	// A property of format 32 is an array of C longs; Xlib has the 32 bits of an
	// item in the low half and, where it sign extends, a copy of the top bit in
	// the upper one, so the upper half is cut off.
	for _, long := range unsafe.Slice((*uint64)(data), count) {
		read = append(read, uint64(uint32(long)))
	}
	return read
}

// cString is the text of the NUL terminated string at name, up to utf8Max.
func cString(name unsafe.Pointer) string {
	length := 0
	for length < utf8Max && *(*byte)(unsafe.Add(name, length)) != 0 {
		length++
	}
	return string(unsafe.Slice((*byte)(name), length))
}

// SetResources replaces the resource string of the server, which a connection
// made afterwards reads; an empty one removes it.
func (server *Server) SetResources(resources string) {
	root := server.rootWindow(server.display)
	if resources == "" {
		server.deleteText(server.display, root, atomResourceManager)
	} else {
		data := []byte(resources)
		server.changeText(server.display, root, atomResourceManager, atomString, 8, 0, &data[0], int32(len(data)))
	}
	server.done()
}

// Bind makes the key of keycode give keysym, whatever the layout; 0 gives
// nothing.
func (server *Server) Bind(keycode uint32, keysym uint64) {
	keysyms := []uint64{keysym}
	server.changeKeys(server.display, int32(keycode), 1, &keysyms[0], 1)
	server.done()
}

// Button presses or releases a button of the pointer.
func (server *Server) Button(button uint32, down bool) {
	server.fakeButton(server.display, button, flag(down), 0)
	server.done()
}

// Move moves the pointer to a point of the screen.
func (server *Server) Move(x, y int) {
	server.fakeMotion(server.display, -1, int32(x), int32(y), 0)
	server.done()
}

// Resize sets the size of window.
func (server *Server) Resize(window uint64, width, height int) {
	server.resizeWindow(server.display, window, uint32(width), uint32(height))
	server.done()
}

// Size is the size of window.
func (server *Server) Size(window uint64) (width, height int) {
	var answer struct {
		root                         uint64
		x, y                         int32
		width, height, border, depth uint32
	}
	server.geometry(server.display, window, &answer.root, &answer.x, &answer.y,
		&answer.width, &answer.height, &answer.border, &answer.depth)
	return int(answer.width), int(answer.height)
}

// Unmap takes window off the screen, as minimizing it does.
func (server *Server) Unmap(window uint64) {
	server.unmapWindow(server.display, window)
	server.done()
}

// Map puts window back on the screen.
func (server *Server) Map(window uint64) {
	server.mapWindow(server.display, window)
	server.done()
}

// AskToClose sends window the request a window manager sends for its close
// button (WM_DELETE_WINDOW).
func (server *Server) AskToClose(window uint64) {
	event := make([]byte, sizeofEvent)
	binary.LittleEndian.PutUint32(event, clientMessage)
	binary.LittleEndian.PutUint64(event[32:], window)
	binary.LittleEndian.PutUint64(event[40:], server.internAtom(server.display, "WM_PROTOCOLS", 0))
	binary.LittleEndian.PutUint32(event[48:], 32)
	binary.LittleEndian.PutUint64(event[56:], server.internAtom(server.display, "WM_DELETE_WINDOW", 0))
	server.sendEvent(server.display, window, 0, 0, &event[0])
	server.done()
}

// Destroy destroys window behind the back of the program that made it.
func (server *Server) Destroy(window uint64) {
	server.destroyWindow(server.display, window)
	server.done()
}

// Kill closes the connection that made window.
func (server *Server) Kill(window uint64) {
	server.killClient(server.display, window)
	server.done()
}

func flag(value bool) int32 {
	if value {
		return 1
	}
	return 0
}
