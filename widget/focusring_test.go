package widget

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// A one-pixel outline in the accent is too thin to find the focused control
// by, so the ring of every text widget is focusRingW (2) thick, and it grows
// with the scale like any size.
func TestFocusedTextWidgetsDrawAThickRing(t *testing.T) {
	field, area, code := NewTextField("x"), NewTextArea("x"), &CodeView{}
	field.Focused, area.Focused, code.Focused = true, true, true
	tests := []struct {
		name  string
		build func() *El
	}{
		{"field", func() *El { return Field(&field) }},
		{"area", func() *El { return Area(&area) }},
		{"code", func() *El { return Code(code) }},
	}
	for _, test := range tests {
		for _, scale := range []float64{1, 2} {
			ctx := testCtx(t)
			if err := ctx.SetScale(scale); err != nil {
				t.Fatal(err)
			}
			root := Col(test.build())
			Layout(ctx, root, 200, 100)
			canvas := rendertest.NewCanvas(400, 200)
			Draw(ctx, root, canvas)
			want := float32(2 * scale)
			if got := strokeWidths(ctx, canvas, core.AccentLine); len(got) != 1 || got[0] != want {
				t.Errorf("%s at scale %v: accent strokes %v wide, want one of %v", test.name, scale, got, want)
			}
		}
	}
}

// strokeWidths are the widths of the outlines drawn in the color of token.
func strokeWidths(ctx *core.Ctx, canvas *rendertest.Canvas, token core.Token) []float32 {
	var widths []float32
	for _, op := range canvas.Ops() {
		switch stroke := op.(type) {
		case rendertest.StrokeRect:
			if stroke.Color == ctx.Color(token) {
				widths = append(widths, stroke.Width)
			}
		case rendertest.StrokeRoundRect:
			if stroke.Color == ctx.Color(token) {
				widths = append(widths, stroke.Width)
			}
		}
	}
	return widths
}
