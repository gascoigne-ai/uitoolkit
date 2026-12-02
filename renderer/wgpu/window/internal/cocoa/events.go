package cocoa

// Event is what the window or its view reports. The set is closed, a type for
// each kind. These are what AppKit says; package wgpuwindow says what they mean.
type Event interface{ cocoaEvent() }

// Key is a keyDown:, or with Down false a keyUp:, of the view. A press is also
// a performKeyEquivalent: of the view for the chords of ForcedKeyEquivalent,
// which get no keyDown:.
type Key struct {
	Down bool
	// Code is the virtual key code, the kVK_ constants of HIToolbox.
	Code uint16
	// Flags are the NSEventModifierFlags of the event.
	Flags uint64
}

// FlagsChanged is a flagsChanged: of the view: a modifier key, or Caps Lock,
// went down or up. Which of the two it does not say.
type FlagsChanged struct {
	Code  uint16
	Flags uint64
}

// Text is an insertText:replacementRange: of the view.
type Text struct {
	Text string
	// Flags are the NSEventModifierFlags of the event being handled when the
	// text came.
	Flags uint64
}

// Button is a mouse button going down or up over the view. Number is the
// buttonNumber of AppKit: 0 left, 1 right, 2 middle.
type Button struct {
	Number int
	Down   bool
}

// Scroll is a scrollWheel: of the view: scrollingDeltaX and Y, and whether they
// are precise, in points, or steps of a wheel.
type Scroll struct {
	DX, DY  float64
	Precise bool
}

// Focus is the window becoming key, or with In false resigning it.
type Focus struct{ In bool }

// Resize is the size of the view in pixels of its backing store, and the backing
// scale factor of the window.
type Resize struct {
	Width, Height float64
	Scale         float64
}

// Visibility is the window coming on screen, or with Visible false going into
// the Dock.
type Visibility struct{ Visible bool }

// CloseRequest is the close button, or the application being asked to quit.
type CloseRequest struct{}

// Modifiers are the modifier keys the system reports as held now
// (+[NSEvent modifierFlags]), once a poll.
type Modifiers struct{ Flags uint64 }

// Pointer is where the pointer is, in points from the bottom left of the view
// (mouseLocationOutsideOfEventStream), with the height of the view in points and
// the backing scale factor.
type Pointer struct {
	X, Y, Height float64
	Scale        float64
}

func (Key) cocoaEvent()          {}
func (FlagsChanged) cocoaEvent() {}
func (Text) cocoaEvent()         {}
func (Button) cocoaEvent()       {}
func (Scroll) cocoaEvent()       {}
func (Focus) cocoaEvent()        {}
func (Resize) cocoaEvent()       {}
func (Visibility) cocoaEvent()   {}
func (CloseRequest) cocoaEvent() {}
func (Modifiers) cocoaEvent()    {}
func (Pointer) cocoaEvent()      {}

// The bits of NSEventModifierFlags the window reads (NSEvent.h).
const (
	FlagCapsLock uint64 = 1 << 16
	FlagShift    uint64 = 1 << 17
	FlagControl  uint64 = 1 << 18
	FlagOption   uint64 = 1 << 19
	FlagCommand  uint64 = 1 << 20
)

// The virtual key codes (Events.h) of the chords of ForcedKeyEquivalent.
const (
	codeTab    = 0x30
	codeEscape = 0x35
	codePeriod = 0x2F
)

// ForcedKeyEquivalent reports whether a key equivalent is one AppKit keeps for
// itself and never sends as keyDown:, so the view takes it as a press.
func ForcedKeyEquivalent(code uint16, flags uint64) bool {
	if flags&FlagControl != 0 && (code == codeTab || code == codeEscape) {
		return true
	}
	return flags&FlagCommand != 0 && code == codePeriod
}

// CursorShape names a cursor of AppKit: Private, when set, is a class method of
// NSCursor that is used when the class responds to it; Image, when set, is a
// directory of the cursors of HIServices; Fallback is a public class method of
// NSCursor, used when the others give no cursor.
type CursorShape struct {
	Private  string
	Image    string
	Fallback string
}
