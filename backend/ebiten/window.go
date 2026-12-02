package ebitenrender

import (
	"errors"
	"runtime"
	"time"

	"github.com/gascoigne-ai/uitoolkit/backend/ebiten/internal/loop"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// Option sets a setting of a Window that only this renderer has. It holds no
// Ebitengine type. There are none yet.
type Option func(*Window)

// phase is where a Window is in its life: Run and Close move it along the
// table in Window.
type phase uint8

const (
	phaseNew     phase = iota // made, not run
	phaseRunning              // Run is running
	phaseClosing              // Close was called while Run runs; the next Update ends it
	phaseRan                  // Run has ended
	phaseClosed               // Close was called before Run
)

// featuresByOS holds the window features Ebitengine honors on each GOOS. A
// GOOS missing here honors none. macOS windows have no icon of their own.
var featuresByOS = map[string][]window.Feature{
	"linux":   desktopFeatures,
	"freebsd": desktopFeatures,
	"netbsd":  desktopFeatures,
	"openbsd": desktopFeatures,
	"windows": desktopFeatures,
	"darwin":  {window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen},
}

var desktopFeatures = []window.Feature{
	window.FeatureResizable, window.FeatureMinSize, window.FeatureFullscreen, window.FeatureIcon,
}

// Window is the Ebitengine window, a window.Runner. Ebitengine keeps one
// window per process, so make one Window and call Run once, on the main
// goroutine.
//
// Phases: Run from new checks the config and runs; Run in any other phase is
// an error. Close from new closes, so Run fails; while Run runs it ends Run
// with nil at the next Update (Ebitengine's Termination); otherwise it does
// nothing. When Run ends the phase is ran.
type Window struct {
	config window.Config
	engine engine
	goos   string
	phase  phase
	// drawn counts the frames the host drew, for ReadGraphics.
	drawn loop.Meter
}

var _ window.Runner = (*Window)(nil)

// NewWindow makes a window for config. It calls nothing of Ebitengine and
// reports no error: Run checks config first.
func NewWindow(config window.Config, opts ...Option) *Window {
	win := &Window{config: config, engine: ebitenGlobals{}, goos: runtime.GOOS}
	for _, opt := range opts {
		opt(win)
	}
	return win
}

// Run shows the window and runs host in it until the host returns an error
// (Run returns it) or the window closes or Close is called (Run returns nil).
// It draws with its own device and turns off Ebitengine's clearing of the
// screen before each frame, so a frame the host does not draw keeps the
// previous one. It runs once.
//
// Before it opens anything it calls Config.Check against featuresByOS and
// returns a *window.UnsupportedError for an asked feature the system lacks
// (Icon on macOS). Check cannot see a desktop that ignores the icon, such as
// GNOME: there the window opens without it.
//
// A program with its own ebiten.Game uses Device.NewCanvas instead.
func (win *Window) Run(host render.Host) error {
	switch win.phase {
	case phaseNew:
	case phaseClosed:
		return errors.New("ebitenrender: Run on a closed window")
	default:
		return errors.New("ebitenrender: a window runs once")
	}
	if err := win.config.Check("the Ebitengine renderer on "+win.goos, featuresByOS[win.goos]...); err != nil {
		return err
	}
	win.phase = phaseRunning
	win.engine.apply(settingsOf(win.config))
	err := win.engine.run(newGame(win, host))
	win.phase = phaseRan
	return err
}

// ReadGraphics is ReadGraphics with the frame rate of this window: the frames
// its host drew, not the ones Ebitengine ran, which are one at every refresh.
// Call it only while Run runs, from the goroutine of the host.
func (win *Window) ReadGraphics() render.Graphics {
	graphics := ReadGraphics()
	graphics.FPS = win.drawn.Rate(time.Now())
	return graphics
}

// Close ends Run with nil, or makes a later Run fail when called before it.
// It is safe to call twice and after Run.
func (win *Window) Close() {
	switch win.phase {
	case phaseNew:
		win.phase = phaseClosed
	case phaseRunning:
		win.phase = phaseClosing
	}
}
