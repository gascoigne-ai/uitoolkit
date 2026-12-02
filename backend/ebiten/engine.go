package ebitenrender

import (
	"image"

	"github.com/gascoigne-ai/uitoolkit/window"
	"github.com/hajimehoshi/ebiten/v2"
)

// noLimit is how Ebitengine says a window size has no limit.
const noLimit = -1

// windowSettings is what Window hands to Ebitengine before it runs: one value
// per global setter, so a test reads them from a fake engine.
type windowSettings struct {
	title               string
	width, height       int
	minWidth, minHeight int
	maxWidth, maxHeight int
	resizing            ebiten.WindowResizingModeType
	fullscreen          bool
	icon                []image.Image
}

// settingsOf maps a config to the Ebitengine settings. Resizing is always set
// explicitly: Ebitengine's global would otherwise keep what an earlier window
// left. The maximum is never limited.
func settingsOf(config window.Config) windowSettings {
	width, height := config.Size()
	minWidth, minHeight := config.MinSize()
	settings := windowSettings{
		title:      config.Title(),
		width:      width,
		height:     height,
		minWidth:   minWidth,
		minHeight:  minHeight,
		maxWidth:   noLimit,
		maxHeight:  noLimit,
		resizing:   ebiten.WindowResizingModeDisabled,
		fullscreen: config.Fullscreen(),
		icon:       config.Icon(),
	}
	if minWidth == 0 {
		settings.minWidth = noLimit
	}
	if minHeight == 0 {
		settings.minHeight = noLimit
	}
	if config.Resizable() {
		settings.resizing = ebiten.WindowResizingModeEnabled
	}
	return settings
}

// engine is the port to Ebitengine's process-wide window state and run loop.
// It exists so tests check what Window asks of Ebitengine without a loop.
type engine interface {
	apply(settings windowSettings)
	run(game ebiten.Game) error
}

// ebitenGlobals is the engine that calls Ebitengine's global functions.
type ebitenGlobals struct{}

func (ebitenGlobals) apply(settings windowSettings) {
	ebiten.SetWindowTitle(settings.title)
	ebiten.SetWindowSize(settings.width, settings.height)
	ebiten.SetWindowSizeLimits(settings.minWidth, settings.minHeight, settings.maxWidth, settings.maxHeight)
	ebiten.SetWindowResizingMode(settings.resizing)
	ebiten.SetFullscreen(settings.fullscreen)
	if len(settings.icon) > 0 {
		ebiten.SetWindowIcon(settings.icon)
	}
	ebiten.SetScreenClearedEveryFrame(false)
}

func (ebitenGlobals) run(game ebiten.Game) error { return ebiten.RunGame(game) }
