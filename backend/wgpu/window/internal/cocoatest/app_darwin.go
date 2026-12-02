//go:build darwin && (amd64 || arm64)

package cocoatest

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type point struct{ X, Y float64 }

type size struct{ Width, Height float64 }

type rect struct {
	Origin point
	Size   size
}

// The NSEventTypes the tests post (NSEvent.h).
type EventType uint64

// The events a test posts.
const (
	LeftMouseDown  EventType = 1
	LeftMouseUp    EventType = 2
	RightMouseDown EventType = 3
	RightMouseUp   EventType = 4
	KeyDown        EventType = 10
	KeyUp          EventType = 11
	FlagsChanged   EventType = 12
)

// KeyEvent is an NSEvent of a key.
type KeyEvent struct {
	Type  EventType
	Code  uint16
	Flags uint64
	// Characters is what the event types, and IgnoringModifiers what it would
	// without them, which a key equivalent is matched by.
	Characters, IgnoringModifiers string
	Repeat                        bool
}

func message(receiver objc.ID, name string, args ...any) objc.ID {
	return receiver.Send(objc.RegisterName(name), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func text(value string) objc.ID { return message(class("NSString"), "stringWithUTF8String:", value) }

func application() objc.ID { return message(class("NSApplication"), "sharedApplication") }

func number(window uintptr) int { return int(message(objc.ID(window), "windowNumber")) }

// post puts an event at the end of the queue of this application.
func post(event objc.ID) {
	message(application(), "postEvent:atStart:", event, false)
}

// keyEventWith is the constructor of a key event. Its last arguments go on the
// stack, which arm64 of Apple packs by their size; purego does that for the
// parameters of a function and not for the arguments of objc.Send, so this one
// message is bound with its own signature.
var keyEventWith = sync.OnceValue(func() func(receiver objc.ID, constructor objc.SEL, kind uint64, location point,
	flags uint64, timestamp float64, window int, context objc.ID, characters, ignoringModifiers objc.ID,
	repeat bool, code uint16) objc.ID {
	runtime, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic(err)
	}
	var send func(objc.ID, objc.SEL, uint64, point, uint64, float64, int, objc.ID, objc.ID, objc.ID, bool, uint16) objc.ID
	purego.RegisterLibFunc(&send, runtime, "objc_msgSend")
	return send
})

// PostKey posts a key event to window.
func PostKey(window uintptr, key KeyEvent) {
	constructor := objc.RegisterName("keyEventWithType:location:modifierFlags:timestamp:windowNumber:" +
		"context:characters:charactersIgnoringModifiers:isARepeat:keyCode:")
	made := keyEventWith()(class("NSEvent"), constructor, uint64(key.Type), point{}, key.Flags, 0,
		number(window), 0, text(key.Characters), text(key.IgnoringModifiers), key.Repeat, key.Code)
	post(made)
}

// PostMouse posts a mouse button event at (x, y) points from the bottom left of
// window.
func PostMouse(window uintptr, kind EventType, x, y float64) {
	constructor := objc.RegisterName("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:" +
		"context:eventNumber:clickCount:pressure:")
	post(objc.Send[objc.ID](class("NSEvent"), constructor, uint64(kind), point{x, y}, uint64(0), float64(0),
		number(window), objc.ID(0), 0, 1, float32(1)))
}

// PerformClose presses the close button of window.
func PerformClose(window uintptr) { message(objc.ID(window), "performClose:", objc.ID(0)) }

// Miniaturize puts window into the Dock.
func Miniaturize(window uintptr) { message(objc.ID(window), "miniaturize:", objc.ID(0)) }

// Deminiaturize takes window out of the Dock.
func Deminiaturize(window uintptr) { message(objc.ID(window), "deminiaturize:", objc.ID(0)) }

// SetContentSize resizes the content of window, in points.
func SetContentSize(window uintptr, width, height float64) {
	message(objc.ID(window), "setContentSize:", size{width, height})
}

var resizer = sync.OnceValue(func() objc.Class {
	made, err := objc.RegisterClass("UITKTestResizer", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("enlarge:"),
		Fn: func(_ objc.ID, _ objc.SEL, window objc.ID) {
			content := objc.Send[rect](message(window, "contentView"), objc.RegisterName("frame"))
			SetContentSize(uintptr(window), content.Size.Width+40, content.Size.Height+30)
		},
	}})
	if err != nil {
		panic(err)
	}
	return made
})

