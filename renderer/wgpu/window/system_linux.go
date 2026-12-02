//go:build linux && (amd64 || arm64)

package wgpuwindow

import (
	"fmt"
	"image"
	"math"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11"
)

// openSystem opens an X11 window and the surface of wgpu-native over it.
func openSystem(asked settings) (*Window, error) {
	conn, err := x11.Connect()
	if err != nil {
		return nil, err
	}
	// Read once: a change of Xft.dpi takes a new window.
	scale := scaleOfResources(conn.Resources())
	physical := func(logical int) int { return max(int(math.Round(float64(logical)*scale)), 1) }
	pixels := image.Pt(physical(asked.width), physical(asked.height))
	if pixels.X > maxSide || pixels.Y > maxSide {
		conn.Close()
		return nil, fmt.Errorf("a size of %d by %d pixels at scale %v: each side is at most %d",
			pixels.X, pixels.Y, scale, maxSide)
	}
	if err := conn.Create(asked.title, pixels.X, pixels.Y, asked.resizable); err != nil {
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
	}
	made := newWindow(system, surface, pixels, scale, time.Now)
	made.device = surface.renderer
	return made, nil
}

// x11Platform is the platform port over an X11 window.
type x11Platform struct {
	conn       *x11.Conn
	translator x11Translator
	// arrived is the scratch the events are read into.
	arrived []x11.Event
}

// poll implements platform. With nothing to report it sleeps for wait, which is
// at most a tick, so what arrives meanwhile is no later than the tick that
// takes it in.
//
// The pointer is asked for each time rather than taken from motion events, as
// Ebitengine does: it is then known outside the window too.
func (system *x11Platform) poll(wait time.Duration, into []event) []event {
	system.arrived = system.conn.Events(system.arrived[:0])
	if len(system.arrived) == 0 && wait > 0 {
		time.Sleep(wait)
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

func (system *x11Platform) show() { system.conn.Show() }

func (system *x11Platform) setCursor(cursor render.Cursor) {
	system.conn.SetCursor(cursorShape(cursor))
}

func (system *x11Platform) close() { system.conn.Close() }
