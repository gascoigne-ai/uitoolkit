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

// app is the render.Host of the window.
type app struct {
	ctx     *core.Ctx
	sampler core.Sampler
	read    func() render.InputState
	// width and height are the view in logical pixels, as the last Layout found it.
	width, height int
	scaleErr      error
	name          widget.TextField
	clicks        int
}

var _ render.Host = (*app)(nil)

func newApp(device render.Device, read func() render.InputState, repeat core.Repeat) (*app, error) {
	ctx, err := core.NewCtx(theming.Dark(), device)
	if err != nil {
		return nil, fmt.Errorf("set up the toolkit: %w", err)
	}
	name := widget.NewTextField("")
	name.Focused = true
	return &app{ctx: ctx, read: read, sampler: core.Sampler{Repeat: repeat}, name: name}, nil
}

// Layout implements render.Host: the window gives its logical size, the canvas
// is the window in device pixels and the view works in logical pixels. A
// failed scale ends the next Update.
func (a *app) Layout(width, height int, scale float64) (int, int) {
	if err := a.ctx.SetScale(scale); err != nil {
		a.scaleErr = fmt.Errorf("set scale %v: %w", scale, err)
	}
	a.width, a.height = width, height
	return int(math.Ceil(float64(width) * scale)), int(math.Ceil(float64(height) * scale))
}

// Update implements render.Host: one tick of input.
func (a *app) Update() error {
	if a.scaleErr != nil {
		return a.scaleErr
	}
	ctx := a.ctx
	ctx.Tick++
	ctx.In = a.sampler.Sample(a.read(), ctx.Feel()).Scaled(ctx.Scale)
	ctx.Cursor = core.CursorDefault
	root := a.view()
	view.Layout(ctx, root, a.width, a.height)
	view.Update(ctx, root)
	return nil
}

// Draw implements render.Host. It always draws, which keeps the caret blinking.
func (a *app) Draw(screen render.Canvas) bool {
	root := a.view()
	view.Layout(a.ctx, root, a.width, a.height)
	view.Draw(a.ctx, root, screen)
	return true
}

// Cursor implements render.Host.
func (a *app) Cursor() render.Cursor { return a.ctx.Cursor }

// view has no icons on purpose: they make offscreens in core.Ctx, which cannot
// be released before the window releases its device.
func (a *app) view() view.Node {
	return view.Col(view.Bg(core.Bg), view.PadOf(core.GutterOf), view.GapOf(core.LooseGapOf),
		view.Text("Drawn by wgpu, without cgo"),
		widget.FormRow("Name", 80, widget.Field(&a.name, view.Grow(1), view.Bg(core.Sunken), widget.Placeholder("Your name"))),
		view.Row(view.HOf(core.RowOf), view.GapOf(core.TightGapOf),
			widget.Button("Count", view.HOf(core.RowOf), view.OnClick(func() { a.clicks++ })),
			view.Text(fmt.Sprintf("Clicked %d times", a.clicks))),
	)
}
