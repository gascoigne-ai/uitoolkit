package widget

import (
	"strconv"

	"github.com/gascoigne-ai/uitoolkit/core"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// TabItem is one tab; Badge > 0 shows a count after the label.
type TabItem struct {
	Label string
	Badge int
}

// Tabs is a strip of labels; the active one is in the text color, solid in the
// pane background with an accent bar on top (ActiveTab), the others muted.
func Tabs(items []TabItem, active int, opts ...Option) *El {
	var strip *El
	strip = Row(With(append([]Item{PadLOf(core.TabLeadOf)}, tabItems(items, active, selector(&strip))...), opts)...)
	return strip
}

// selector is the click handler of the tabs of *strip: it runs the strip's
// OnSelect, which is set only after the tabs are built.
func selector(strip **El) func(i int) {
	return func(index int) {
		(*strip).Select(index)
	}
}

// ScrollTabs is Tabs in a strip that scrolls sideways when the labels do
// not fit, keeping the active tab in view. It grows to the free width.
func ScrollTabs(state *ScrollState, items []TabItem, active int, opts ...Option) *El {
	var strip *El
	strip = HScroll(state, With(append([]Item{Grow(1), PadLOf(core.TabLeadOf)}, tabItems(items, active, selector(&strip))...), opts)...)
	return strip
}

func tabItems(items []TabItem, active int, onSelect func(i int)) []Item {
	out := make([]Item, len(items))
	for i, it := range items {
		i, it := i, it
		tab := []Item{
			GapOf(core.NearGapOf), PadXOf(core.LabelPadOf), AlignItems(AlignBaseline),
			OnClick(func() { onSelect(i) }),
			When(i > 0, SeparatorOf(core.TabSepInsetOf)),
			Text(it.Label, Color(tabColor(i == active))),
			If(it.Badge > 0, Text(strconv.Itoa(it.Badge), Small(), Muted())),
		}
		if i == active {
			tab = append(tab, ActiveTab())
		}
		out[i] = Row(tab...)
	}
	return out
}

// ActiveTab is the look of the open tab: solid in the pane background, which
// covers the strip's line so the tab joins the pane below, with an accent bar
// on top; the strip scrolls it into view. Over a pane of another color, give
// the tab that Bg after this option.
// Tabs apply it to their active item; a hand-built tab (one with handlers
// Tabs does not offer) uses it the same way.
func ActiveTab() Option {
	return func(tab *El) {
		for _, option := range []Option{Bg(core.Bg), EdgeT(core.AccentLine), EdgeWidthOf(core.TabEdgeWOf), KeepInView()} {
			option(tab)
		}
	}
}

func tabColor(active bool) core.Token {
	if active {
		return core.Text
	}
	return core.Muted
}
