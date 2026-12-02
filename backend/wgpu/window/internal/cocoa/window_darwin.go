//go:build darwin && (amd64 || arm64)

package cocoa

import (
	"errors"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ebitengine/purego/objc"
)

// The constants of AppKit this file uses.
const (
	// NSBackingStoreBuffered.
	backingBuffered = 2
	// NSWindowTabbingModeDisallowed.
	tabbingDisallowed = 2
	// NSTrackingAreaOptions: ask for cursorUpdate:, while the window is key,
	// over whatever of the view is visible.
	trackCursorUpdate = 0x04
	trackInKeyWindow  = 0x20
	trackVisibleRect  = 0x200
	// NSEventTypeKeyUp and NSEventMaskAny.
	eventTypeKeyUp = 11
	eventMaskAny   = uint64(math.MaxUint64)
)

// cursorDirectory holds the cursors of HIServices that NSCursor has no method
// for, each a picture with the place of its hot spot.
const cursorDirectory = "/System/Library/Frameworks/ApplicationServices.framework/Versions/A/Frameworks/" +
	"HIServices.framework/Versions/A/Resources/cursors/"

// Window is an NSWindow whose view has a CAMetalLayer. It is used on the main
// thread.
type Window struct {
	window, view, delegate, layer objc.ID
	// pending is what the methods of the view and the delegate have reported
	// since it was last taken.
	pending []Event
	// live is what OnLiveResize set.
	live func(happened []Event)
	// cursor is the NSCursor shown over the view, zero until one is set, which
	// shows the arrow. cursors are those made, by their shape: a map, looked up
	// when the cursor changes.
	cursor  objc.ID
	cursors map[CursorShape]madeCursor
	// fullscreenOwed is whether the window still has to enter full screen: true
	// from Open when Spec asks, false once it is asked of AppKit, and never set
	// again, so a user who leaves full screen is not put back.
	fullscreenOwed bool
	// addedResizable is whether the resizable bit of the style mask is there only
	// for the length of a change of full screen, and the window's to take back.
	addedResizable bool
	// marked is the length of the text an input method has not committed.
	marked uint64
}

type madeCursor struct {
	object objc.ID
	// source says where it comes from: "private", "image" or "fallback".
	source string
}

// Open makes a window with a content of spec.Width by spec.Height points, in the
// middle of the screen, not yet shown.
func Open(spec Spec) (*Window, error) {
	if err := errors.Join(bindSystem(), loadFrameworks()); err != nil {
		return nil, err
	}
	if err := registerClasses(); err != nil {
		return nil, err
	}
	var window *Window
	var err error
	Pool(func() { window, err = open(spec) })
	return window, err
}

func open(spec Spec) (*Window, error) {
	send(class("NSApplication"), "sharedApplication")
	registerDefaults()
	style, behavior := windowStyle(spec)
	frame := rect{Size: size{float64(spec.Width), float64(spec.Height)}}
	made := send(alloc("NSWindow"), "initWithContentRect:styleMask:backing:defer:",
		frame, style, uint64(backingBuffered), false)
	if made == 0 {
		return nil, errors.New("AppKit made no window: is there a session with a screen?")
	}
	window := &Window{window: made, cursors: map[CursorShape]madeCursor{}, fullscreenOwed: spec.Fullscreen}
	// close must not release the window a second time.
	send(made, "setReleasedWhenClosed:", false)
	window.view = send(send(objc.ID(viewClass), "alloc"), "initWithFrame:", frame)
	window.delegate = send(send(objc.ID(delegateClass), "alloc"), "init")
	window.layer = send(alloc("CAMetalLayer"), "init")
	if window.view == 0 || window.delegate == 0 || window.layer == 0 {
		window.destroy()
		return nil, errors.New("AppKit made no view, delegate or Metal layer")
	}
	windows.Lock()
	windows.byObject[window.view], windows.byObject[window.delegate] = window, window
	windows.Unlock()
	// A view that hosts a layer of its own: the layer first, then wantsLayer.
	send(window.view, "setLayer:", window.layer)
	send(window.view, "setWantsLayer:", true)
	area := send(alloc("NSTrackingArea"), "initWithRect:options:owner:userInfo:",
		frame, uint64(trackCursorUpdate|trackInKeyWindow|trackVisibleRect), window.view, objc.ID(0))
	send(window.view, "addTrackingArea:", area)
	send(area, "release")
	send(made, "setContentView:", window.view)
	if spec.MinWidth > 0 || spec.MinHeight > 0 {
		send(made, "setContentMinSize:", size{float64(spec.MinWidth), float64(spec.MinHeight)})
	}
	send(made, "makeFirstResponder:", window.view)
	send(made, "setTitle:", nsString(validTitle(spec.Title)))
	send(made, "setRestorable:", false)
	send(made, "setCollectionBehavior:", behavior)
	send(made, "setTabbingMode:", tabbingDisallowed)
	send(made, "center")
	send(made, "setDelegate:", window.delegate)
	window.layer.Send(selector("setContentsScale:"), ask[float64](made, "backingScaleFactor"))
	return window, nil
}

