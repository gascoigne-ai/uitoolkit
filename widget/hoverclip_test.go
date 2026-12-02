package widget

import (
	"image"
	"image/color"
	"reflect"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// scrollTop is the top of the Scroll that cutByScroll builds.
const scrollTop = 100

// cutByScroll is a 600x500 window with a Scroll at 100,100, 300 by 200,
// whose first child is scrolled cut pixels past its top. Nothing above the
// Scroll reacts to the pointer.
func cutByScroll(t *testing.T, ctx *core.Ctx, first *El, cut int) *El {
	t.Helper()
	state := &ScrollState{Y: cut}
	root := Col(PadL(100), PadT(scrollTop), AlignItems(AlignStart), Col(W(300), H(200), Scroll(state, first, Col(H(800)))))
	Layout(ctx, root, 600, 500)
	if got := first.Rect(); got.Y != scrollTop-cut || got.Y+got.H <= scrollTop {
		t.Fatalf("first child %v, want it cut %d pixels at %d", got, cut, scrollTop)
	}
	return root
}

// paintedAt draws the laid out tree with the pointer at posX, posY and
// returns what was painted.
func paintedAt(ctx *core.Ctx, root *El, posX, posY int) []rendertest.Op {
	ctx.In = core.Input{X: posX, Y: posY}
	canvas := rendertest.NewCanvas(600, 500)
	Draw(ctx, root, canvas)
	return canvas.Ops()
}

func middleX(rect core.Rect) int { return rect.X + rect.W/2 }

// tellAccentsApart gives AccentLine a color of its own: the built-in themes
// paint it as Accent, which hides the slider thumb's hover.
func tellAccentsApart(ctx *core.Ctx) {
	ctx.Th.Colors[core.AccentLine] = color.RGBA{R: 1, G: 2, B: 3, A: 255}
}

// A widget scrolled partly out of view was hovered while the pointer was
// above the Scroll, over its hidden part: its tooltip showed and the part
// in view lit up.
func TestNoHoverThroughScrollClip(t *testing.T) {
	const height, cut = 40, 20
	rightEdge := func(rect core.Rect) int { return rect.X + rect.W - 2 }
	tests := []struct {
		name  string
		first func() *El
		cut   func(sizes core.Sizes) int
		posX  func(rect core.Rect) int
	}{
		{"button", func() *El { return Button("Go", H(height)) }, nil, middleX},
		{"list row", func() *El { return ListRow(false, H(height)) }, nil, middleX},
		{"checkbox off", func() *El { return Checkbox(false, H(height)) }, nil, middleX},
		{"switch off", func() *El { return Switch(false, H(height)) }, nil, middleX},
		{"slider", func() *El { return Slider(&SliderState{}, 0, 100, 1, 50, H(height)) }, nil, middleX},
		{"trash icon", func() *El { return TrashIcon(H(height)) }, nil, middleX},
		{"inner scroll bar", func() *El { return Scroll(&ScrollState{}, H(100), Col(H(800))) }, nil, rightEdge},
		{"hscroll arrow", func() *El { return HScroll(&ScrollState{}, H(height), Row(W(800))) }, nil, rightEdge},
		{"table row", func() *El {
			return Table(TableSpec{Columns: []string{"a"}, Weights: []float64{1}, Rows: []TableRow{{Cells: []string{"x"}}}})
		}, func(sizes core.Sizes) int { return sizes.Row + sizes.Row/2 }, middleX},
		{"tooltip row", func() *El { return Row(H(height), Tooltip("tip")) }, nil, middleX},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			tellAccentsApart(ctx)
			hidden := cut
			if test.cut != nil {
				hidden = test.cut(ctx.Sizes)
			}
			first := test.first()
			root := cutByScroll(t, ctx, first, hidden)
			posX := test.posX(first.Rect())
			still := paintedAt(ctx, root, -1000, -1000)

			outside := paintedAt(ctx, root, posX, scrollTop-3)
			if !reflect.DeepEqual(outside, still) || ctx.TipText != "" {
				t.Errorf("above the Scroll, over the hidden part: hovered (tip %q, paint changed %v)", ctx.TipText, !reflect.DeepEqual(outside, still))
			}

			inside := paintedAt(ctx, root, posX, scrollTop+3)
			if reflect.DeepEqual(inside, still) && ctx.TipText == "" {
				t.Error("over the visible part: not hovered")
			}
		})
	}
}