// EnlargeFromTheRunLoop has the run loop widen window by 40 points and heighten
// it by 30 the next time it waits for events, so the size changes while a poll
// of the window has not returned.
func EnlargeFromTheRunLoop(window uintptr) {
	target := message(message(objc.ID(resizer()), "new"), "autorelease")
	objc.Send[objc.ID](target, objc.RegisterName("performSelector:withObject:afterDelay:"),
		objc.RegisterName("enlarge:"), objc.ID(window), float64(0))
}

// IsKey reports whether window has the keyboard.
func IsKey(window uintptr) bool {
	return objc.Send[bool](objc.ID(window), objc.RegisterName("isKeyWindow"))
}

// IsMiniaturized reports whether window is in the Dock.
func IsMiniaturized(window uintptr) bool {
	return objc.Send[bool](objc.ID(window), objc.RegisterName("isMiniaturized"))
}

// BackingScale is the backing scale factor of window.
func BackingScale(window uintptr) float64 {
	return objc.Send[float64](objc.ID(window), objc.RegisterName("backingScaleFactor"))
}

// Title is the title of window.
func Title(window uintptr) string {
	return objc.Send[string](message(objc.ID(window), "title"), objc.RegisterName("UTF8String"))
}

// ContentMinSize is the smallest content of window, in points.
func ContentMinSize(window uintptr) (width, height float64) {
	least := objc.Send[size](objc.ID(window), objc.RegisterName("contentMinSize"))
	return least.Width, least.Height
}

// CollectionBehavior is the NSWindowCollectionBehavior of window.
func CollectionBehavior(window uintptr) uint64 {
	return uint64(message(objc.ID(window), "collectionBehavior"))
}

// The NSWindowStyleMask and NSWindowCollectionBehavior bits the tests read and
// set (NSWindow.h).
const (
	styleResizable    = 1 << 3
	styleFullScreen   = 1 << 14
	fullScreenPrimary = 1 << 7
	fullScreenNone    = 1 << 9
)

func styleMask(window uintptr) uint64 { return uint64(message(objc.ID(window), "styleMask")) }

// FullScreen reports whether window is in full screen: whether its style mask has
// NSWindowStyleMaskFullScreen, which AppKit sets once the window has entered.
func FullScreen(window uintptr) bool { return styleMask(window)&styleFullScreen != 0 }

// Resizable reports whether the style mask of window has the resizable bit.
func Resizable(window uintptr) bool { return styleMask(window)&styleResizable != 0 }

// ScreenWidth is the width in points of the screen window is on.
func ScreenWidth(window uintptr) float64 {
	screen := message(objc.ID(window), "screen")
	return objc.Send[rect](screen, objc.RegisterName("frame")).Size.Width
}

// ToggleFullScreen enters or leaves full screen, as the green button does.
// AppKit does it only for a window that may, so the window may for as long as it
// takes, whatever its collection behavior is.
func ToggleFullScreen(window uintptr) {
	behavior := message(objc.ID(window), "collectionBehavior")
	message(objc.ID(window), "setCollectionBehavior:", (uint64(behavior)|fullScreenPrimary)&^fullScreenNone)
	message(objc.ID(window), "toggleFullScreen:", objc.ID(0))
	message(objc.ID(window), "setCollectionBehavior:", uint64(behavior))
}