// registerDefaults turns press-and-hold off, so that holding a letter repeats it
// rather than showing the list of its accents, as Ebitengine does unless a
// program asks otherwise. A registered default is kept in memory and ranks below
// every other: nothing is written, and what the user or the program has stored
// wins. As Ebitengine's, it overrides what the program registered before for
// this one key, and for no other.
var registerDefaults = sync.OnceFunc(func() {
	no := send(class("NSNumber"), "numberWithBool:", false)
	defaults := send(class("NSDictionary"), "dictionaryWithObject:forKey:", no, nsString("ApplePressAndHoldEnabled"))
	send(send(class("NSUserDefaults"), "standardUserDefaults"), "registerDefaults:", defaults)
})

// validTitle is title as stringWithUTF8String: takes it: valid UTF-8, up to the
// first NUL. It answers nil to anything else, which setTitle: throws on.
func validTitle(title string) string {
	title, _, _ = strings.Cut(title, "\x00")
	return strings.ToValidUTF8(title, string(utf8.RuneError))
}

// Handle is the address of the NSWindow.
func (window *Window) Handle() uintptr { return uintptr(window.window) }

// Layer is the address of the CAMetalLayer, which lives until Close.
func (window *Window) Layer() uintptr { return uintptr(window.layer) }

// Size is the size of the view in pixels of its backing store, and the backing
// scale factor.
func (window *Window) Size() (width, height, scale float64) {
	backing := ask[rect](window.view, "convertRectToBacking:", ask[rect](window.view, "frame"))
	return backing.Size.Width, backing.Size.Height, ask[float64](window.window, "backingScaleFactor")
}

// Show puts the window on screen and brings the application forward.
func (window *Window) Show() {
	Pool(func() {
		prepareApplication()
		send(window.window, "makeKeyAndOrderFront:", objc.ID(0))
		send(send(class("NSApplication"), "sharedApplication"), "activateIgnoringOtherApps:", true)
		window.add(Visibility{Visible: true})
		// The screen may have given it another size or scale.
		window.resized()
	})
}

func (window *Window) add(happened Event) { window.pending = append(window.pending, happened) }

// take is what is pending, which it empties.
func (window *Window) take() []Event {
	taken := window.pending
	window.pending = nil
	return taken
}

// resized reports the size of the view, sets the scale of the layer to that of
// the screen it is on, and runs what OnLiveResize set.
func (window *Window) resized() {
	width, height, scale := window.Size()
	window.layer.Send(selector("setContentsScale:"), scale)
	window.add(Resize{Width: width, Height: height, Scale: scale})
	if window.live == nil {
		return
	}
	Pool(func() { window.live(window.withState(window.take())) })
}

// withState appends the modifier keys held now and where the pointer is.
func (window *Window) withState(happened []Event) []Event {
	flags := uint64(send(class("NSEvent"), "modifierFlags"))
	at := ask[point](window.window, "mouseLocationOutsideOfEventStream")
	frame := ask[rect](window.view, "frame")
	return append(happened, Modifiers{Flags: flags}, Pointer{
		X: at.X, Y: at.Y, Height: frame.Size.Height, Scale: ask[float64](window.window, "backingScaleFactor"),
	})
}

