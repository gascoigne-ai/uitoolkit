package view

import (
	"reflect"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// offWindow is a pointer position over nothing.
const offWindow = -1000

// drawnOps draws the laid out tree with the pointer at posX, posY and
// returns what was painted.
func drawnOps(ctx *core.Ctx, root *El, posX, posY int) []rendertest.Op {
	ctx.In = core.Input{X: posX, Y: posY}
	canvas := rendertest.NewCanvas(200, 300)
	Draw(ctx, root, canvas)
	return canvas.Ops()
}

// cutChild is a 200x300 window with a clipping box 100 high that holds a
// child 150 high, so the child's last 50 pixels are cut off.
func cutChild(t *testing.T, ctx *core.Ctx, look ...Item) (root, child *El) {
	t.Helper()
	child = Row(append([]Item{H(150)}, look...)...)
	root = Col(W(200), H(300), Col(W(200), H(100), Clip(), child))
	Layout(ctx, root, 200, 300)
	if got := child.Rect(); got.Y != 0 || got.H != 150 {
		t.Fatalf("child %v, want it 150 high from the top", got)
	}
	return root, child
}

// A child partly cut off by a clip was hovered while the pointer was over
// its hidden part outside the clip: its tooltip showed and its fill lit up
// the part in view.
func TestDrawDoesNotHoverClippedChildFromOutsideTheClip(t *testing.T) {
	tests := []struct {
		name      string
		posY      int
		wantTip   string
		wantHover bool
	}{
		{"over the visible part", 50, "tip", true},
		{"over the hidden part", 120, "", false},
		{"past the child", 250, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			root, child := cutChild(t, ctx, Tooltip("tip"), HoverBg(core.Hover))
			ctx.In = core.Input{X: 10, Y: test.posY}
			Update(ctx, root)
			ops := drawnOps(ctx, root, 10, test.posY)
			if ctx.TipText != test.wantTip || child.hover != test.wantHover {
				t.Errorf("tip %q hover %v, want %q %v", ctx.TipText, child.hover, test.wantTip, test.wantHover)
			}
			lit := !reflect.DeepEqual(ops, drawnOps(ctx, root, offWindow, offWindow))
			if lit != test.wantHover {
				t.Errorf("painted unlike with no pointer: %v, want %v", lit, test.wantHover)
			}
		})
	}
}

func TestDrawDoesNotLightenAClippedChildFromOutsideTheClip(t *testing.T) {
	ctx := testCtx(t)
	root, _ := cutChild(t, ctx, Bg(core.Sunken), Lighten())
	plainOps := drawnOps(ctx, root, offWindow, offWindow)
	if ops := drawnOps(ctx, root, 10, 50); reflect.DeepEqual(ops, plainOps) {
		t.Error("over the visible part the fill is not lightened")
	}
	if ops := drawnOps(ctx, root, 10, 120); !reflect.DeepEqual(ops, plainOps) {
		t.Errorf("over the hidden part painted %v, want %v", ops, plainOps)
	}
}

func TestDrawBelowAndDrawFromDoNotHoverClippedChildFromOutsideTheClip(t *testing.T) {
	ctx := testCtx(t)
	child := Row(H(150), Tooltip("tip"), HoverBg(core.Hover))
	modal := Col(W(200), H(300), FloatAt(0, 0), Modal(), OnDismiss(func() {}), Col(W(200), H(100), Clip(), child))
	root := Stack(Clip(), box(Bg(core.Panel)), modal)
	Layout(ctx, root, 200, 300)
	layer := ModalLayer(ctx, root)
	if layer != 1 {
		t.Fatalf("ModalLayer = %d, want 1", layer)
	}
	tests := []struct {
		name      string
		posY      int
		wantTip   string
		wantHover bool
	}{
		{"over the visible part", 50, "tip", true},
		{"over the hidden part", 120, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			whole := drawnOps(ctx, root, 10, test.posY)
			canvas := rendertest.NewCanvas(200, 300)
			DrawBelow(ctx, root, layer, canvas)
			DrawFrom(ctx, root, layer, canvas)
			if !reflect.DeepEqual(canvas.Ops(), whole) {
				t.Errorf("the two parts painted %v, Draw %v", canvas.Ops(), whole)
			}
			if ctx.TipText != test.wantTip || child.hover != test.wantHover {
				t.Errorf("tip %q hover %v, want %q %v", ctx.TipText, child.hover, test.wantTip, test.wantHover)
			}
		})
	}
}

// Guard, passes before and after the fix: what Draw hides inside a clip it
// gives back.
func TestDrawRestoresThePointer(t *testing.T) {
	ctx := testCtx(t)
	after := Row(H(100), Tooltip("after"))
	root := Col(W(200), H(300), Col(W(200), H(100), Clip(), Row(H(150), Tooltip("cut"))), after)
	Layout(ctx, root, 200, 300)
	want := core.Input{X: 10, Y: 120, Click: true}
	ctx.In = want
	Draw(ctx, root, rendertest.NewCanvas(200, 300))
	if ctx.In.X != want.X || ctx.In.Y != want.Y || ctx.In.Click != want.Click {
		t.Errorf("pointer %d,%d click %v after Draw, want %d,%d %v", ctx.In.X, ctx.In.Y, ctx.In.Click, want.X, want.Y, want.Click)
	}
	if ctx.TipText != "after" || !after.hover {
		t.Errorf("the sibling after the clip: tip %q hover %v, want \"after\" true", ctx.TipText, after.hover)
	}
}