func standardDefaults() objc.ID { return message(class("NSUserDefaults"), "standardUserDefaults") }

// boolOf is the boolean of key in a dictionary of defaults, when it has one.
func boolOf(domain objc.ID, key string) (value, ok bool) {
	if domain == 0 {
		return false, false
	}
	number := message(domain, "objectForKey:", text(key))
	if number == 0 {
		return false, false
	}
	return objc.Send[bool](number, objc.RegisterName("boolValue")), true
}

// RegisteredDefault is what the process has registered for key: the lowest of
// the domains of NSUserDefaults, kept in memory only. What the user has set is
// in domains above it, which this does not read.
func RegisteredDefault(key string) (value, ok bool) {
	return boolOf(message(standardDefaults(), "volatileDomainForName:", text("NSRegistrationDomain")), key)
}

// StoredDefault is what is stored on disk for key in the domain of this process
// alone, which a program that only registers a default leaves empty.
func StoredDefault(key string) (value, ok bool) {
	name := message(message(class("NSProcessInfo"), "processInfo"), "processName")
	return boolOf(message(standardDefaults(), "persistentDomainForName:", name), key)
}

// OpenOtherWindow makes a second window of this process and gives it the
// keyboard. The function it returns closes it.
func OpenOtherWindow() (closeIt func()) {
	const titled, buffered = 1, 2
	window := objc.Send[objc.ID](message(class("NSWindow"), "alloc"),
		objc.RegisterName("initWithContentRect:styleMask:backing:defer:"),
		rect{Size: size{120, 80}}, uint64(titled), uint64(buffered), false)
	message(window, "setReleasedWhenClosed:", false)
	message(window, "makeKeyAndOrderFront:", objc.ID(0))
	return func() {
		message(window, "close")
		message(window, "release")
	}
}

// Autoreleased leaves an object to the autorelease pool of the caller, and
// returns what says whether that pool has been drained.
func Autoreleased() (drained func() bool) {
	object := message(message(class("NSObject"), "alloc"), "init")
	// One reference for the pool and one for drained, which keeps the object to
	// ask it.
	message(message(object, "retain"), "autorelease")
	return func() bool { return int(message(object, "retainCount")) == 1 }
}

type textRange struct{ Location, Length uint64 }

// InputClient is the content view of a window as an input method sees it.
type InputClient struct{ view objc.ID }

// ViewOf is the content view of window.
func ViewOf(window uintptr) InputClient { return InputClient{message(objc.ID(window), "contentView")} }

// ConformsToTextInput reports whether the view declares NSTextInputClient,
// without which AppKit gives it no text.
func (client InputClient) ConformsToTextInput() bool {
	return objc.Send[bool](client.view, objc.RegisterName("conformsToProtocol:"),
		objc.GetProtocol("NSTextInputClient"))
}

// SetMarkedText gives the view text that is not committed.
func (client InputClient) SetMarkedText(value string) {
	message(client.view, "setMarkedText:selectedRange:replacementRange:", text(value), textRange{}, textRange{})
}

// UnmarkText takes the uncommitted text back.
func (client InputClient) UnmarkText() { message(client.view, "unmarkText") }

// MarkedLength is how long markedRange says the uncommitted text is, 0 when
// hasMarkedText says there is none.
func (client InputClient) MarkedLength() uint64 {
	marked := objc.Send[textRange](client.view, objc.RegisterName("markedRange"))
	if !objc.Send[bool](client.view, objc.RegisterName("hasMarkedText")) {
		return 0
	}
	return marked.Length
}

// InsertAttributedText commits value as an NSAttributedString, as an input
// method does.
func (client InputClient) InsertAttributedText(value string) {
	committed := message(message(class("NSAttributedString"), "alloc"), "initWithString:", text(value))
	message(client.view, "insertText:replacementRange:", committed, textRange{})
	message(committed, "release")
}

