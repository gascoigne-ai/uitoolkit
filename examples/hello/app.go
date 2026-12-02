package main

import (
	"fmt"
	"math"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/theming"
	"github.com/gascoigne-ai/uitoolkit/view"
	"github.com/gascoigne-ai/uitoolkit/widget"
)

// app is the render.Host: all state lives here because the view is rebuilt
// every frame.
type app struct {
	ctx           *core.Ctx
	sampler       core.Sampler
	read          func() render.InputState
	width, height int // the view in logical pixels
	name          widget.TextField
	clicks        int
}

var _ render.Host = (*app)(nil)

func newApp(device render.Device, read func() render.InputState) (*app, error) {
	ctx, err := core.NewCtx(theming.Dark(), device)
	if err != nil {
		return nil, fmt.Errorf("set up the toolkit: %w", err)
	}
	name := widget.NewTextField("")
	name.Focused = true
	return &app{ctx: ctx, read: read, name: name}, nil
}

// Layout gives the window in logical pixels and returns the canvas in device pixels.
func (a *app) Layout(width, height int, scale float64) (int, int) {
	_ = a.ctx.SetScale(scale) // fails only when a font is missing; the built-in fonts are loaded
	a.width, a.height = width, height
	return int(math.Ceil(float64(width) * scale)), int(math.Ceil(float64(height) * scale))
}

// Update is one tick of input, then layout and widget updates.
func (a *app) Update() error {
	a.ctx.Tick++
	a.ctx.In = a.sampler.Sample(a.read(), a.ctx.Feel()).Scaled(a.ctx.Scale)
	a.ctx.Cursor = core.CursorDefault
	root := a.view()
	view.Layout(a.ctx, root, a.width, a.height)
	view.Update(a.ctx, root)
	return nil
}

// Draw builds, lays out and paints the same tree.
func (a *app) Draw(screen render.Canvas) bool {
	root := a.view()
	view.Layout(a.ctx, root, a.width, a.height)
	view.Draw(a.ctx, root, screen)
	return true
}

// Cursor reports the cursor shape the widgets asked for.
func (a *app) Cursor() render.Cursor { return a.ctx.Cursor }

func (a *app) view() view.Node {
	return view.Col(view.Bg(core.Bg), view.PadOf(core.GutterOf), view.GapOf(core.LooseGapOf),
		widget.FormRow("Name", 80, widget.Field(&a.name, view.Grow(1), view.Bg(core.Sunken), widget.Placeholder("Your name"))),
		view.Row(view.HOf(core.RowOf), view.GapOf(core.TightGapOf),
			widget.Button("Count", view.HOf(core.RowOf), view.OnClick(func() { a.clicks++ })),
			view.Text(fmt.Sprintf("Clicked %d times", a.clicks))),
	)
}