// Events appends what has happened to into, then the modifier keys held and the
// pointer. With no event of the application it waits for one, at most wait. It
// drains the autorelease pool of the call before and starts one that lasts to
// the next.
//
// AppKit runs a loop of its own inside this call while the user drags an edge of
// the window, moves it or has a menu open, so it may not return for as long as
// that lasts; OnLiveResize hears of the changes of size meanwhile.
func (window *Window) Events(wait time.Duration, into []Event) []Event {
	endTurnPool()
	turnPool.pool, turnPool.owner = poolPush(), window
	pump(wait)
	return window.withState(append(into, window.take()...))
}

// pump hands each event of the application to where it goes, first waiting for
// one at most wait.
func pump(wait time.Duration) {
	application := send(class("NSApplication"), "sharedApplication")
	// The value of NSDefaultRunLoopMode.
	mode := nsString("kCFRunLoopDefaultMode")
	until := send(class("NSDate"), "distantPast")
	if wait > 0 {
		until = send(class("NSDate"), "dateWithTimeIntervalSinceNow:", wait.Seconds())
	}
	for {
		happened := send(application, "nextEventMatchingMask:untilDate:inMode:dequeue:",
			eventMaskAny, until, mode, true)
		if happened == 0 {
			return
		}
		// NSApplication sends a keyUp with Command held to no window, so the key
		// would never go up.
		if send(happened, "type") == eventTypeKeyUp && eventFlags(happened)&FlagCommand != 0 {
			if key := send(application, "keyWindow"); key != 0 {
				send(key, "sendEvent:", happened)
			}
		}
		send(application, "sendEvent:", happened)
		until = send(class("NSDate"), "distantPast")
	}
}

// FramePresented tells the window that a frame has been presented. The first one
// after Open of a Spec with Fullscreen enters full screen; every other call does
// nothing.
//
// It is the first frame because AppKit enters full screen only after a buffer of
// the layer has been swapped: asked earlier, the window goes black and does not
// come back (Ebitengine issue 2599, which has its Update wait for a frame too).
// toggleFullScreen: is asynchronous: the window grows into its Space over about a
// second, and each step of it reaches the loop as windowDidResize:, as a drag of
// an edge does. It is asked once and never again: a user who leaves full screen
// stays out.
func (window *Window) FramePresented() {
	if !window.fullscreenOwed || window.window == 0 {
		return
	}
	window.fullscreenOwed = false
	Pool(window.toggleFullScreen)
}

// toggleFullScreen asks AppKit to toggle full screen, which it does for a window
// whose collection behavior has FullScreenPrimary only, so a fixed window, whose
// behavior is FullScreenNone, has the behavior of a resizable one for the length
// of the call and its own back after (as Ebitengine does). The resizable bit it
// also wants is added by the delegate, when AppKit says the change begins.
func (window *Window) toggleFullScreen() {
	current := ask[uint64](window.window, "collectionBehavior")
	send(window.window, "setCollectionBehavior:", fullScreenBehavior(current))
	send(window.window, "toggleFullScreen:", objc.ID(0))
	send(window.window, "setCollectionBehavior:", current)
}

// addResizable adds the resizable bit to the style mask of a window that lacks
// it, which AppKit needs on the window for as long as it changes full screen. The
// window takes it back with takeBackResizable.
func (window *Window) addResizable() {
	style := ask[uint64](window.window, "styleMask")
	if style&styleResizable != 0 {
		return
	}
	send(window.window, "setStyleMask:", style|styleResizable)
	window.addedResizable = true
}

func (window *Window) takeBackResizable() {
	if !window.addedResizable {
		return
	}
	window.addedResizable = false
	send(window.window, "setStyleMask:", ask[uint64](window.window, "styleMask")&^styleResizable)
}