// CandidateOrigin is where the view tells an input method to put its list.
func (client InputClient) CandidateOrigin() (x, y float64) {
	place := objc.Send[rect](client.view, objc.RegisterName("firstRectForCharacterRange:actualRange:"),
		textRange{}, uintptr(0))
	return place.Origin.X, place.Origin.Y
}

// Origin is where window is on the screen.
func Origin(window uintptr) (x, y float64) {
	frame := objc.Send[rect](objc.ID(window), objc.RegisterName("frame"))
	return frame.Origin.X, frame.Origin.Y
}

// MenuItem is one item of a menu of the application.
type MenuItem struct {
	Title, Action, Key string
	// Modifiers are the keyEquivalentModifierMask of an item with a Key.
	Modifiers uint64
	Separator bool
}

func stringOf(value objc.ID) string {
	if value == 0 {
		return ""
	}
	return objc.Send[string](value, objc.RegisterName("UTF8String"))
}

// selectorName is sel_getName of the runtime.
var selectorName = sync.OnceValue(func() func(objc.SEL) string {
	runtime, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic(err)
	}
	var name func(objc.SEL) string
	purego.RegisterLibFunc(&name, runtime, "sel_getName")
	return name
})

func itemsOf(menu objc.ID) []MenuItem {
	var items []MenuItem
	for index := range int(message(menu, "numberOfItems")) {
		item := message(menu, "itemAtIndex:", index)
		if objc.Send[bool](item, objc.RegisterName("isSeparatorItem")) {
			items = append(items, MenuItem{Separator: true})
			continue
		}
		made := MenuItem{Title: stringOf(message(item, "title")), Key: stringOf(message(item, "keyEquivalent"))}
		if action := objc.SEL(message(item, "action")); action != 0 {
			made.Action = selectorName()(action)
		}
		if made.Key != "" {
			made.Modifiers = uint64(message(item, "keyEquivalentModifierMask"))
		}
		items = append(items, made)
	}
	return items
}

// Menus is the menu bar of the application: the items of its app menu and of the
// menu titled "Window", whether the application has been told that is its windows
// menu, and the title of the item whose submenu is the services menu. What is in
// the services menu is not read: it is what the user has installed. AppKit does
// not say what its apple menu is.
type Menus struct {
	App, Window   []MenuItem
	IsWindowsMenu bool
	ServicesItem  string
	// Top is how many items the bar has.
	Top int
}

// ReadMenus reads the menu bar.
func ReadMenus() Menus {
	var menus Menus
	bar := message(application(), "mainMenu")
	if bar == 0 {
		return menus
	}
	menus.Top = int(message(bar, "numberOfItems"))
	if menus.Top == 0 {
		return menus
	}
	app := message(message(bar, "itemAtIndex:", 0), "submenu")
	menus.App = itemsOf(app)
	for index := 1; index < menus.Top; index++ {
		menu := message(message(bar, "itemAtIndex:", index), "submenu")
		if stringOf(message(menu, "title")) == "Window" {
			menus.Window = itemsOf(menu)
			menus.IsWindowsMenu = message(application(), "windowsMenu") == menu
		}
	}
	services := message(application(), "servicesMenu")
	for index := range int(message(app, "numberOfItems")) {
		item := message(app, "itemAtIndex:", index)
		if services != 0 && message(item, "submenu") == services {
			menus.ServicesItem = stringOf(message(item, "title"))
		}
	}
	return menus
}

// SetOwnMenu gives the application a menu bar of a program's own, with one empty
// menu of the title.
func SetOwnMenu(title string) {
	bar := message(message(class("NSMenu"), "alloc"), "init")
	holder := message(message(class("NSMenuItem"), "alloc"), "init")
	menu := message(message(class("NSMenu"), "alloc"), "initWithTitle:", text(title))
	message(holder, "setSubmenu:", menu)
	message(bar, "addItem:", holder)
	message(application(), "setMainMenu:", bar)
}
