//go:build linux && (amd64 || arm64)

package x11

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
)

// libraryName is Xlib as the system names it.
const libraryName = "libX11.so.6"

// xlib are the functions of Xlib the window calls, and setlocale of the C
// library Xlib is linked to. Xlib is C: every pointer given to it is used only
// during the call.
type xlib struct {
	initThreads             func() int32
	openDisplay             func(name uintptr) uintptr
	closeDisplay            func(display uintptr) int32
	setErrorHandler         func(handler uintptr) uintptr
	setIOErrorHandler       func(handler uintptr) uintptr
	setIOErrorExitHandler   func(display, handler, data uintptr)
	resourceManagerString   func(display uintptr) string
	defaultRootWindow       func(display uintptr) uint64
	createWindow            func(display uintptr, parent uint64, x, y int32, width, height, border uint32, depth int32, class uint32, visual uintptr, valueMask uint64, attributes *byte) uint64
	destroyWindow           func(display uintptr, window uint64) int32
	mapWindow               func(display uintptr, window uint64) int32
	selectInput             func(display uintptr, window uint64, mask int64) int32
	internAtom              func(display uintptr, name string, onlyIfExists int32) uint64
	setWMProtocols          func(display uintptr, window uint64, protocols *uint64, count int32) int32
	storeName               func(display uintptr, window uint64, name string) int32
	changeProperty          func(display uintptr, window, property, kind uint64, format, mode int32, data *byte, count int32) int32
	setWMNormalHints        func(display uintptr, window uint64, hints *byte)
	pending                 func(display uintptr) int32
	nextEvent               func(display uintptr, event *byte) int32
	peekEvent               func(display uintptr, event *byte) int32
	eventsQueued            func(display uintptr, mode int32) int32
	filterEvent             func(event *byte, window uint64) int32
	lookupString            func(event *byte, buffer *byte, length int32, keysym *uint64, status uintptr) int32
	utf8LookupString        func(ic uintptr, event *byte, buffer *byte, length int32, keysym uintptr, status *int32) int32
	xkbSelectEvents         func(display uintptr, device uint32, affect, values uint64) int32
	displayKeycodes         func(display uintptr, first, last *int32) int32
	getKeyboardMapping      func(display uintptr, first uint8, count int32, perKeycode *int32) *uint64
	free                    func(data *uint64) int32
	queryPointer            func(display uintptr, window uint64, root, child *uint64, rootX, rootY, x, y *int32, mask *uint32) int32
	createFontCursor        func(display uintptr, glyph uint32) uint64
	defineCursor            func(display uintptr, window, cursor uint64) int32
	freeCursor              func(display uintptr, cursor uint64) int32
	flush                   func(display uintptr) int32
	sync                    func(display uintptr, discard int32) int32
	supportsLocale          func() int32
	setLocaleModifiers      func(modifiers string) uintptr
	setIMValues             func(im uintptr, name string, value *imCallback, end uintptr) uintptr
	openIM                  func(display, database, resourceName, resourceClass uintptr) uintptr
	closeIM                 func(im uintptr) int32
	createIC                func(im uintptr, styleName string, style uintptr, clientName string, client uint64, focusName string, focus uint64, end uintptr) uintptr
	getICValues             func(ic uintptr, name string, value *uint64, end uintptr) uintptr
	destroyIC               func(ic uintptr)
	setICFocus              func(ic uintptr)
	unsetICFocus            func(ic uintptr)
	setDetectableAutoRepeat func(display uintptr, detectable int32, supported *int32) int32
	// setLocale and queryLocale are both setlocale: with a name, and with NULL.
	setLocale   func(category int32, name string) uintptr
	queryLocale func(category int32, name uintptr) string
}

