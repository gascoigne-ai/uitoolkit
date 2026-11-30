package x11

// Event is an event of the window, as Xlib reports it. The set is closed, a type
// for each kind. These are the records of the wire; package window says what
// they mean.
type Event interface{ x11Event() }

// Key is a KeyPress, or with Down false a KeyRelease.
type Key struct {
	Down bool
	// Keycode is the one of the event as it arrived, which an input method may
	// clear while it filters it.
	Keycode uint32
	// State is the modifier mask before the event.
	State uint32
	// Time is the server's clock in milliseconds, which wraps.
	Time uint32
	// Text is what a KeyPress types, committed by the input method or, without
	// one, read from its keysym. It is empty when the input method took the
	// press.
	Text string
}

// Button is a ButtonPress, or with Down false a ButtonRelease. Buttons 4 to 7
// are steps of the wheel.
type Button struct {
	Down   bool
	Button uint32
}

// Focus is a FocusIn, or with In false a FocusOut.
type Focus struct {
	In bool
	// Mode tells a change of focus (NotifyNormal) from one a keyboard grab
	// makes.
	Mode int32
}

// The modes of a Focus that a keyboard grab makes.
const (
	NotifyGrab   = 1
	NotifyUngrab = 2
)

// The bits of the State of a Key.
const (
	ShiftMask   = 1 << 0
	ControlMask = 1 << 2
	// Mod1Mask is Alt on the keyboards of today.
	Mod1Mask = 1 << 3
)

// Configure is a ConfigureNotify: the size of the window in pixels.
type Configure struct{ Width, Height int32 }

// Map is a MapNotify, or with Mapped false an UnmapNotify.
type Map struct{ Mapped bool }

// Destroy is a DestroyNotify: the window is gone.
type Destroy struct{}

// ClientMessage is a ClientMessage of 32-bit data, such as the request of a
// window manager to close the window.
type ClientMessage struct {
	Type uint64
	// Data is the first of its five values.
	Data uint64
}

// Remap is the keyboard mapping as it is now. It comes before the first key,
// and again before the first key after the server changed the mapping.
type Remap struct{ Keysyms *Keysyms }

// keyboardRemapped is a MappingNotify of the keyboard. It stays in the
// package: Conn answers it with a Remap.
type keyboardRemapped struct{}

// Lost is the connection to the server being gone. Xlib reports it through a
// handler and not as an event.
type Lost struct{}

func (Key) x11Event()              {}
func (Button) x11Event()           {}
func (Focus) x11Event()            {}
func (Configure) x11Event()        {}
func (Map) x11Event()              {}
func (Destroy) x11Event()          {}
func (ClientMessage) x11Event()    {}
func (Lost) x11Event()             {}
func (keyboardRemapped) x11Event() {}
func (Remap) x11Event()            {}
