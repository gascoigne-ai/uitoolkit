package widget

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// The soft fill of a selected row is faint, so a 4 px accent bar on its left
// edge marks it too. A row that is not selected, or is disabled, has none.
func TestOnlyASelectedListRowHasAnAccentBar(t *testing.T) {
	tests := []struct {
		name  string
		build func() *El
		bar   int
	}{
		{"selected", func() *El { return ListRow(true, HOf(core.RowOf)) }, 4},
		{"not selected", func() *El { return ListRow(false, HOf(core.RowOf)) }, 0},
		{"selected and disabled", func() *El { return ListRow(true, HOf(core.RowOf), Disabled()) }, 0},
	}
	for _, test := range tests {
		ctx := testCtx(t)
		row := test.build()
		Layout(ctx, Col(row), 100, 100)
		canvas := rendertest.NewCanvas(100, 100)
		Draw(ctx, row, canvas)
		if got := accentWidth(ctx, canvas); got != test.bar {
			t.Errorf("%s: accent bar %d px wide, want %d", test.name, got, test.bar)
		}
	}
}

// accentWidth is how far the accent fills reach from the left edge inside
// their clip.
func accentWidth(ctx *core.Ctx, canvas *rendertest.Canvas) int {
	width := 0
	for _, op := range canvas.Ops() {
		switch fill := op.(type) {
		case rendertest.FillRect:
			if fill.Color == ctx.Color(core.Accent) {
				width = max(width, fill.Clip.Dx())
			}
		case rendertest.FillRoundRect:
			if fill.Top == ctx.Color(core.Accent) {
				width = max(width, fill.Clip.Dx())
			}
		}
	}
	return width
}
