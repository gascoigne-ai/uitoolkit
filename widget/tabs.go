package widget

import (
	"strconv"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// TabItem is one tab; Badge > 0 shows a count after the label.
type TabItem struct {
	Label string
	Badge int
}

// Tabs is a strip of labels; the active one is in the text color, solid in the
// pane background with an accent bar on top (ActiveTab), the others muted. With
// Underlined the open tab has the bar under it and no fill.
func Tabs(items []TabItem, active int, opts ...Option) *El {
	var strip *El
	strip = Row(With(append([]Item{PadLOf(core.TabLeadOf)}, tabItems(items, active, tabLookOf(opts), selector(&strip))...), opts)...)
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
	strip = HScroll(state, With(append([]Item{Grow(1), PadLOf(core.TabLeadOf)}, tabItems(items, active, tabLookOf(opts), selector(&strip))...), opts)...)
	return strip
}

func tabItems(items []TabItem, active int, look tabLook, onSelect func(i int)) []Item {
	out := make([]Item, len(items))
	for i, it := range items {
		i, it := i, it
		tab := []Item{
			GapOf(core.NearGapOf), PadXOf(core.LabelPadOf), AlignItems(AlignBaseline),
			OnClick(func() { onSelect(i) }),
			When(i > 0 && !look.underlined, SeparatorOf(core.TabSepInsetOf)),
			Text(it.Label, Color(tabColor(i == active))),
			If(it.Badge > 0, Text(strconv.Itoa(it.Badge), Small(), Muted())),
		}
		switch {
		case look.underlined && i == active:
			out[i] = Row(append(tab, underlinedTab())...)
		case look.underlined:
			out[i] = Custom(&underlinedTabB{Linear: Linear{Horizontal: true}}, tab...)
		case i == active:
			out[i] = Row(append(tab, ActiveTab())...)
		default:
			out[i] = Row(tab...)
		}
	}
	return out
}

// Underlined is the quiet look of a strip of Tabs or ScrollTabs: no fill, box
// or line between the tabs. The open tab's label is in Text over an AccentLine
// bar tabEdgeW thick, which covers the TabBar's line under it; the line runs on
// under the other tabs, whose labels are Muted and Text under the pointer. It
// is a flag of the strip and does nothing on another element: the tabs are
// built before the strip's options run, so Tabs reads it from a probe
// (tabLookOf), and the same option then runs on the real strip, a Row or an
// HScroll that behaviorOf cannot tell from any other element.
func Underlined() Option {
	return func(element *El) {
		if look, ok := element.Behavior().(*tabLook); ok {
			look.underlined = true
		}
	}
}

// tabLook is what the strip's options choose for its tabs. Rejected: restyling
// the built tabs from the option (no option clears EdgeT or borderInset) and
// Custom tabs on every strip (every pinned Dump of a tab would change).
type tabLook struct {
	Base
	underlined bool
}

// tabLookOf runs opts on a probe element. Options only set fields, so running
// them twice is harmless.
func tabLookOf(opts []Option) tabLook {
	look := &tabLook{}
	Custom(look, With(nil, opts)...)
	return *look
}

// underlinedTab is the open tab of an Underlined strip: an AccentLine bar
// tabEdgeW thick along its bottom, drawn after the TabBar's line, and no fill.
// KeepInView keeps ScrollTabs revealing it.
func underlinedTab() Option {
	return func(tab *El) {
		for _, option := range []Option{EdgeB(core.AccentLine), EdgeWidthOf(core.TabEdgeWOf), KeepInView()} {
			option(tab)
		}
	}
}

// underlinedTabB is an inactive tab of an Underlined strip.
type underlinedTabB struct{ Linear }

// Draw sets the label's colour, Text while the pointer is anywhere on the tab
// (padding and badge too), Muted otherwise. It runs before the children and
// sets the colour both ways, so a tree drawn twice follows the pointer.
// Rejected: HoverColor on the Text (its own rect leaves out the padding and the
// badge, and textB ignores HoverColor).
func (underlinedTabB) Draw(tab *El, ctx *core.Ctx, _ render.Canvas) {
	if tab.IsDisabled() {
		return
	}
	Color(tabColor(ctx.Hovered(tab.Rect())))(tab.Children()[0])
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
