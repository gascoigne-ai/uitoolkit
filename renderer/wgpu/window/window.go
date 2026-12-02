package wgpuwindow

import (
	"fmt"
	"image"
	"sync/atomic"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// Option is a setting of New.
type Option func(*settings)

// settings are what New was asked for.
type settings struct {
	// config is what the application asked for through the neutral window
	// package; New has checked it.
	config      window.Config
	libraryPath string
	noDownload  bool
	// captureUsage and capture are for tests: the usage asked for on top of
	// RenderAttachment where the surface takes it, and what is called with each
	// texture of the surface between the submit of its frame and the present.
	captureUsage webgpu.TextureUsage
	capture      func(webgpu.Texture, webgpu.TextureFormat, image.Point)
}

// use is what has been done with a Window: it runs once, and not after Close.
type use uint8

const (
	useNew use = iota
	useRunning
	// useClosing is a Run that Close was called in, which releases the window as
	// it returns.
	useClosing
	useRan
	useClosed
)

// maxSide is the longest side of a window, which is that of the textures of the
// renderer.
const maxSide = 8192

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
	return newWith(openSystem, systemName, config, opts...)
}

// newWith is New over an opener and the name of its window system, so that a
// test sees what reaches the system without opening one, and checks every
// system on every host.
func newWith(open func(settings) (*Window, error), system string, config window.Config, opts ...Option) (*Window, error) {
	asked := settings{config: config}
	for _, option := range opts {
		option(&asked)
	}
	if err := checkConfig(system, config); err != nil {
		return nil, err
	}
	width, height := config.Size()
	if width > maxSide || height > maxSide {
		return nil, fmt.Errorf("wgpu window: a size of %d by %d: each side is 1 to %d", width, height, maxSide)
	}
	made, err := open(asked)
	if err != nil {
		return nil, fmt.Errorf("wgpu window: %w", err)
	}
	return made, nil
}

var _ window.Runner = (*Window)(nil)

// Window is a window a render.Host runs in. It is used by one goroutine, the one
// that called New.
type Window struct {
	// config is what the window was asked for; Run checks it again.
	config window.Config
	// windowSystem is the name Check says the system by, for the second check in
	// Run; a test sets another.
	windowSystem string
	platform     platform
	presenter    presenter
	device       *wgpurender.Device
	now          func() time.Time

	inputs inputs
	// state is the input of the last tick.
	state   render.InputState
	use     use
	phase   phase
	failure error
	pacer   pacer
	// lastCursor is the cursor last set; before the first change the window has
	// the one of its parent.
	lastCursor render.Cursor
	// pixels is the size of the window, at least 1 a side, and scale the device
	// scale factor.
	pixels image.Point
	scale  float64
	// configured is the size the surface was last configured to, zero before the
	// first time, so a reconfigure is owed when it differs from pixels.
	configured image.Point
	events     []event
	// inTurn is set while turn runs.
	inTurn bool
	// owed is set when something happened that a Scheduler host must draw: an
	// event, a wake, or a frame the surface did not take. A presented turn clears
	// it.
	owed bool
	// scheduler is the host while Run runs, when it is a render.Scheduler. mustDraw
	// is set by what the window system did to the window, and by a frame the
	// surface did not take: such a frame is drawn whatever the host wants.
	scheduler render.Scheduler
	mustDraw  bool
	// asked is what a Scheduler host last said it wants: kept for the sleep it
	// started, and asked again after each turn.
	asked time.Time
	// woken is set by Wake, from any goroutine, and taken by the loop; waking is
	// set while Run runs, so that a Wake after it does nothing.
	woken, waking atomic.Bool
	// framesStart, framesCount and framesPerSecond measure the frames the host drew: each
	// second of the window's clock the count of the second just passed becomes
	// the rate.
	framesStart     time.Time
	framesCount     int
	framesPerSecond float64
	// framesLast is when the host last drew a frame.
	framesLast time.Time
}

func newWindow(system platform, surface presenter, pixels image.Point, scale float64, now func() time.Time) *Window {
	return &Window{
		config: window.NewConfig(), windowSystem: systemName,
		platform: system, presenter: surface, pixels: pixels, scale: scale, now: now, phase: phaseOpening,
		state: render.InputState{TPS: ticksPerSecond},
	}
}

// Device is the render.Device that draws into the window. It is there before
// Run, so the host can be made with it. Close releases it.
func (window *Window) Device() *wgpurender.Device { return window.device }

// Adapter is the GPU the window draws with.
func (window *Window) Adapter() Adapter {
	adapter, _ := window.presenter.describe()
	return adapter
}

// ReadGraphics is the graphics side of the running window, the source for
// systeminfo.Info.Graphics. Call it from the goroutine that runs the window,
// as from the host's Update. The renderer is "wgpu", its version that of
// wgpu-native and the library the graphics API of the adapter. Vsync is on:
// the surface presents at the screen's pace. The monitor and the image memory
// are not known and stay empty.
func (window *Window) ReadGraphics() render.Graphics {
	adapter, version := window.presenter.describe()
	return render.Graphics{
		Renderer: "wgpu", RendererVersion: version, Library: adapter.Backend.String(),
		Vsync: true, FPS: window.rate(), TPS: ticksPerSecond,
		DeviceScale: window.scale, WindowW: window.logical(window.pixels.X), WindowH: window.logical(window.pixels.Y),
	}
}

// rate is the frames a second of the last second that had frames, and 0 once a
// whole second has passed with none: a window that shows nothing new is idle
// however often it presents.
func (window *Window) rate() float64 {
	if window.framesLast.IsZero() || window.now().Sub(window.framesLast) >= framesWindow {
		return 0
	}
	return window.framesPerSecond
}
