package view

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// focusFlag is the state of a focusable test element.
type focusFlag struct{ on bool }

func (f *focusFlag) HasFocus() bool   { return f.on }
func (f *focusFlag) SetFocus(on bool) { f.on = on }

type focusLeaf struct {
	Base
	state *focusFlag
}

func (l focusLeaf) FocusTarget() Focuser { return l.state }
func (focusLeaf) KeepsTab() bool         { return false }

// A disabled element runs no handler, and neither does anything inside it.
func TestDisabledElementIsInert(t *testing.T) {
	fired := 0
	run := func() { fired++ }
	child := box(W(20), H(20), OnClick(run), OnDoubleClick(run), OnMiddleClick(run), OnDragOver(run), OnRightClick(func(int, int) { run() }))
	tests := []struct {
		name string
		root *El
	}{
		{"itself", Row(box(W(20), H(20), Disabled(), OnClick(run), OnMiddleClick(run)))},
		{"inside a disabled parent", Row(Disabled(), child)},
	}
	ctx := testCtx(t)
	for _, test := range tests {
		Layout(ctx, test.root, 100, 20)
		ctx.In = core.Input{X: 5, Y: 5, Click: true, Clicks: 2, Held: true, MiddleClick: true, RightClick: true}
		Update(ctx, test.root)
		if fired != 0 {
			t.Errorf("%s: %d handlers ran, want none", test.name, fired)
		}
	}
}

// Tab skips what is disabled, and a focused element loses the keyboard when
// it is disabled.
func TestDisabledElementTakesNoFocus(t *testing.T) {
	ctx := testCtx(t)
	first, second := &focusFlag{}, &focusFlag{}
	build := func(off bool) *El {
		return Row(Custom(focusLeaf{state: first}, When(off, Disabled()), W(20)), Custom(focusLeaf{state: second}, W(20)))
	}
	root := build(true)
	Layout(ctx, root, 100, 20)
	ctx.In = core.Input{Tab: true}
	Update(ctx, root)
	if first.on || !second.on {
		t.Errorf("Tab focused first=%v second=%v, want only the enabled second", first.on, second.on)
	}

	second.on, first.on = false, true
	for _, off := range []bool{false, true} {
		root = build(off)
		Layout(ctx, root, 100, 20)
		ctx.In = core.Input{}
		Update(ctx, root)
	}
	if first.on || ctx.FocusOwner != nil {
		t.Errorf("the disabled element kept the keyboard: on=%v owner=%v", first.on, ctx.FocusOwner)
	}
}

// A disabled control is filled with Track and outlined in BorderStrong, its
// text is Faint, and the pointer does not light it. Its tooltip still shows,
// since it can say why.
func TestDisabledControlLooksInactive(t *testing.T) {
	ctx := testCtx(t)
	root := Row(Row(Disabled(), Control("primary"), Bg(core.Accent), Lighten(), HoverBg(core.Hover), Tooltip("why"), W(60), H(20),
		Text("Send", Color(core.AccentText))))
	Layout(ctx, root, 100, 20)
	ctx.In = core.Input{X: 5, Y: 5}
	canvas := rendertest.NewCanvas(100, 20)
	Draw(ctx, root, canvas)

	track, faint, edge := ctx.Color(core.Track), ctx.Color(core.Faint), ctx.Color(core.BorderStrong)
	var fills, outlines, texts int
	for _, op := range canvas.Ops() {
		switch drawn := op.(type) {
		case rendertest.FillRoundRect:
			fills++
			if drawn.Top != track || drawn.Bottom != track {
				t.Errorf("fill %v to %v, want track %v", drawn.Top, drawn.Bottom, track)
			}
		case rendertest.StrokeRoundRect:
			outlines++
			if drawn.Color != edge {
				t.Errorf("outline %v, want border-strong %v", drawn.Color, edge)
			}
		case rendertest.DrawText:
			texts++
			if drawn.Color.R > faint.R || drawn.Face == (render.Face{}) {
				t.Errorf("text drawn in %v, want faint %v", drawn.Color, faint)
			}
		}
	}
	if fills != 1 || outlines != 1 || texts == 0 {
		t.Errorf("%d fills, %d outlines, %d texts, want 1, 1 and some", fills, outlines, texts)
	}
	if ctx.TipText != "why" {
		t.Errorf("tooltip %q, want it kept", ctx.TipText)
	}
}

// Components read the flag to draw their own disabled look.
func TestIsDisabledIsInheritedAfterLayout(t *testing.T) {
	child := box()
	Layout(testCtx(t), Row(Disabled(), child), 10, 10)
	if !child.IsDisabled() {
		t.Error("a child of a disabled element is not disabled")
	}
}

// Only a background turns into Track: a control drawn without one, such as a
// quiet row or link, gets no box when it is disabled.
func TestDisabledFillsTrackOnlyWhereThereIsABg(t *testing.T) {
	for name, test := range map[string]struct {
		bg    Option
		fills int
	}{
		"with a bg":    {Bg(core.Sunken), 1},
		"without a bg": {Bg(""), 0},
	} {
		ctx := testCtx(t)
		root := Row(box(Disabled(), Control("button"), test.bg, W(60), H(20)))
		Layout(ctx, root, 100, 20)
		canvas := rendertest.NewCanvas(100, 20)
		Draw(ctx, root, canvas)
		fills := 0
		for _, op := range canvas.Ops() {
			if _, ok := op.(rendertest.FillRoundRect); ok {
				fills++
			}
		}
		if fills != test.fills {
			t.Errorf("%s: %d fills, want %d", name, fills, test.fills)
		}
	}
}