// OnLiveResize sets what is run, from inside whatever call of AppKit changed the
// size of the view, with what has happened up to then, which Events does not
// report again. Nil sets none.
func (window *Window) OnLiveResize(redraw func(happened []Event)) { window.live = redraw }

// SetCursor sets the cursor over the view. AppKit sets its own as the pointer
// crosses windows, so the view sets it again each time AppKit asks
// (cursorUpdate:).
func (window *Window) SetCursor(shape CursorShape) {
	window.cursor = window.cursorOf(shape).object
	at := ask[point](window.window, "mouseLocationOutsideOfEventStream")
	if ask[bool](window.view, "mouse:inRect:", at, ask[rect](window.view, "frame")) {
		window.showCursor()
	}
}

func (window *Window) showCursor() {
	shown := window.cursor
	if shown == 0 {
		shown = send(class("NSCursor"), "arrowCursor")
	}
	send(shown, "set")
}

// CursorSource says where the cursor of shape comes from: "private", "image" or
// "fallback".
func (window *Window) CursorSource(shape CursorShape) string { return window.cursorOf(shape).source }

// cursorOf is the cursor of shape, made on first use and kept until Close.
func (window *Window) cursorOf(shape CursorShape) madeCursor {
	if made, ok := window.cursors[shape]; ok {
		return made
	}
	var made madeCursor
	Pool(func() {
		made = makeCursor(shape)
		send(made.object, "retain")
	})
	window.cursors[shape] = made
	return made
}

func makeCursor(shape CursorShape) madeCursor {
	cursors := class("NSCursor")
	if shape.Private != "" && ask[bool](cursors, "respondsToSelector:", selector(shape.Private)) {
		made := send(cursors, shape.Private)
		if made != 0 && ask[bool](made, "isKindOfClass:", cursors) {
			return madeCursor{made, "private"}
		}
	}
	if shape.Image != "" {
		if made := imageCursor(cursorDirectory + shape.Image + "/"); made != 0 {
			return madeCursor{made, "image"}
		}
	}
	return madeCursor{send(cursors, shape.Fallback), "fallback"}
}

// imageCursor is the cursor of a directory of HIServices, zero when macOS has
// none there. It is autoreleased.
func imageCursor(directory string) objc.ID {
	places := send(class("NSDictionary"), "dictionaryWithContentsOfFile:", nsString(directory+"info.plist"))
	picture := send(alloc("NSImage"), "initByReferencingFile:", nsString(directory+"cursor.pdf"))
	if picture == 0 {
		return 0
	}
	defer send(picture, "release")
	if places == 0 || !ask[bool](picture, "isValid") {
		return 0
	}
	spot := point{
		X: ask[float64](send(places, "valueForKey:", nsString("hotx")), "doubleValue"),
		Y: ask[float64](send(places, "valueForKey:", nsString("hoty")), "doubleValue"),
	}
	return send(send(alloc("NSCursor"), "initWithImage:hotSpot:", picture, spot), "autorelease")
}

// Close destroys the window. What it releases the layer for, as a surface of
// wgpu-native, is gone first. A second Close does nothing.
func (window *Window) Close() {
	if window.window == 0 {
		return
	}
	window.live = nil
	Pool(func() {
		window.destroy()
		// The window leaves the screen when the application next takes events.
		pump(0)
	})
	if turnPool.owner == window {
		endTurnPool()
	}
}

func (window *Window) destroy() {
	windows.Lock()
	delete(windows.byObject, window.view)
	delete(windows.byObject, window.delegate)
	windows.Unlock()
	send(window.window, "orderOut:", objc.ID(0))
	send(window.window, "setDelegate:", objc.ID(0))
	send(window.window, "close")
	for _, made := range window.cursors {
		send(made.object, "release")
	}
	for _, object := range []objc.ID{window.view, window.delegate, window.layer, window.window} {
		if object != 0 {
			send(object, "release")
		}
	}
	window.window, window.view, window.delegate, window.layer, window.cursor = 0, 0, 0, 0, 0
	window.cursors, window.pending = nil, nil
}
