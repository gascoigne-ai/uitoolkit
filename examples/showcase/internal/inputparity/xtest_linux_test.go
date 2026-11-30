//go:build linux && (amd64 || arm64)

package inputparity

// The calls of Xlib and XTEST the script is played with. renderer/wgpu has
// bindings of its own for the tests of its window, which are internal to it.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os"
	"slices"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	revertToParent = 2
	// substructureRedirect is SubstructureRedirectMask (<X11/X.h>), and
	// atomWindow XA_WINDOW.
	substructureRedirect = 1 << 20
	atomWindow           = 33
	// attributesSize and allEventMasks are the size of XWindowAttributes and
	// where its all_event_masks is, on a 64-bit target.
	attributesSize = 136
	allEventMasks  = 96
	wmCheck        = "_NET_SUPPORTING_WM_CHECK"
	// nameMax bounds a window name that is read.
	nameMax = 256
)

// server is the test's own connection to the X server.
type server struct {
	display uintptr

	closeDisplay  func(uintptr) int32
	flush         func(display uintptr) int32
	sync          func(display uintptr, discard int32) int32
	rootWindow    func(display uintptr) uint64
	queryTree     func(display uintptr, window uint64, root, parent *uint64, children *unsafe.Pointer, count *uint32) int32
	fetchName     func(display uintptr, window uint64, name *unsafe.Pointer) int32
	free          func(data unsafe.Pointer) int32
	translate     func(display uintptr, from, to uint64, x, y int32, toX, toY *int32, child *uint64) int32
	setInputFocus func(display uintptr, window uint64, revert int32, time uint64) int32
	fakeKey       func(display uintptr, keycode uint32, press int32, delay uint64) int32
	fakeButton    func(display uintptr, button uint32, press int32, delay uint64) int32
	fakeMotion    func(display uintptr, screen, x, y int32, delay uint64) int32
	repeatOff     func(display uintptr) int32
	repeatOn      func(display uintptr) int32

	selectInput    func(display uintptr, window uint64, mask int64) int32
	internAtom     func(display uintptr, name string, onlyIfExists int32) uint64
	listProperties func(display uintptr, window uint64, count *int32) unsafe.Pointer
	changeProperty func(display uintptr, window, property, kind uint64, format, mode int32, data unsafe.Pointer, count int32) int32
	deleteProperty func(display uintptr, window, property uint64) int32
	attributes     func(display uintptr, window uint64, into *byte) int32
}

// openServer connects to the display DISPLAY names, if it is a private one
// (refusal). It is the only way to the calls that type and click.
func openServer() (*server, error) {
	display, optIn := os.Getenv("DISPLAY"), os.Getenv(privateDisplayVariable)
	// Before a connection, so a desktop nobody opted in is not even asked.
	if err := refusal(display, optIn, serverMarks{}); err != nil {
		return nil, err
	}
	opened, err := connect()
	if err != nil {
		return nil, err
	}
	marks, err := opened.marks()
	if err == nil {
		err = refusal(display, optIn, marks)
	}
	if err != nil {
		opened.close()
		return nil, err
	}
	return opened, nil
}

func connect() (*server, error) {
	x11, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load libX11.so.6: %w", err)
	}
	xtst, err := purego.Dlopen("libXtst.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("load libXtst.so.6: %w", err)
	}
	opened := &server{}
	var openDisplay func(uintptr) uintptr
	for _, one := range []struct {
		library uintptr
		name    string
		target  any
	}{
		{x11, "XOpenDisplay", &openDisplay}, {x11, "XCloseDisplay", &opened.closeDisplay},
		{x11, "XFlush", &opened.flush}, {x11, "XSync", &opened.sync},
		{x11, "XDefaultRootWindow", &opened.rootWindow}, {x11, "XQueryTree", &opened.queryTree},
		{x11, "XFetchName", &opened.fetchName}, {x11, "XFree", &opened.free},
		{x11, "XTranslateCoordinates", &opened.translate}, {x11, "XSetInputFocus", &opened.setInputFocus},
		{xtst, "XTestFakeKeyEvent", &opened.fakeKey}, {xtst, "XTestFakeButtonEvent", &opened.fakeButton},
		{xtst, "XTestFakeMotionEvent", &opened.fakeMotion},
		{x11, "XAutoRepeatOff", &opened.repeatOff}, {x11, "XAutoRepeatOn", &opened.repeatOn},
		{x11, "XSelectInput", &opened.selectInput}, {x11, "XInternAtom", &opened.internAtom},
		{x11, "XListProperties", &opened.listProperties}, {x11, "XChangeProperty", &opened.changeProperty},
		{x11, "XDeleteProperty", &opened.deleteProperty}, {x11, "XGetWindowAttributes", &opened.attributes},
	} {
		address, err := purego.Dlsym(one.library, one.name)
		if err != nil {
			return nil, fmt.Errorf("symbol %s: %w", one.name, err)
		}
		purego.RegisterFunc(one.target, address)
	}
	if opened.display = openDisplay(0); opened.display == 0 {
		return nil, errors.New("no X display")
	}
	return opened, nil
}

