//go:build darwin && (amd64 || arm64)

package cocoa

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

// NSApplicationActivationPolicyRegular: an application with a Dock icon and a
// menu bar, as a program that is not in a bundle is not by itself.
const activationRegular = 0

// The modifier flags of the key equivalents of the menu beyond Command.
const commandOption, commandControl = FlagCommand | FlagOption, FlagCommand | FlagControl

// menuItem is one item of a menu: its title, the selector it sends to the first
// responder that takes it, and its key equivalent with Command, or with
// modifiers when they are set. The zero value is a separator.
type menuItem struct {
	title, action, key string
	modifiers          uint64
	// holdsServices is the item whose submenu AppKit fills with the services.
	holdsServices bool
}

var menuSeparator menuItem

// newMenu adds a menu titled title, still empty, to bar and returns it. bar
// keeps it.
func newMenu(bar objc.ID, title string) objc.ID {
	holder := send(alloc("NSMenuItem"), "init")
	menu := send(alloc("NSMenu"), "initWithTitle:", nsString(title))
	send(holder, "setSubmenu:", menu)
	send(bar, "addItem:", holder)
	send(menu, "release")
	send(holder, "release")
	return menu
}

// addItems appends items to menu, a menu of application.
func addItems(application, menu objc.ID, items []menuItem) {
	for _, item := range items {
		if item == menuSeparator {
			send(menu, "addItem:", send(class("NSMenuItem"), "separatorItem"))
			continue
		}
		action := objc.SEL(0)
		if item.action != "" {
			action = selector(item.action)
		}
		added := send(menu, "addItemWithTitle:action:keyEquivalent:", nsString(item.title), action, nsString(item.key))
		if item.modifiers != 0 {
			send(added, "setKeyEquivalentModifierMask:", item.modifiers)
		}
		if item.holdsServices {
			services := send(alloc("NSMenu"), "init")
			send(application, "setServicesMenu:", services)
			send(added, "setSubmenu:", services)
			send(services, "release")
		}
	}
}

// setMenu gives the application the menu bar Ebitengine gives it (createMenuBar
// of its GLFW), so that a window takes the same key chords from the host: Hide,
// Hide Others, Quit, Minimize and Full Screen. About, Services and Bring All to
// Front have none. A program that has set a menu of its own keeps it, and
// nothing here is told to its application.
func setMenu(application objc.ID) {
	if send(application, "mainMenu") != 0 {
		return
	}
	name := goString(send(send(class("NSProcessInfo"), "processInfo"), "processName"))
	bar := send(alloc("NSMenu"), "init")
	send(application, "setMainMenu:", bar)
	send(bar, "release")

	appMenu := newMenu(bar, "")
	addItems(application, appMenu, []menuItem{
		{title: "About " + name, action: "orderFrontStandardAboutPanel:"},
		menuSeparator,
		{title: "Services", holdsServices: true},
		menuSeparator,
		{title: "Hide " + name, action: "hide:", key: "h"},
		{title: "Hide Others", action: "hideOtherApplications:", key: "h", modifiers: commandOption},
		{title: "Show All", action: "unhideAllApplications:"},
		menuSeparator,
		{title: "Quit " + name, action: "terminate:", key: "q"},
	})

	windowMenu := newMenu(bar, "Window")
	// AppKit adds its own items, as the list of windows, to the menu it is told
	// is that of the windows.
	send(application, "setWindowsMenu:", windowMenu)
	addItems(application, windowMenu, []menuItem{
		{title: "Minimize", action: "performMiniaturize:", key: "m"},
		{title: "Zoom", action: "performZoom:"},
		menuSeparator,
		{title: "Bring All to Front", action: "arrangeInFront:"},
		menuSeparator,
		{title: "Enter Full Screen", action: "toggleFullScreen:", key: "f", modifiers: commandControl},
	})

	// Not in AppKit's headers; without it the app menu is not treated as the
	// application's own.
	if ask[bool](application, "respondsToSelector:", selector("setAppleMenu:")) {
		send(application, "performSelector:withObject:", selector("setAppleMenu:"), appMenu)
	}
}

// prepareApplication makes the process an application that can show a window,
// once, when the first window is shown. A program that has set the delegate or
// the menu of its application keeps them.
var prepareApplication = sync.OnceFunc(func() {
	application := send(class("NSApplication"), "sharedApplication")
	send(application, "setActivationPolicy:", activationRegular)
	if send(application, "delegate") == 0 {
		// The application keeps no reference, so this one is never released.
		send(application, "setDelegate:", send(send(objc.ID(appDelegateClass), "alloc"), "init"))
	}
	setMenu(application)
	send(application, "finishLaunching")
})
