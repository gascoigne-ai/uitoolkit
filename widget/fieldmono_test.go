package widget

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// Mono() on a Field draws its text in the code face and measures clicks in it
// too. Narrow letters tell the two faces apart: a click after the fifth "i" in
// the code face is far beyond it in the interface face.
func TestMonoFieldDrawsAndHitTestsInTheCodeFace(t *testing.T) {
	ctx := testCtx(t)
	text := NewTextField("iiiiiiiiiiiiiiiiiiii")
	field := Field(&text, W(300), Mono())
	root := Row(field)
	Layout(ctx, root, 400, 30)

	posX := field.Rect().X + ctx.Sizes.FieldPadX + ctx.Width(ctx.F.Mono, "iiiii")
	click(ctx, posX, 10)
	Update(ctx, root)
	if text.Cursor != 5 {
		t.Errorf("cursor %d after a click behind the fifth rune, want 5", text.Cursor)
	}

	canvas := rendertest.NewCanvas(400, 30)
	Draw(ctx, root, canvas)
	drawn := 0
	for _, op := range canvas.Ops() {
		if draw, ok := op.(rendertest.DrawText); ok {
			drawn++
			if draw.Face != ctx.F.Mono {
				t.Errorf("%q drawn in %+v, want the code face", draw.Text, draw.Face)
			}
		}
	}
	if drawn == 0 {
		t.Error("the field drew no text")
	}
}