// Guard, passes before and after the fix: the resize cursor is set by
// Update, which already hid the pointer from clipped children.
func TestNoResizeCursorThroughScrollClip(t *testing.T) {
	tests := []struct {
		name  string
		first func() *El
		cut   int
		posX  func(first *El) int
	}{
		{"split divider", func() *El { return Split(&SplitState{}, 100, H(150), Row(), Row()) }, 20,
			func(first *El) int { return first.Rect().X + 100 }},
		{"table column handle", func() *El {
			return Table(TableSpec{Columns: []string{"a", "b"}, Weights: []float64{1, 1}, State: &TableState{}})
		}, 12, func(first *El) int { return middleX(first.Rect()) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			first := test.first()
			root := cutByScroll(t, ctx, first, test.cut)
			cursorAt := func(posY int) core.Cursor {
				ctx.Cursor = core.CursorDefault
				ctx.In = core.Input{X: test.posX(first), Y: posY}
				Layout(ctx, root, 600, 500)
				Update(ctx, root)
				Draw(ctx, root, rendertest.NewCanvas(600, 500))
				return ctx.Cursor
			}
			if got := cursorAt(scrollTop - 3); got != core.CursorDefault {
				t.Errorf("above the Scroll: cursor %v, want the default", got)
			}
			if got := cursorAt(scrollTop + 3); got != core.CursorResizeH {
				t.Errorf("over the visible part: cursor %v, want resize", got)
			}
		})
	}
}

// filledWith reports whether anything was filled in clr.
func filledWith(ops []rendertest.Op, clr color.RGBA) bool {
	for _, op := range ops {
		switch fill := op.(type) {
		case rendertest.FillRect:
			if fill.Color == clr {
				return true
			}
		case rendertest.FillRectGradient:
			if fill.Top == clr {
				return true
			}
		case rendertest.FillRoundRect:
			if fill.Top == clr {
				return true
			}
		}
	}
	return false
}

// Guard, passes before and after the fix: hiding the pointer while drawing
// does not take a drag from its owner.
func TestADragStillFollowsOutsideAClipWithDrawEachFrame(t *testing.T) {
	tests := []dragCase{
		{"split divider", image.Pt(200, 200), image.Pt(350, 50), func(ctx *core.Ctx) (func() *El, func(*testing.T)) {
			state := &SplitState{}
			return func() *El { return inClip(Split(state, 100, Grow(1), Row(), Row())) },
				func(t *testing.T) { wantInt(t, "first size", int(state.Size), 250) }
		}},
		{"slider", image.Pt(200, 115), image.Pt(550, 50), func(ctx *core.Ctx) (func() *El, func(*testing.T)) {
			state := &SliderState{}
			return func() *El { return inClip(Slider(state, 0, 100, 1, 0, H(30))) },
				func(t *testing.T) {
					wantInt(t, "shown value", state.Shown(0), 100)
				}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			tellAccentsApart(ctx)
			build, check := test.setup(ctx)
			var canvas *rendertest.Canvas
			for _, in := range []core.Input{pressAt(test.from.X, test.from.Y), heldAt(test.to.X, test.to.Y), heldAt(test.to.X, test.to.Y)} {
				ctx.In = in
				root := build()
				Layout(ctx, root, 600, 500)
				Update(ctx, root)
				Layout(ctx, root, 600, 500)
				canvas = rendertest.NewCanvas(600, 500)
				Draw(ctx, root, canvas)
				if ctx.PointerX != in.X || ctx.PointerY != in.Y {
					t.Errorf("PointerX,Y = %d,%d after Draw, want %d,%d", ctx.PointerX, ctx.PointerY, in.X, in.Y)
				}
			}
			check(t)
			if test.name == "slider" && !filledWith(canvas.Ops(), ctx.Color(core.AccentLine)) {
				t.Error("the dragged thumb is not drawn in AccentLine")
			}
		})
	}
}
