package ebitenrender

import (
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is a render.Host as an ebiten.Game. A Close of its window ends the
// run at the end of an Update. screen is one canvas, pointed at
// the screen ebiten hands over in each frame.
type game struct {
	window *Window // nil when the game is not run by a Window
	host   render.Host
	screen *Canvas
}

var _ ebiten.Game = (*game)(nil)

// Layout implements ebiten.Game.
func (g *game) Layout(width, height int) (int, int) {
	return g.host.Layout(width, height, ebiten.Monitor().DeviceScaleFactor())
}

// Update implements ebiten.Game.
func (g *game) Update() error {
	if err := g.host.Update(); err != nil {
		return err
	}
	ebiten.SetCursorShape(cursorShapes[g.host.Cursor()])
	if g.window != nil && g.window.phase == phaseClosing {
		return ebiten.Termination
	}
	return nil
}

// Draw implements ebiten.Game. What the host reports is not needed: the screen
// is not cleared, so a frame it skips keeps the previous one.
func (g *game) Draw(screen *ebiten.Image) {
	g.screen.dst = screen
	g.host.Draw(g.screen)
}