// symbols are the functions of xlib by their names in C.
func (functions *xlib) symbols() []struct {
	name   string
	target any
} {
	return []struct {
		name   string
		target any
	}{
		{"XInitThreads", &functions.initThreads}, {"XOpenDisplay", &functions.openDisplay},
		{"XCloseDisplay", &functions.closeDisplay}, {"XSetErrorHandler", &functions.setErrorHandler},
		{"XSetIOErrorHandler", &functions.setIOErrorHandler},
		{"XResourceManagerString", &functions.resourceManagerString},
		{"XDefaultRootWindow", &functions.defaultRootWindow}, {"XCreateWindow", &functions.createWindow},
		{"XDestroyWindow", &functions.destroyWindow}, {"XMapWindow", &functions.mapWindow},
		{"XSelectInput", &functions.selectInput}, {"XInternAtom", &functions.internAtom},
		{"XSetWMProtocols", &functions.setWMProtocols}, {"XStoreName", &functions.storeName},
		{"XChangeProperty", &functions.changeProperty}, {"XSetWMNormalHints", &functions.setWMNormalHints},
		{"XPending", &functions.pending}, {"XNextEvent", &functions.nextEvent},
		{"XPeekEvent", &functions.peekEvent}, {"XEventsQueued", &functions.eventsQueued},
		{"XFilterEvent", &functions.filterEvent}, {"XLookupString", &functions.lookupString},
		{"Xutf8LookupString", &functions.utf8LookupString}, {"XQueryPointer", &functions.queryPointer},
		{"XDisplayKeycodes", &functions.displayKeycodes}, {"XkbSelectEvents", &functions.xkbSelectEvents},
		{"XGetKeyboardMapping", &functions.getKeyboardMapping}, {"XFree", &functions.free},
		{"XCreateFontCursor", &functions.createFontCursor}, {"XDefineCursor", &functions.defineCursor},
		{"XFreeCursor", &functions.freeCursor}, {"XFlush", &functions.flush}, {"XSync", &functions.sync},
		{"XSupportsLocale", &functions.supportsLocale}, {"XSetLocaleModifiers", &functions.setLocaleModifiers},
		{"XSetIMValues", &functions.setIMValues},
		{"XOpenIM", &functions.openIM}, {"XCloseIM", &functions.closeIM}, {"XCreateIC", &functions.createIC},
		{"XGetICValues", &functions.getICValues}, {"XDestroyIC", &functions.destroyIC},
		{"XSetICFocus", &functions.setICFocus}, {"XUnsetICFocus", &functions.unsetICFocus},
		{"XkbSetDetectableAutoRepeat", &functions.setDetectableAutoRepeat},
		// Of the C library, which dlsym finds through Xlib.
		{"setlocale", &functions.setLocale}, {"setlocale", &functions.queryLocale},
	}
}

// imCallback is an XIMCallback.
type imCallback struct{ clientData, callback uintptr }

// process is what Xlib keeps once for the process: the functions, the handlers
// and which connections are lost. It is loaded once and never unloaded, and so
// are the callbacks, of which purego has a fixed number.
var process struct {
	once      sync.Once
	functions xlib
	err       error
	ioExit    uintptr
	// imGone is the callback of the end of an input method.
	imGone uintptr
	// inputMethods holds, by input method, the *Conn of each that is open, for
	// the callback of its end.
	inputMethods sync.Map
	// lost holds, by display, the *atomic.Bool of each open connection, for the
	// handler Xlib calls, on whatever thread, when one is lost.
	lost sync.Map
}

// load loads Xlib and prepares it, the first time.
func load() (*xlib, error) {
	process.once.Do(func() { process.err = prepare(&process.functions) })
	return &process.functions, process.err
}

func prepare(functions *xlib) error {
	handle, err := purego.Dlopen(libraryName, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("load %s: %w", libraryName, err)
	}
	for _, row := range functions.symbols() {
		// RegisterLibFunc panics on a missing symbol, so each is looked up here.
		address, err := purego.Dlsym(handle, row.name)
		if err != nil {
			return fmt.Errorf("load %s: symbol %s: %w", libraryName, row.name, err)
		}
		purego.RegisterFunc(row.target, address)
	}
	// First of the calls into Xlib, as it asks: Vulkan drivers use the
	// connection from threads of their own. It is for the whole process, and so
	// are the locale and the two error handlers set below.
	functions.initThreads()
	// Xlib 1.7 and later. Without it Xlib ends the process when the connection
	// is lost, as in every program of it.
	if address, err := purego.Dlsym(handle, "XSetIOErrorExitHandler"); err == nil {
		purego.RegisterFunc(&functions.setIOErrorExitHandler, address)
		process.ioExit = purego.NewCallback(func(display, _ uintptr) uintptr {
			if lost, ok := process.lost.Load(display); ok {
				lost.(*atomic.Bool).Store(true)
			}
			return 0
		})
		// The I/O error handler Xlib comes with ends the process before the
		// exit handler of the connection is asked. One that returns leaves it
		// to that handler; a connection without one still ends the process.
		functions.setIOErrorHandler(purego.NewCallback(func(uintptr) uintptr { return 0 }))
	}
	// An input method needs the character set of the user's locale. A Go program
	// is in the C locale unless it, or a library, sets another, so this takes
	// the environment's, as Ebitengine does; it is the process's.
	if functions.queryLocale(lcCType, 0) == "C" {
		functions.setLocale(lcCType, "")
	}
	process.imGone = purego.NewCallback(func(im, _, _ uintptr) uintptr {
		inputMethodDestroyed(im)
		return 0
	})
	// The handler Xlib comes with ends the process on any error of a request,
	// such as one on a window that is gone. This one lets the program go on:
	// what the window cannot go on after comes as an event. It must not call
	// into Xlib.
	functions.setErrorHandler(purego.NewCallback(func(_, _ uintptr) uintptr { return 0 }))
	return nil
}

// errNoDisplay is a server that cannot be reached.
var errNoDisplay = errors.New("no X display: is DISPLAY set?")
