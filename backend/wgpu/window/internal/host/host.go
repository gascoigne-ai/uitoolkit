// Package host is the window of the wgpu renderer without its public face: the
// loop that opens a window, runs a render.Host in it and presents with
// wgpu-native, between the window system and the surface. wgpuwindow.Window
// forwards to it.
package host

import (
	"fmt"
	"image"
	"sync/atomic"
	"time"

	wgpurender "github.com/gascoigne-ai/uitoolkit/backend/wgpu"
	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgpu"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// Settings are what Open is asked for.
type Settings struct {
	// Config is what the application asked for through the neutral window
	// package.
	Config window.Config
	// LibraryPath is the wgpu-native to load; empty means the platform's name of
	// it, or the pinned release that Resolve finds.
	LibraryPath string
	// NoDownload keeps Open from downloading wgpu-native.
	NoDownload bool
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

// Open makes a window that Run shows, in the window system of the platform. It
// checks the config first, and wraps what the system fails with in the prefix
// "wgpu window: ".
func Open(asked Settings) (*Loop, error) {
	return newWith(openSystem, systemName, asked)
}

// newWith is Open over an opener and the name of its window system, so that a
// test sees what reaches the system without opening one, and checks every
// system on every host.
func newWith(open func(Settings) (*Loop, error), system string, asked Settings) (*Loop, error) {
	config := asked.Config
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

// Loop is a window a render.Host runs in, and the loop that runs it. It is used
// by one goroutine, the one that called Open, but for Wake.
type Loop struct {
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

func newWindow(system platform, surface presenter, pixels image.Point, scale float64, now func() time.Time) *Loop {
	return &Loop{
		config: window.NewConfig(), windowSystem: systemName,
		platform: system, presenter: surface, pixels: pixels, scale: scale, now: now, phase: phaseOpening,
		state: render.InputState{TPS: ticksPerSecond},
	}
}

// Device is the render.Device that draws into the window; see
// wgpuwindow.Window.Device.
func (window *Loop) Device() *wgpurender.Device { return window.device }

// Describe is what wgpu-native told of the adapter the window draws with, and the
// version of wgpu-native.
func (window *Loop) Describe() (webgpu.AdapterInfo, string) {
	return window.presenter.describe()
}

// Graphics is the graphics side of the running window, but for Library, which
// the facade names from the adapter it converts.
func (window *Loop) Graphics() render.Graphics {
	_, version := window.presenter.describe()
	return render.Graphics{
		Renderer: "wgpu", RendererVersion: version,
		Vsync: true, FPS: window.rate(), TPS: ticksPerSecond,
		DeviceScale: window.scale, WindowW: window.logical(window.pixels.X), WindowH: window.logical(window.pixels.Y),
	}
}

// rate is the frames a second of the last second that had frames, and 0 once a
// whole second has passed with none: a window that shows nothing new is idle
// however often it presents.
func (window *Loop) rate() float64 {
	if window.framesLast.IsZero() || window.now().Sub(window.framesLast) >= framesWindow {
		return 0
	}
	return window.framesPerSecond
}
