//go:build linux && (amd64 || arm64)

package wgpuwindow

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// lossVariable names the case a process started by the test below runs.
const lossVariable = "UITOOLKIT_TEST_LOSS"

// A lost connection ended the process with SIGSEGV when xcb noticed the loss
// before Xlib did, as when the threads of Mesa's presentation, which speak xcb on
// the window's connection, read its end first. Xlib then cannot take the socket
// back to make a request: it calls the exit handler, which returns, finds no room
// for the request ("Xlib: request 94 length 32 would exceed buffer size") and
// writes through NULL. The guard on the loss cannot help, as Xlib learns of it
// inside the very call.
//
// The order is forced here by asking for the capabilities of the surface, as the
// window does ahead of every configure, which is a round trip of xcb's. A crash
// ends a process, so each case runs in one of its own.
func TestALossXcbNoticesFirstDoesNotCrash(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		// waiting leaves events in Xlib's queue, from which it answers without
		// reading the connection.
		waiting bool
		first   func(liveWindow)
	}{
		{"a new cursor", nil, false, newCursor},
		// XCURSOR_CORE has libXcursor leave the cursor to Xlib: the request
		// is then CreateGlyphCursor.
		{"a new cursor of the core font", []string{"XCURSOR_CORE=1"}, false, newCursor},
		{"a new cursor with events waiting", []string{"XCURSOR_CORE=1"}, true, newCursor},
		// Made before, so it is only defined on the window: XDefineCursor.
		{"a cursor made before", nil, false, func(window liveWindow) { window.platform.setCursor(render.CursorResizeH) }},
		// The calls below pass without a guard of their own: this Xlib looks at
		// what its allocator gives them before it writes there.
		{"the pointer", nil, false, func(window liveWindow) { window.platform.(*x11Platform).conn.Pointer() }},
		{"the pointer with events waiting", nil, true, func(window liveWindow) { window.platform.(*x11Platform).conn.Pointer() }},
		{"the events waiting", nil, true, func(window liveWindow) { pollFor(window.platform, 0, nil) }},
		{"close", nil, false, func(window liveWindow) { window.Close() }},
		{"close with events waiting", nil, true, func(window liveWindow) { window.Close() }},
	}
	if wanted := os.Getenv(lossVariable); wanted != "" {
		for _, one := range tests {
			if one.name == wanted {
				loseTheConnectionToXcbFirst(t, one.waiting, one.first)
				return
			}
		}
		t.Fatalf("no case %q", wanted)
	}
	// The lines of the output of a crash that say what it was.
	telling := regexp.MustCompile(`^Xlib:|^SIGSEGV|^PC=|conn_linux\.go:|_test\.go:\d+:`)
	for _, one := range tests {
		t.Run(one.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestALossXcbNoticesFirstDoesNotCrash$", "-test.v")
			child.Env = append(append(os.Environ(), lossVariable+"="+one.name), one.env...)

			output, err := child.CombinedOutput()

			if err == nil {
				if strings.Contains(string(output), "--- SKIP") {
					t.Skip("no window in the process of the case")
				}
				return
			}
			var lines []string
			for _, line := range strings.Split(string(output), "\n") {
				if telling.MatchString(strings.TrimSpace(line)) {
					lines = append(lines, strings.TrimSpace(line))
				}
			}
			t.Errorf("the process ended with %v:\n%s", err, strings.Join(lines[:min(len(lines), 8)], "\n"))
		})
	}
}

func newCursor(window liveWindow) { window.platform.setCursor(render.CursorResizeV) }

func loseTheConnectionToXcbFirst(t *testing.T, waiting bool, first func(liveWindow)) {
	window := openLive(t)
	native := window.presenter.(*nativeSurface)
	window.platform.show()
	window.wait("the window is on screen", func(happened []event) bool {
		return slices.Contains(happened, event(phaseEvent{kind: eventMapped}))
	})
	// A first cursor, as a run has set before: it loads the cursor font.
	window.platform.setCursor(render.CursorResizeH)
	conn := window.platform.(*x11Platform).conn
	conn.Pointer()
	if waiting {
		window.server.Focus(window.id)
		window.server.Resize(window.id, 400, 300)
		time.Sleep(200 * time.Millisecond)
		// The round trip reads the events into Xlib's queue.
		conn.Pointer()
	}
	window.server.Kill(window.id)
	capabilities, err := native.library.SurfaceCapabilities(native.surface, native.adapter)
	if err == nil && len(capabilities.Formats) != 0 {
		t.Fatalf("the surface of a killed connection lists %d formats: the query did not see the loss",
			len(capabilities.Formats))
	}

	first(window)

	// The window knows the connection is gone, so it asks nothing more of it:
	// the pointer is unknown. Close then ends well.
	if window.use != useClosed {
		if x, y, ok := conn.Pointer(); ok {
			t.Errorf("the pointer of a lost connection is at %d, %d", x, y)
		}
		window.Close()
	}
}
