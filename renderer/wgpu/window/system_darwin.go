//go:build darwin && (amd64 || arm64)

package wgpuwindow

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/cocoa"
)

// AppKit is used from the main thread only. The main goroutine starts there, and
// this keeps it there.
func init() { runtime.LockOSThread() }

// systemName is the window system, for what Check says it lacks.
const systemName = macOSName

// openSystem opens an AppKit window and the surface of wgpu-native over its
// layer.
func openSystem(asked settings) (made *Window, err error) {
	if !cocoa.OnMainThread() {
		return nil, errors.New("a window of macOS is made on the main thread: call New from the main goroutine")
	}
	cocoa.Pool(func() { made, err = openCocoa(asked) })
	return made, err
}

func openCocoa(asked settings) (*Window, error) {
	conn, err := cocoa.Open(cocoaSpec(asked.config))
	if err != nil {
		return nil, err
	}
	width, height, scale := conn.Size()
	system := &cocoaPlatform{conn: conn, woken: make(chan struct{}, 1)}
	// What the size of the window means, as for one it reports later.
	size := system.translator.translate(nil, cocoa.Resize{Width: width, Height: height, Scale: scale})[0].(resizeEvent)
	pixels := size.pixels
	if pixels.X > maxSide || pixels.Y > maxSide {
		conn.Close()
		return nil, fmt.Errorf("a size of %d by %d pixels at scale %v: each side is at most %d",
			pixels.X, pixels.Y, size.scale, maxSide)
	}
	surface, err := openSurface(asked, webgpu.InstanceBackendMetal, webgpu.MetalLayer{Layer: conn.Layer()})
	if err != nil {
		conn.Close()
		return nil, err
	}
	made := newWindow(system, surface, image.Pt(pixels.X, pixels.Y), size.scale, time.Now)
	made.config = asked.config
	made.device = surface.renderer
	return made, nil
}

// cocoaPlatform is the platform port over an AppKit window.
type cocoaPlatform struct {
	conn       *cocoa.Window
	translator cocoaTranslator
	// arrived is the scratch the events are read into.
	arrived []cocoa.Event
	// woken holds a wake that no poll has taken.
	woken chan struct{}
}

func (system *cocoaPlatform) translate(into []event, happened []cocoa.Event) []event {
	for _, one := range happened {
		into = system.translator.translate(into, one)
	}
	return into
}

// poll implements platform. Each poll ends the autorelease pool of the one
// before and starts the next, so what a turn of the loop leaves to a pool, as
// the drawables of the layer, goes with the turn.
func (system *cocoaPlatform) poll(deadline time.Time, into []event) []event {
	// AppKit waits for events for at most idleSlice, so a wake is taken within it.
	wait := napTime(deadline, time.Now())
	select {
	case <-system.woken:
		wait = 0
	default:
	}
	system.arrived = system.conn.Events(wait, system.arrived[:0])
	return system.translate(into, system.arrived)
}

// onLiveResize implements liveResizer: while the user drags an edge, AppKit
// runs a loop of its own inside the poll.
func (system *cocoaPlatform) onLiveResize(redraw func([]event)) {
	if redraw == nil {
		system.conn.OnLiveResize(nil)
		return
	}
	system.conn.OnLiveResize(func(happened []cocoa.Event) { redraw(system.translate(nil, happened)) })
}

// presented implements presentWatcher.
func (system *cocoaPlatform) presented() { system.conn.FramePresented() }

func (system *cocoaPlatform) wake() { signal(system.woken) }

func (system *cocoaPlatform) show() { system.conn.Show() }

func (system *cocoaPlatform) setCursor(cursor render.Cursor) {
	system.conn.SetCursor(cocoaCursor(cursor))
}

func (system *cocoaPlatform) close() { system.conn.Close() }
