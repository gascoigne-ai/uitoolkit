package view

import (
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// An edge line is edgeW thick unless the element names another size, which it
// then follows from the context's Sizes like any sized option.
func TestEdgeWidthOfSetsTheThicknessOfTheEdges(t *testing.T) {
	five := func(core.Sizes) int { return 5 }
	tests := []struct {
		name string
		opts []Option
		pins map[string]int
		want float32
	}{
		{"edgeW by default", nil, nil, 2},
		{"a named size", []Option{EdgeWidthOf(five)}, nil, 5},
		{"the tab's size", []Option{EdgeWidthOf(core.TabEdgeWOf)}, nil, 3},
		{"the tab's size, themed", []Option{EdgeWidthOf(core.TabEdgeWOf)}, map[string]int{"tabEdgeW": 6}, 6},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			ctx.Sizes = themedSizes(t, test.pins)
			edged := box(With([]Item{W(40), H(20), EdgeT(core.AccentLine)}, test.opts)...)
			root := Col(edged)
			Layout(ctx, root, 40, 20)
			canvas := rendertest.NewCanvas(40, 20)
			Draw(ctx, root, canvas)
			var got []float32
			for _, op := range canvas.Ops() {
				if fill, ok := op.(rendertest.FillRect); ok && fill.Color == ctx.Color(core.AccentLine) {
					got = append(got, fill.Box.Y1-fill.Box.Y0)
				}
			}
			if len(got) != 1 || got[0] != test.want {
				t.Errorf("edge heights %v, want [%v]", got, test.want)
			}
		})
	}
}

func TestDumpShowsAnEdgeWidth(t *testing.T) {
	if line := Dump(box(EdgeT(core.AccentLine), EdgeWidthOf(core.TabEdgeWOf))); !strings.Contains(line, " edgeW=3") {
		t.Errorf("dump %q, want edgeW=3", line)
	}
	if line := Dump(box(EdgeT(core.AccentLine))); strings.Contains(line, "edgeW=") {
		t.Errorf("dump %q, want no edgeW", line)
	}
}
