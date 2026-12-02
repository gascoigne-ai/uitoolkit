//go:build darwin && (amd64 || arm64)

package cocoa

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego/objc"
)

// The classes of this package. They are the process's, made once, as are the
// functions of Go behind their methods, which are never freed.
var (
	viewClass, delegateClass, appDelegateClass objc.Class
)

// windows finds the Window of a view or of a window delegate: Objective-C keeps
// no pointer of Go. A map by the address of the object; a message to an object
// that is not in it, as one of a window that is closing, does nothing.
var windows = struct {
	sync.Mutex
	byObject map[objc.ID]*Window
}{byObject: map[objc.ID]*Window{}}

func windowOf(object objc.ID) *Window {
	windows.Lock()
	defer windows.Unlock()
	return windows.byObject[object]
}

// openWindows are the windows that are open, each once.
func openWindows() []*Window {
	windows.Lock()
	defer windows.Unlock()
	var open []*Window
	for object, window := range windows.byObject {
		if object == window.view {
			open = append(open, window)
		}
	}
	return open
}

// method is a method whose function of Go is run with the window of the object,
// when it has one.
func method(name string, run func(window *Window, event objc.ID)) objc.MethodDef {
	return objc.MethodDef{Cmd: selector(name), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
		if window := windowOf(self); window != nil {
			run(window, event)
		}
	}}
}

// answer is a method of no argument that always answers the same.
func answer[T any](name string, value T) objc.MethodDef {
	return objc.MethodDef{Cmd: selector(name), Fn: func(objc.ID, objc.SEL) T { return value }}
}

// button is a method of a mouse button going down or up. A negative number is
// asked of the event.
func button(name string, number int, down bool) objc.MethodDef {
	return method(name, func(window *Window, event objc.ID) {
		pressed := number
		if pressed < 0 {
			pressed = int(send(event, "buttonNumber"))
		}
		window.add(Button{Number: pressed, Down: down})
	})
}

func eventFlags(event objc.ID) uint64 {
	if event == 0 {
		return 0
	}
	return uint64(send(event, "modifierFlags"))
}

func keyCode(event objc.ID) uint16 { return uint16(send(event, "keyCode")) }

