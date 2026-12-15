package widget

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// Tabs, in a plain or a scrolling strip, and a row of segment chips take
// FocusGroup as they are: their children are the choices.
func TestArrowsMoveInTabStripsAndSegmentGroups(t *testing.T) {
	items := []TabItem{{Label: "Params", Badge: 1}, {Label: "Body"}}
	scroll := &ScrollState{}
	tests := []struct {
		name  string
		build func(opts ...Option) *El
	}{
		{"tabs", func(opts ...Option) *El { return Tabs(items, 0, opts...) }},
		{"scrolling tabs", func(opts ...Option) *El { return ScrollTabs(scroll, items, 0, opts...) }},
		{"underlined tabs", func(opts ...Option) *El { return Tabs(items, 0, append([]Option{Underlined()}, opts...)...) }},
		{"underlined scrolling tabs", func(opts ...Option) *El {
			return ScrollTabs(scroll, items, 0, append([]Option{Underlined()}, opts...)...)
		}},
		{"segment chips", func(opts ...Option) *El {
			chip := OnClick(func() {})
			group := Row(SegmentChip("A", true, chip), SegmentChip("B", false, chip))
			for _, option := range opts {
				option(group)
			}
			return group
		}},
	}
	for _, test := range tests {
		selected := -1
		strip := test.build(FocusGroup(&FocusState{Focused: true}, 0), OnSelect(func(index int) { selected = index }))
		root := Col(strip)
		ctx := testCtx(t)
		Layout(ctx, root, 400, 80)
		ctx.In = core.Input{Edits: []core.Edit{core.EditRight}}
		Update(ctx, root)
		if selected != 1 {
			t.Errorf("%s: selected %d, want 1", test.name, selected)
		}
	}
}

// Checkbox and Switch report through OnChange, which a FocusState does not run:
// what their doc comments warn of.
func TestFocusDoesNotOperateCheckboxOrSwitch(t *testing.T) {
	for name, build := range map[string]func(opts ...Option) *El{
		"checkbox": func(opts ...Option) *El { return Checkbox(false, opts...) },
		"switch":   func(opts ...Option) *El { return Switch(false, opts...) },
	} {
		changed := false
		ctx := testCtx(t)
		root := Col(build(Focus(&FocusState{Focused: true}), OnChange(func() { changed = true })))
		Layout(ctx, root, 100, 40)
		ctx.In = core.Input{Enter: true}
		Update(ctx, root)
		if changed {
			t.Errorf("%s: Enter ran OnChange; its doc comment says it does not", name)
		}
	}
}

// The active tab is solid: the pane background down over the strip's line, so
// it joins the pane, and a 3 px accent bar on top. No outline runs down its
// sides, and the focus ring goes under the bar.
func TestActiveTabIsSolidWithAnAccentBar(t *testing.T) {
	ctx := testCtx(t)
	strip := Tabs([]TabItem{{Label: "Params"}, {Label: "Body"}}, 0, FocusGroup(&FocusState{Focused: true}, 0))
	root := Col(AlignItems(AlignStart), TabBar(strip))
	Layout(ctx, root, 400, 80)
	canvas := rendertest.NewCanvas(400, 80)
	Draw(ctx, root, canvas)
	tab := strip.Children()[0].Rect()
	left, top := float32(tab.X), float32(tab.Y)
	right, bottom := float32(tab.X+tab.W), float32(tab.Y+tab.H)
	accent := ctx.Color(core.AccentLine)
	var accentFills []render.Box
	lineAt, fillAt := -1, -1
	var rings, inner []render.Box
	for index, op := range canvas.Ops() {
		switch drawn := op.(type) {
		case rendertest.FillRect:
			switch {
			case drawn.Color == accent:
				accentFills = append(accentFills, drawn.Box)
			case drawn.Color == ctx.Color(core.Border) && drawn.Box.Y1 == bottom:
				lineAt = index
			case drawn.Color == ctx.Color(core.Bg) && drawn.Box == (render.Box{X0: left, Y0: top, X1: right, Y1: bottom}):
				fillAt = index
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
	if want := []render.Box{{X0: left, Y0: top, X1: right, Y1: top + 3}}; !slices.Equal(accentFills, want) {
		t.Errorf("accent fills %v, want only the 3 px bar %v", accentFills, want)
	}
	if lineAt < 0 || fillAt < lineAt {
		t.Errorf("strip line at op %d, tab fill at op %d: the fill must cover the line", lineAt, fillAt)
	}
	if want := []render.Box{{X0: left, Y0: top + 4, X1: right, Y1: bottom}}; !slices.Equal(rings, want) {
		t.Errorf("ring at %v, want %v", rings, want)
	}
	if want := []render.Box{{X0: left + 2, Y0: top + 6, X1: right - 2, Y1: bottom - 2}}; !slices.Equal(inner, want) {
		t.Errorf("inner line at %v, want %v below the bar", inner, want)
	}
}
