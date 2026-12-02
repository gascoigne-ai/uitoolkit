package wgpuwindow

import (
	"fmt"
	"image"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	wgpurender "github.com/gascoigne-ai/uitoolkit/renderer/wgpu"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgpu"
)

// Option is a setting of New.
type Option func(*settings)

// settings are what New was asked for.
type settings struct {
	title string
	// width and height are in logical pixels.
	width, height int
	resizable     bool
	libraryPath   string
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

// The size of a window nobody gave one, and the longest side of a window, which
// is that of the textures of the renderer.
const (
	defaultWidth  = 640
	defaultHeight = 480
	maxSide       = 8192
)

// Title is the title of the window.
func Title(title string) Option {
	return func(settings *settings) { settings.title = title }
}

// Size is the size of the window in logical pixels, each side 1 to 8192, which
// times the device scale factor is its size in pixels. The default is 640 by
// 480.
func Size(width, height int) Option {
	return func(settings *settings) { settings.width, settings.height = width, height }
}

// Resizable lets the user change the size of the window.
func Resizable() Option {
	return func(settings *settings) { settings.resizable = true }
}

// LibraryPath is the wgpu-native to load; empty means the platform's name of it
// (libwgpu_native.so, on macOS libwgpu_native.dylib).
func LibraryPath(path string) Option {
	return func(settings *settings) { settings.libraryPath = path }
}

// New makes a window, which Run shows. The window and its Device are used by
// the goroutine that calls New, which on macOS is the main one.
func New(opts ...Option) (*Window, error) {
	asked := settings{width: defaultWidth, height: defaultHeight}
	for _, option := range opts {
		option(&asked)
	}
	if asked.width < 1 || asked.height < 1 || asked.width > maxSide || asked.height > maxSide {
		return nil, fmt.Errorf("wgpu window: a size of %d by %d: each side is 1 to %d", asked.width, asked.height, maxSide)
	}
	made, err := openSystem(asked)
	if err != nil {
		return nil, fmt.Errorf("wgpu window: %w", err)
	}
	return made, nil
}

// Window is a window a render.Host runs in. It is used by one goroutine, the one
// that called New.
type Window struct {
	platform  platform
	presenter presenter
	device    *wgpurender.Device
	now       func() time.Time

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
}

func newWindow(system platform, surface presenter, pixels image.Point, scale float64, now func() time.Time) *Window {
	return &Window{
		platform: system, presenter: surface, pixels: pixels, scale: scale, now: now, phase: phaseOpening,
		state: render.InputState{TPS: ticksPerSecond},
	}
}

// Device is the render.Device that draws into the window. It is there before
// Run, so the host can be made with it. Close releases it.
func (window *Window) Device() *wgpurender.Device { return window.device }
