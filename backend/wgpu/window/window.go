package wgpuwindow

import (
	wgpurender "github.com/gascoigne-ai/uitoolkit/backend/wgpu"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/window/internal/host"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// Option is a setting of New.
type Option func(*settings)

// settings are what New was asked for besides the config.
type settings struct {
	libraryPath string
	noDownload  bool
}

// LibraryPath is the wgpu-native to load; empty means the platform's name of it
// (libwgpu_native.so, on macOS libwgpu_native.dylib).
func LibraryPath(path string) Option {
	return func(settings *settings) { settings.libraryPath = path }
}

// NoDownload keeps New from downloading wgpu-native: the library comes from
// LibraryPath, UITOOLKIT_WGPU_LIB, the copy installed earlier or, failing those,
// the platform's search path. UITOOLKIT_WGPU_NO_DOWNLOAD=1 does the same without
// code.
func NoDownload() Option {
	return func(settings *settings) { settings.noDownload = true }
}

// New makes a window, which Run shows. The window and its Device are used by
// the goroutine that calls New, which on macOS is the main one.
//
// config.Check runs here, before anything opens, and again in Run: a config the
// wgpu renderer cannot honor is refused with the *window.UnsupportedError of
// Check, unwrapped, and a size past 8192 a side with a plain error. Resizable,
// MinSize and Fullscreen are honored, and Icon on X11 (_NET_WM_ICON, set before
// the window is mapped); Icon is refused on macOS for good. An icon X cannot
// hold (a nil image, a side outside 1 to 1024, too many pixels in all) is a
// plain error, after the connection opens and before the window is made. A
// Fullscreen window is asked of the window manager on X11 before it is mapped,
// and on macOS entered after its first presented frame; where no window
// manager runs, X11 opens it at Size.
// The options left are LibraryPath and the capture of the tests.
func New(config window.Config, opts ...Option) (*Window, error) {
	loop, err := host.Open(hostSettings(config, opts))
	if err != nil {
		return nil, err
	}
	return &Window{loop: loop}, nil
}

// hostSettings are what New asks the host for: the options fold into the
// settings in order, so a later one wins.
func hostSettings(config window.Config, opts []Option) host.Settings {
	var asked settings
	for _, option := range opts {
		option(&asked)
	}
	return host.Settings{Config: config, LibraryPath: asked.libraryPath, NoDownload: asked.noDownload}
}

var _ window.Runner = (*Window)(nil)

// Window is a window a render.Host runs in. It is used by one goroutine, the one
// that called New.
type Window struct{ loop *host.Loop }

// Device is the render.Device that draws into the window. It is there before
// Run, so the host can be made with it. Close releases it.
func (window *Window) Device() *wgpurender.Device { return window.loop.Device() }

// Adapter is the GPU the window draws with.
func (window *Window) Adapter() Adapter {
	info, _ := window.loop.Describe()
	return adapterOf(info)
}

// ReadGraphics is the graphics side of the running window, the source for
// systeminfo.Info.Graphics. Call it from the goroutine that runs the window,
// as from the host's Update. The renderer is "wgpu", its version that of
// wgpu-native and the library the graphics API of the adapter. Vsync is on:
// the surface presents at the screen's pace. The monitor and the image memory
// are not known and stay empty.
func (window *Window) ReadGraphics() render.Graphics {
	info, _ := window.loop.Describe()
	return graphicsOf(window.loop.Graphics(), info)
}

// graphicsOf is graphics with the library named by the API of the adapter.
func graphicsOf(graphics render.Graphics, info webgpu.AdapterInfo) render.Graphics {
	graphics.Library = adapterOf(info).Backend.String()
	return graphics
}

// ReadInput is what the devices did up to the tick Host.Update is being called
// for. Call it from Update. The slices are the caller's.
func (window *Window) ReadInput() render.InputState { return window.loop.ReadInput() }

// Run shows the window and runs host in it until the window is asked to close,
// and returns nil, or until host, the window or its surface fails. It runs once.
//
// Each turn of the loop takes in what the window system reports, calls
// host.Layout with the size in logical pixels, calls host.Update and
// host.Cursor for each tick that is owed, sixty a second, and, while the window
// is on screen, draws a frame with host.Draw. The presentation waits for the
// screen (vsync), which paces the loop; a turn that presents nothing waits for
// the next tick. A frame that Draw reports nothing new for is presented too,
// with the UI of the last one.
func (window *Window) Run(host render.Host) error { return window.loop.Run(host) }

// Wake implements render.Waker: the loop of the window runs a turn, though no
// event came. Calls made before the loop takes the wake coalesce into one wake
// of the window system. After Run has returned it does nothing.
func (window *Window) Wake() { window.loop.Wake() }

// Close releases the device, the surface, the window and what New opened.
// Release the offscreens of the Device first. A second call does nothing.
//
// Called inside Run, as by a host that quits, it releases nothing yet: the turn
// is using it all. It ends Run as a request to close does: the host's Update is
// not called again, nor Draw unless the call came from it, and Run releases
// everything as it returns nil. A host releases its offscreens before it calls
// Close.
func (window *Window) Close() { window.loop.Close() }