func (x *server) close() { x.closeDisplay(x.display) }

// stopRepeating turns off the server's repeat of held keys, whose characters
// would come as often as the timing of a run has it. The returned function turns
// it on again.
func (x *server) stopRepeating() (restore func()) {
	x.repeatOff(x.display)
	x.sync(x.display, 0)
	return func() {
		x.repeatOn(x.display)
		x.sync(x.display, 0)
	}
}

// marks reads what the root window says of a window manager.
func (x *server) marks() (serverMarks, error) {
	root := x.rootWindow(x.display)
	attributes := make([]byte, attributesSize)
	if x.attributes(x.display, root, &attributes[0]) == 0 {
		return serverMarks{}, errors.New("the root window has no attributes to read")
	}
	found := serverMarks{redirected: binary.NativeEndian.Uint64(attributes[allEventMasks:])&substructureRedirect != 0}
	var count int32
	list := x.listProperties(x.display, root, &count)
	if list == nil {
		return found, nil
	}
	defer x.free(list)
	found.wmCheck = slices.Contains(unsafe.Slice((*uint64)(list), count), x.internAtom(x.display, wmCheck, 0))
	return found, nil
}

// actAsWindowManager takes what a window manager takes of the root window.
func (x *server) actAsWindowManager() (unmark func()) {
	root := x.rootWindow(x.display)
	x.selectInput(x.display, root, substructureRedirect)
	x.sync(x.display, 0)
	return func() {
		x.selectInput(x.display, root, 0)
		x.sync(x.display, 0)
	}
}

// markWindowManager sets the property a window manager says itself by.
func (x *server) markWindowManager() (unmark func()) {
	root, atom := x.rootWindow(x.display), x.internAtom(x.display, wmCheck, 0)
	value := root
	x.changeProperty(x.display, root, atom, atomWindow, 32, 0, unsafe.Pointer(&value), 1)
	x.sync(x.display, 0)
	return func() {
		x.deleteProperty(x.display, root, atom)
		x.sync(x.display, 0)
	}
}

func (x *server) name(window uint64) string {
	var name unsafe.Pointer
	if x.fetchName(x.display, window, &name) == 0 || name == nil {
		return ""
	}
	defer x.free(name)
	length := 0
	for length < nameMax && *(*byte)(unsafe.Add(name, length)) != 0 {
		length++
	}
	return string(unsafe.Slice((*byte)(name), length))
}

// find is the window of that name under parent, which there is one of: with no
// window manager it is a child of the root.
func (x *server) find(parent uint64, name string) (uint64, bool) {
	var root, above uint64
	var children unsafe.Pointer
	var count uint32
	if x.queryTree(x.display, parent, &root, &above, &children, &count) == 0 || children == nil {
		return 0, false
	}
	defer x.free(children)
	for _, child := range unsafe.Slice((*uint64)(children), count) {
		if x.name(child) == name {
			return child, true
		}
		if found, ok := x.find(child, name); ok {
			return found, true
		}
	}
	return 0, false
}

// origin is where the top left of window is on the screen.
func (x *server) origin(window uint64) image.Point {
	var atX, atY int32
	var child uint64
	x.translate(x.display, window, x.rootWindow(x.display), 0, 0, &atX, &atY, &child)
	return image.Pt(int(atX), int(atY))
}

func (x *server) focus(window uint64) {
	x.setInputFocus(x.display, window, revertToParent, 0)
	x.sync(x.display, 0)
}

// key and button queue a change without sending it, so that two reach a window
// together; move sends what is queued, itself last.
func (x *server) key(keycode uint32, down bool) { x.fakeKey(x.display, keycode, flag(down), 0) }

func (x *server) button(button uint32, down bool) {
	x.fakeButton(x.display, button, flag(down), 0)
}

func (x *server) move(to image.Point) {
	x.fakeMotion(x.display, -1, int32(to.X), int32(to.Y), 0)
	x.sync(x.display, 0)
}

func flag(value bool) int32 {
	if value {
		return 1
	}
	return 0
}
