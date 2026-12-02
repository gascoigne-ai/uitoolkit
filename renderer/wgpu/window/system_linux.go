//go:build linux && (amd64 || arm64)

package wgpuwindow

import (
	"image"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

// systemName is the window system, for what Check says it lacks.
const systemName = x11Name

// openSystem opens an X11 window and the surface of wgpu-native over it.
func openSystem(asked settings) (*Window, error) {
	conn, err := x11.Connect()
	if err != nil {
		return nil, err
	}
	// Read once: a change of Xft.dpi takes a new window.
	scale := scaleOfResources(conn.Resources())
	pixels, minimum, err := physicalSizes(asked.config, scale)
	if err != nil {
		conn.Close()
		return nil, err
	}
	config := asked.config
	if err := conn.Create(x11Spec(config, pixels, minimum)); err != nil {
		conn.Close()
		return nil, err
	}
	display, id := conn.Handles()
	surface, err := openSurface(asked, webgpu.InstanceBackendVulkan, webgpu.XlibWindow{Display: display, Window: id})
	if err != nil {
		conn.Close()
		return nil, err
	}
	deleteWindow, protocols := conn.Atoms()
	system := &x11Platform{
		conn:       conn,
		translator: x11Translator{deleteWindow: deleteWindow, protocols: protocols, scale: scale},
		woken:      make(chan struct{}, 1),
	}
	made := newWindow(system, surface, pixels, scale, time.Now)
	made.config = asked.config
	made.device = surface.renderer
	return made, nil
}

// x11Platform is the platform port over an X11 window.
type x11Platform struct {
	conn       *x11.Conn
	translator x11Translator
	// arrived is the scratch the events are read into.
	arrived []x11.Event
	// woken holds a wake that no poll has taken.
	woken chan struct{}
}

// poll implements platform. With nothing to report it sleeps until deadline, for
// at most idleSlice at a time, or until a wake: the connection is read again
// after each slice, so what arrives meanwhile is taken within one. A poll may
// then return with nothing.
//
// The pointer is asked for each time rather than taken from motion events, as
// Ebitengine does: it is then known outside the window too.
func (system *x11Platform) poll(deadline time.Time, into []event) []event {
	system.arrived = system.conn.Events(system.arrived[:0])
	if wait := napTime(deadline, time.Now()); len(system.arrived) == 0 && wait > 0 {
		nap(system.woken, wait)
		system.arrived = system.conn.Events(system.arrived)
	}
	for _, happened := range system.arrived {
		into = system.translator.translate(into, happened)
	}
	if x, y, ok := system.conn.Pointer(); ok {
		into = append(into, pointerEvent{at: image.Pt(x, y)})
	}
	return into
}

func (system *x11Platform) wake() { signal(system.woken) }

func (system *x11Platform) show() { system.conn.Show() }

func (system *x11Platform) setCursor(cursor render.Cursor) {
	system.conn.SetCursor(cursorShape(cursor))
}

func (system *x11Platform) close() { system.conn.Close() }
