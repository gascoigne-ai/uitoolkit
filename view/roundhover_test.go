package view

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

func TestRoundedElementRoundsItsHoverFill(t *testing.T) {
	// hoverFill draws row with the pointer over it and returns its one fill.
	hoverFill := func(t *testing.T, row *El) (*core.Ctx, rendertest.Op) {
		t.Helper()
		ctx := testCtx(t)
		ctx.In = core.Input{X: 10, Y: 10}
		canvas := rendertest.NewCanvas(100, 40)
		Layout(ctx, row, 100, 40)
		Draw(ctx, row, canvas)
		if len(canvas.Ops()) != 1 {
			t.Fatalf("ops = %#v, want the hover fill alone", canvas.Ops())
		}
		return ctx, canvas.Ops()[0]
	}

	t.Run("rounded", func(t *testing.T) {
		ctx, op := hoverFill(t, Row(RoundB("table"), HoverBg(core.Hover)))
		fill, ok := op.(rendertest.FillRoundRect)
		if !ok {
			t.Fatalf("hover fill = %#v, want a FillRoundRect", op)
		}
		radius := float32(ctx.Radius("table") * ctx.Scale)
		hover := ctx.Color(core.Hover)
		if fill.Corners != core.CornersBottom || fill.Radius != radius || fill.Top != hover || fill.Bottom != hover {
			t.Errorf("hover fill = %#v, want corners %v radius %v in %v", fill, core.CornersBottom, radius, hover)
		}
	})
	t.Run("square", func(t *testing.T) {
		_, op := hoverFill(t, Row(HoverBg(core.Hover)))
		if _, ok := op.(rendertest.FillRect); !ok {
			t.Errorf("hover fill = %#v, want a FillRect", op)
		}
	})
}
