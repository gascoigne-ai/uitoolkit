package widget

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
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