// viewMethods are those of the content view: the events of the mouse and the
// keyboard, and NSTextInputClient, through which AppKit gives the text that keys,
// dead keys and input methods type. The text an input method has not committed
// is not shown.
func viewMethods() []objc.MethodDef {
	return []objc.MethodDef{
		button("mouseDown:", 0, true), button("mouseUp:", 0, false),
		button("rightMouseDown:", 1, true), button("rightMouseUp:", 1, false),
		button("otherMouseDown:", -1, true), button("otherMouseUp:", -1, false),
		method("keyDown:", func(window *Window, event objc.ID) {
			window.add(Key{Down: true, Code: keyCode(event), Flags: eventFlags(event)})
			// What the key types comes back through insertText:.
			send(window.view, "interpretKeyEvents:", send(class("NSArray"), "arrayWithObject:", event))
		}),
		method("keyUp:", func(window *Window, event objc.ID) {
			window.add(Key{Code: keyCode(event), Flags: eventFlags(event)})
		}),
		method("flagsChanged:", func(window *Window, event objc.ID) {
			window.add(FlagsChanged{Code: keyCode(event), Flags: eventFlags(event)})
		}),
		{Cmd: selector("performKeyEquivalent:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) bool {
			window := windowOf(self)
			code, flags := keyCode(event), eventFlags(event)
			if window == nil || !ForcedKeyEquivalent(code, flags) {
				// What NSView answers when it has no subview.
				return false
			}
			window.add(Key{Down: true, Code: code, Flags: flags})
			return true
		}},
		method("scrollWheel:", func(window *Window, event objc.ID) {
			window.add(Scroll{
				DX: ask[float64](event, "scrollingDeltaX"), DY: ask[float64](event, "scrollingDeltaY"),
				Precise: ask[bool](event, "hasPreciseScrollingDeltas"),
			})
		}),
		{Cmd: selector("viewDidChangeBackingProperties"), Fn: func(self objc.ID, _ objc.SEL) {
			if window := windowOf(self); window != nil {
				window.resized()
			}
		}},
		method("cursorUpdate:", func(window *Window, _ objc.ID) { window.showCursor() }),
		answer("acceptsFirstResponder", true),
		answer("canBecomeKeyView", true),
		// A click that brings the window forward is also a click in it.
		{Cmd: selector("acceptsFirstMouse:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return true }},

		{Cmd: selector("insertText:replacementRange:"), Fn: func(self objc.ID, _ objc.SEL, text objc.ID, _ stringRange) {
			window := windowOf(self)
			if window == nil {
				return
			}
			window.marked = 0
			if ask[bool](text, "isKindOfClass:", class("NSAttributedString")) {
				text = send(text, "string")
			}
			current := send(send(class("NSApplication"), "sharedApplication"), "currentEvent")
			window.add(Text{Text: goString(text), Flags: eventFlags(current)})
		}},
		{Cmd: selector("setMarkedText:selectedRange:replacementRange:"),
			Fn: func(self objc.ID, _ objc.SEL, text objc.ID, _, _ stringRange) {
				window := windowOf(self)
				if window == nil {
					return
				}
				if ask[bool](text, "isKindOfClass:", class("NSAttributedString")) {
					text = send(text, "string")
				}
				window.marked = uint64(send(text, "length"))
			}},
		{Cmd: selector("unmarkText"), Fn: func(self objc.ID, _ objc.SEL) {
			if window := windowOf(self); window != nil {
				window.marked = 0
			}
		}},
		{Cmd: selector("hasMarkedText"), Fn: func(self objc.ID, _ objc.SEL) bool {
			window := windowOf(self)
			return window != nil && window.marked > 0
		}},
		{Cmd: selector("markedRange"), Fn: func(self objc.ID, _ objc.SEL) stringRange {
			if window := windowOf(self); window != nil && window.marked > 0 {
				return stringRange{0, window.marked}
			}
			return stringRange{notFound, 0}
		}},
		answer("selectedRange", stringRange{notFound, 0}),
		{Cmd: selector("validAttributesForMarkedText"), Fn: func(objc.ID, objc.SEL) objc.ID {
			return send(class("NSArray"), "array")
		}},
		{Cmd: selector("attributedSubstringForProposedRange:actualRange:"),
			Fn: func(objc.ID, objc.SEL, stringRange, uintptr) objc.ID { return 0 }},
		{Cmd: selector("characterIndexForPoint:"), Fn: func(objc.ID, objc.SEL, point) uint64 { return 0 }},
		// Where an input method puts its list: at the window.
		{Cmd: selector("firstRectForCharacterRange:actualRange:"),
			Fn: func(self objc.ID, _ objc.SEL, _ stringRange, _ uintptr) rect {
				window := windowOf(self)
				if window == nil {
					return rect{}
				}
				return rect{Origin: ask[rect](window.window, "frame").Origin}
			}},
		// The commands keys are bound to, as moving to the start of a line, are
		// the host's to carry out; without this AppKit beeps.
		{Cmd: selector("doCommandBySelector:"), Fn: func(objc.ID, objc.SEL, objc.SEL) {}},
	}
}

func delegateMethods() []objc.MethodDef {
	return []objc.MethodDef{
		// The window stays until the program closes it.
		{Cmd: selector("windowShouldClose:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) bool {
			if window := windowOf(self); window != nil {
				window.add(CloseRequest{})
			}
			return false
		}},
		method("windowDidResize:", func(window *Window, _ objc.ID) { window.resized() }),
		method("windowDidMiniaturize:", func(window *Window, _ objc.ID) { window.add(Visibility{}) }),
		method("windowDidDeminiaturize:", func(window *Window, _ objc.ID) { window.add(Visibility{Visible: true}) }),
		method("windowDidBecomeKey:", func(window *Window, _ objc.ID) {
			window.add(Focus{In: true})
			window.showCursor()
		}),
		method("windowDidResignKey:", func(window *Window, _ objc.ID) { window.add(Focus{}) }),
		// A window that is not resizable has the bit while it enters or leaves
		// full screen, as Ebitengine does.
		method("windowWillEnterFullScreen:", func(window *Window, _ objc.ID) { window.addResizable() }),
		method("windowDidEnterFullScreen:", func(window *Window, _ objc.ID) { window.takeBackResizable() }),
		method("windowWillExitFullScreen:", func(window *Window, _ objc.ID) { window.addResizable() }),
		method("windowDidExitFullScreen:", func(window *Window, _ objc.ID) { window.takeBackResizable() }),
	}
}

// appDelegateMethods turn a request to quit the application, as Command+Q makes,
// into a request to close its windows, so the program ends its own way.
func appDelegateMethods() []objc.MethodDef {
	// NSTerminateCancel.
	const cancel uint64 = 0
	return []objc.MethodDef{
		{Cmd: selector("applicationShouldTerminate:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint64 {
			for _, window := range openWindows() {
				window.add(CloseRequest{})
			}
			return cancel
		}},
	}
}

var registerClasses = sync.OnceValue(func() error {
	classes := []struct {
		made     *objc.Class
		name     string
		super    string
		protocol string
		methods  []objc.MethodDef
	}{
		{&viewClass, "UITKView", "NSView", "NSTextInputClient", viewMethods()},
		{&delegateClass, "UITKWindowDelegate", "NSObject", "NSWindowDelegate", delegateMethods()},
		// NSApplicationDelegate is not declared: Ebitengine found that AppKit on
		// macOS 14 then crashes in nextEventMatchingMask:, and AppKit asks by
		// respondsToSelector: anyway.
		{&appDelegateClass, "UITKAppDelegate", "NSObject", "", appDelegateMethods()},
	}
	for _, one := range classes {
		var protocols []*objc.Protocol
		if protocol := objc.GetProtocol(one.protocol); one.protocol != "" && protocol != nil {
			protocols = append(protocols, protocol)
		}
		made, err := objc.RegisterClass(one.name, objc.GetClass(one.super), protocols, nil, one.methods)
		if err != nil {
			return fmt.Errorf("make the class %s: %w", one.name, err)
		}
		*one.made = made
	}
	return nil
})
