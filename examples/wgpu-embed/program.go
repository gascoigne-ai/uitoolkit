package main

import (
	"image/color"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// The size of the view, in pixels.
const viewWidth, viewHeight = 320, 240

// uiWidth is the width of the UI, which is shown twice side by side in the view.
const uiWidth = viewWidth / 2

// drawEvery is how often the program has something new to draw: it draws the
// first frame and every tenth one after it, so that the frames between show
// what a frame that does not draw leaves.
const drawEvery = 10

// panelColor is translucent, premultiplied, so what lies under the panel shows
// through.
var panelColor = color.RGBA{36, 40, 60, 170}

// program is the toolkit's program, the render.Host that any renderer runs.
type program struct {
	ctx *core.Ctx
	// frame is the number of the frame Draw paints.
	frame int
}

var _ render.Host = (*program)(nil)

// Layout implements render.Host.
func (program *program) Layout(width, height int, _ float64) (int, int) { return width, height }

// Update implements render.Host.
func (program *program) Update() error { return nil }

// Cursor implements render.Host.
func (program *program) Cursor() render.Cursor { return render.CursorDefault }

// Draw implements render.Host. It paints the whole UI when it has something new,
// and reports false, painting nothing, when it has not: the renderer then keeps
// the UI it has.
func (program *program) Draw(screen render.Canvas) bool {
	if program.frame%drawEvery != 0 {
		return false
	}
	// No background of its own, so what the program drew shows around the
	// panel.
	root := view.Col(view.Pad(20),
		view.Col(view.Bg(core.Panel), view.W(120), view.H(120), view.Pad(12), view.Gap(8),
			view.Text("Over a triangle"),
			widget.Button("A button", view.W(100)),
		),
	)
	width, height := screen.Bounds().Dx(), screen.Bounds().Dy()
	view.Layout(program.ctx, root, width, height)
	view.Draw(program.ctx, root, screen)
	return true
}
