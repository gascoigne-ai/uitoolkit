//go:build darwin && (amd64 || arm64)

package host

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/window/internal/cocoatest"
)

// The modifier flags of key equivalents (NSEvent.h).
const (
	menuFunction uint64 = 1 << 23
	menuControl  uint64 = 1 << 18
	menuOption   uint64 = 1 << 19
	menuCommand  uint64 = 1 << 20
)

// shownMenus is the menu bar once a window is on screen.
func shownMenus(window liveWindow) cocoatest.Menus {
	window.platform.show()
	for range 10 {
		pollFor(window.platform, tickPeriod, nil)
	}
	return cocoatest.ReadMenus()
}

// addedByAppKit is an item AppKit puts in a menu by itself, with the Fn key: on
// macOS 26 a second "Enter Full Screen", which the menu bar had before it had a
// windows menu too.
func addedByAppKit(item cocoatest.MenuItem) bool { return item.Modifiers&menuFunction != 0 }

// The menu bar is the one of Ebitengine 2.10.5 (createMenuBar of its GLFW).
func TestTheMenuBarIsEbitengines(t *testing.T) {
	withWindow(t, func(window liveWindow) {
		menus := shownMenus(window)

		// AppKit names the menu after the process, which is this test binary
		// (host.test since the package moved; window.test before).
		name := filepath.Base(os.Args[0])
		separator := cocoatest.MenuItem{Separator: true}
		wantApp := []cocoatest.MenuItem{
			{Title: "About " + name, Action: "orderFrontStandardAboutPanel:"},
			separator,
			// The action AppKit gives an item that opens a submenu.
			{Title: "Services", Action: "submenuAction:"},
			separator,
			{Title: "Hide " + name, Action: "hide:", Key: "h", Modifiers: menuCommand},
			{Title: "Hide Others", Action: "hideOtherApplications:", Key: "h", Modifiers: menuOption | menuCommand},
			{Title: "Show All", Action: "unhideAllApplications:"},
			separator,
			{Title: "Quit " + name, Action: "terminate:", Key: "q", Modifiers: menuCommand},
		}
		if !slices.Equal(menus.App, wantApp) {
			t.Errorf("the app menu is\n%+v\nwant\n%+v", menus.App, wantApp)
		}
		// AppKit may add items of its own to the windows menu, so ours are
		// asked for as they begin it.
		wantWindow := []cocoatest.MenuItem{
			{Title: "Minimize", Action: "performMiniaturize:", Key: "m", Modifiers: menuCommand},
			{Title: "Zoom", Action: "performZoom:"},
			separator,
			{Title: "Bring All to Front", Action: "arrangeInFront:"},
			separator,
			{Title: "Enter Full Screen", Action: "toggleFullScreen:", Key: "f", Modifiers: menuControl | menuCommand},
		}
		var ours []cocoatest.MenuItem
		for _, item := range menus.Window {
			t.Logf("windows menu: %+v", item)
			if addedByAppKit(item) {
				continue
			}
			if item.Separator || slices.ContainsFunc(wantWindow, func(wanted cocoatest.MenuItem) bool {
				return wanted.Action == item.Action
			}) {
				ours = append(ours, item)
			}
		}
		if len(ours) < len(wantWindow) || !slices.Equal(ours[:len(wantWindow)], wantWindow) {
			t.Errorf("the windows menu begins\n%+v\nwant\n%+v", ours, wantWindow)
		}
		if menus.Top != 2 || !menus.IsWindowsMenu || menus.ServicesItem != "Services" {
			t.Errorf("bar of %d, windows menu told: %v, services menu under %q",
				menus.Top, menus.IsWindowsMenu, menus.ServicesItem)
		}
		// What takes a key chord from the host: Ebitengine's five, and no other.
		var chords []string
		for _, item := range slices.Concat(menus.App, menus.Window) {
			if item.Key != "" && !addedByAppKit(item) {
				chords = append(chords, item.Action)
			}
		}
		want := []string{"hide:", "hideOtherApplications:", "terminate:", "performMiniaturize:", "toggleFullScreen:"}
		if !slices.Equal(chords, want) {
			t.Errorf("the items with a key equivalent send %v, want %v", chords, want)
		}
	})
}

// ownMenuVariable has the test below run in the process it starts.
const ownMenuVariable = "UITOOLKIT_TEST_OWN_MENU"

// An application is set up once a process, so a program with a menu of its own
// is tried in a process of its own: this test run again.
func TestAProgramsOwnMenuIsLeftAlone(t *testing.T) {
	if os.Getenv(ownMenuVariable) == "" {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAProgramsOwnMenuIsLeftAlone$", "-test.v")
		child.Env = append(os.Environ(), ownMenuVariable+"=1")
		output, err := child.CombinedOutput()
		if err != nil {
			t.Errorf("the process with a menu of its own: %v\n%s", err, output)
		}
		return
	}
	withWindow(t, func(window liveWindow) {
		cocoatest.SetOwnMenu("The program's")

		menus := shownMenus(window)

		if menus.Top != 1 || len(menus.App) != 0 || menus.ServicesItem != "" || menus.IsWindowsMenu {
			t.Errorf("the menu bar of the program became %+v", menus)
		}
	})
}
