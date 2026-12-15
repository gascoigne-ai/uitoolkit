package widget

import (
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// The open tab of an Underlined strip has no fill and no top bar: a bar along
// its bottom, drawn after the strip's line, so the bar replaces the line under
// the tab and the line runs on under the others. No separators between tabs.
func TestUnderlinedTabHasABarThatReplacesTheStripLine(t *testing.T) {
	ctx := testCtx(t)
	strip := Tabs([]TabItem{{Label: "Params"}, {Label: "Body"}, {Label: "Auth"}}, 1, Underlined(), FocusGroup(&FocusState{Focused: true}, 1))
	root := Col(AlignItems(AlignStart), TabBar(strip))
	Layout(ctx, root, 400, 80)
	canvas := rendertest.NewCanvas(400, 80)
	Draw(ctx, root, canvas)
	tab := strip.Children()[1].Rect()
	left, top := float32(tab.X), float32(tab.Y)
	right, bottom := float32(tab.X+tab.W), float32(tab.Y+tab.H)
	bar := float32(ctx.Sizes.TabEdgeW)
	accent := ctx.Color(core.AccentLine)
	var accentFills []render.Box
	lineAt, barAt := -1, -1
	var lineBox render.Box
	var rings, inner []render.Box
	for index, op := range canvas.Ops() {
		switch drawn := op.(type) {
		case rendertest.FillRect:
			switch {
			case drawn.Color == accent:
				accentFills = append(accentFills, drawn.Box)
				barAt = index
			case drawn.Color == ctx.Color(core.Border) && drawn.Box.Y1 == bottom:
				lineAt, lineBox = index, drawn.Box
			case drawn.Color == ctx.Color(core.Bg) && drawn.Box == (render.Box{X0: left, Y0: top, X1: right, Y1: bottom}):
				t.Errorf("the open tab is filled at op %d, want no fill", index)
			case drawn.Color == ctx.Color(core.BorderSoft):
				t.Errorf("op %d draws in BorderSoft: no separators between underlined tabs", index)
			}
		case rendertest.StrokeRect:
			switch drawn.Color {
			case accent:
				rings = append(rings, drawn.Box)
			case ctx.Color(core.AccentText):
				inner = append(inner, drawn.Box)
			}
		}
	}
	if want := []render.Box{{X0: left, Y0: bottom - bar, X1: right, Y1: bottom}}; !slices.Equal(accentFills, want) {
		t.Errorf("accent fills %v, want only the bar along the bottom %v", accentFills, want)
	}
	if lineAt < 0 || barAt < lineAt {
		t.Errorf("strip line at op %d, bar at op %d: the bar must be drawn after the line", lineAt, barAt)
	}
	if lineBox.X0 > left || lineBox.X1 < right || lineBox.X1-lineBox.X0 <= right-left {
		t.Errorf("strip line %v does not run on past the open tab %v..%v", lineBox, left, right)
	}
	if want := []render.Box{{X0: left, Y0: top, X1: right, Y1: bottom - bar - 1}}; !slices.Equal(rings, want) {
		t.Errorf("ring at %v, want %v above the bar", rings, want)
	}
	if want := []render.Box{{X0: left + 2, Y0: top + 2, X1: right - 2, Y1: bottom - bar - 3}}; !slices.Equal(inner, want) {
		t.Errorf("inner line at %v, want %v above the bar", inner, want)
	}
}

// The open label is Text, the others Muted; an inactive tab turns Text with the
// pointer anywhere on it, padding included, and back when the pointer leaves.
func TestUnderlinedTabLabels(t *testing.T) {
	items := []TabItem{{Label: "Params", Badge: 2}, {Label: "Body"}}
	build := func(opts ...Option) (*El, *El) {
		strip := Tabs(items, 1, opts...)
		return strip, Col(AlignItems(AlignStart), TabBar(strip))
	}
	label := func(strip *El, tab int) core.Token { return strip.Children()[tab].Children()[0].ColorToken("") }
	draw := func(ctx *core.Ctx, root *El) { Draw(ctx, root, rendertest.NewCanvas(400, 80)) }

	strip, root := build(Underlined())
	ctx := testCtx(t)
	Layout(ctx, root, 400, 80)
	draw(ctx, root)
	if got := label(strip, 1); got != core.Text {
		t.Errorf("open label %q, want Text", got)
	}
	if got := label(strip, 0); got != core.Muted {
		t.Errorf("inactive label %q, want Muted", got)
	}
	tab := strip.Children()[0].Rect()
	ctx.In = core.Input{X: tab.X + 1, Y: tab.Y + tab.H/2}
	draw(ctx, root)
	if got := label(strip, 0); got != core.Text {
		t.Errorf("label under the pointer %q, want Text", got)
	}
	ctx.In = core.Input{X: 399, Y: 79}
	draw(ctx, root)
	if got := label(strip, 0); got != core.Muted {
		t.Errorf("label after the pointer left %q, want Muted", got)
	}

	// Disabled: the label stays Faint under the pointer.
	strip, root = build(Underlined(), Disabled())
	ctx = testCtx(t)
	Layout(ctx, root, 400, 80)
	tab = strip.Children()[0].Rect()
	ctx.In = core.Input{X: tab.X + 1, Y: tab.Y + tab.H/2}
	draw(ctx, root)
	if got := label(strip, 0); got != core.Faint {
		t.Errorf("disabled label %q, want Faint", got)
	}

	// The default look is not touched: no hover colour change.
	strip, root = build()
	ctx = testCtx(t)
	Layout(ctx, root, 400, 80)
	tab = strip.Children()[0].Rect()
	ctx.In = core.Input{X: tab.X + 1, Y: tab.Y + tab.H/2}
	draw(ctx, root)
	if got := label(strip, 0); got != core.Muted {
		t.Errorf("default look: label under the pointer %q, want Muted", got)
	}
}

// A scrolling Underlined strip still scrolls the open tab into view.
func TestUnderlinedScrollTabsKeepTheOpenTabInView(t *testing.T) {
	items := make([]TabItem, 13)
	for i := range items {
		items[i] = TabItem{Label: "Tab number " + string(rune('A'+i))}
	}
	state := &ScrollState{}
	root := Col(ScrollTabs(state, items, len(items)-1, Underlined()))
	ctx := testCtx(t)
	Layout(ctx, root, 200, 80)
	Update(ctx, root)
	if state.X <= 0 {
		t.Errorf("scroll X %v, want the last tab scrolled into view", state.X)
	}
}

// The open tab dumps with a bottom edge and no fill or top edge; an inactive
// tab is the hover-aware behavior, with no separator.
func TestUnderlinedTabsDump(t *testing.T) {
	ctx := testCtx(t)
	strip := Tabs([]TabItem{{Label: "Params"}, {Label: "Body"}}, 1, Underlined())
	Layout(ctx, Col(AlignItems(AlignStart), TabBar(strip)), 400, 80)
	open := Dump(strip.Children()[1])
	for _, want := range []string{"edgeBottom=true", "edgeW=3", "reveal=true"} {
		if !strings.Contains(open, want) {
			t.Errorf("open tab dump lacks %q:\n%s", want, open)
		}
	}
	for _, bad := range []string{"edgeTop", "bg="} {
		if strings.Contains(open, bad) {
			t.Errorf("open tab dump has %q:\n%s", bad, open)
		}
	}
	other := Dump(strip.Children()[0])
	if !strings.Contains(other, "underlinedTabB") {
		t.Errorf("inactive tab dump lacks underlinedTabB:\n%s", other)
	}
	if strings.Contains(other, "borderL") {
		t.Errorf("inactive tab dump has a separator:\n%s", other)
	}
}
