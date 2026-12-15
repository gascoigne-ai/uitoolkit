package widget

import (
	"slices"
	"strings"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// SelectState is the keyboard focus of a Select and its list while it is open.
// The app owns it; the zero value is closed, and its list has a search field.
type SelectState struct {
	Focused bool      // the closed control has the keyboard
	Search  TextField // narrows the open list
	// NoSearch leaves the search field out of the open list, for a short fixed
	// list such as the HTTP methods: the list holds the keyboard itself, and
	// typed text does nothing. Set it before the list opens.
	NoSearch bool

	open   *selectOpened // nil while closed
	scroll ScrollState
	list   FocusState // has the keyboard while a NoSearch list is open
}

// selectOpened is where the list opened and what it highlights.
type selectOpened struct {
	anchor core.Rect // the control: the list hangs under it, as wide
	hot    int       // the highlighted row among the matches
	// bySpace: Space opened the list and has not been pressed since, so the
	// spaces still typed are its repeats.
	bySpace bool
}

// IsOpen reports whether the list is open.
func (s *SelectState) IsOpen() bool { return s.open != nil }

// Close closes an open list without picking, as the app's Escape does, and
// gives the keyboard back to the control.
func (s *SelectState) Close() {
	if s.open == nil {
		return
	}
	s.open = nil
	s.Search.SetFocus(false)
	s.list.SetFocus(false)
	s.Focused = true
}

// HasFocus reports whether the closed control has the keyboard focus.
func (s *SelectState) HasFocus() bool { return s.Focused }

// HasCaret is false: the closed control has no caret to blink.
func (s *SelectState) HasCaret() bool { return false }

// SetFocus gives or takes the keyboard focus of the closed control.
func (s *SelectState) SetFocus(on bool) { s.Focused = on }

// selectB is the closed control: a row that opens the list.
type selectB struct {
	Linear
	state           *SelectState
	count, selected int
}

func (b *selectB) FocusTarget() Focuser { return b.state }
func (*selectB) KeepsTab() bool         { return false }

// Update opens the list on a click, or on Enter or Space while focused.
func (b *selectB) Update(element *El, ctx *core.Ctx) {
	in, rect := ctx.In, element.Rect()
	clicked := in.Hit(rect)
	// Only the owner of the frame acts: the key that made a handler move the
	// focus here is not the control's, nor is a Ctrl or Alt chord.
	keyed := b.state.Focused && ctx.FocusOwner == Focuser(b.state) && !in.Ctrl && !in.Alt &&
		(in.Enter || in.Pressed(render.KeySpace))
	if in.Click && !clicked && ctx.FocusOwner == Focuser(b.state) {
		b.state.Focused = false
	}
	bySpace := keyed && in.Pressed(render.KeySpace)
	if !clicked && !keyed {
		return
	}
	ctx.In.Enter = false // the key is used up
	b.state.Focused = false
	b.state.Search = NewTextField("")
	hot := max(min(b.selected, b.count-1), 0)
	// The list is not in the tree yet, so the owner is named here.
	if b.state.NoSearch {
		b.state.list.Focused = true
		ctx.FocusOwner = &b.state.list
	} else {
		b.state.Search.Focused = true
		ctx.FocusOwner = &b.state.Search
	}
	b.state.open = &selectOpened{anchor: rect, hot: hot, bySpace: bySpace}
	// open on the chosen item, in the middle of the rows in view
	rowH, shown := ctx.Sizes.Row, selectShown(ctx, b.count)
	b.state.scroll.Y = max(min(hot*rowH-(shown-rowH)/2, b.count*rowH-shown), 0)
}

// selectShown is the height of the rows in view of a list of count matches.
func selectShown(ctx *core.Ctx, count int) int {
	return min(ctx.Sizes.SelectListH, count*ctx.Sizes.Row)
}

// DrawOver is the focus ring.
func (b *selectB) DrawOver(element *El, ctx *core.Ctx, dst render.Canvas) {
	if b.state.Focused {
		ctx.FocusRing(dst, element.Rect(), ctx.Radius(element.ControlName()))
	}
}

// Select is a drop-down: a field-styled control showing items[selected], or
// nothing when selected is out of range, that opens a list below itself, or
// above where there is no room below, on a click, or on Enter or Space once Tab
// has focused it. The list is searchable unless state.NoSearch is set. Color
// sets the color of the label. Mount SelectList with the same state and items
// to show the list.
//
// The name is also that of view.El.Select, which runs the OnSelect handler: an
// exception to toolkit API rule 5, since this is what the control is called.
func Select(state *SelectState, items []string, selected int, opts ...Option) *El {
	label := ""
	if selected >= 0 && selected < len(items) {
		label = items[selected]
	}
	text := Text(label, Ellipsis(), Grow(1))
	control := Custom(&selectB{Linear: Linear{Horizontal: true}, state: state, count: len(items), selected: selected}, With([]Item{
		HOf(core.RowOf), PadXOf(core.FieldPadXOf), GapOf(core.TightGapOf), AlignItems(AlignCenter),
		Bg(core.Sunken), Control("field"),
		text,
		Icon("chevron-down", WOf(core.MenuIconWOf)),
	}, opts)...)
	// Color does not reach the children, so the label takes the one given here.
	if token := control.ColorToken(""); token != "" {
		Color(token)(text)
	}
	return control
}

// selectListB is the open list: the panel that takes the arrows and Enter.
type selectListB struct {
	Linear
	state *SelectState
	items []string
	pick  func(ctx *core.Ctx, index int)
}

// FocusTarget is the list's own focus state in a NoSearch list, which has no
// field to hold the keyboard; nil in a searchable one, whose field does.
func (b *selectListB) FocusTarget() Focuser {
	if !b.state.NoSearch {
		return nil
	}
	return &b.state.list
}

func (*selectListB) KeepsTab() bool { return false }

// PreUpdate keeps the repeats of the Space that opened the list out of the
// search field.
func (b *selectListB) PreUpdate(_ *El, ctx *core.Ctx) {
	opened := b.state.open
	if opened == nil || !opened.bySpace {
		return
	}
	if ctx.In.Pressed(render.KeySpace) {
		opened.bySpace = false
		return
	}
	ctx.In.Typed = slices.DeleteFunc(slices.Clone(ctx.In.Typed), func(typed rune) bool { return typed == ' ' })
}

// Update moves the highlight with Up and Down and picks it with Enter. It runs
// after the search field, so it matches against what was just typed.
func (b *selectListB) Update(_ *El, ctx *core.Ctx) {
	opened := b.state.open
	if opened == nil {
		return
	}
	// a click beside the field must not give the keys to the app
	if b.state.NoSearch {
		b.state.list.Focused = true
	} else {
		b.state.Search.Focused = true
	}
	matches := matchingItems(b.items, b.state.Search.Text)
	moved := false
	for _, edit := range ctx.In.Edits {
		switch edit {
		case core.EditUp:
			opened.hot, moved = opened.hot-1, true
		case core.EditDown:
			opened.hot, moved = opened.hot+1, true
		}
	}
	opened.hot = max(min(opened.hot, len(matches)-1), 0)
	if moved {
		rowH := ctx.Sizes.Row
		top, shown := opened.hot*rowH, selectShown(ctx, len(matches))
		b.state.scroll.Y = max(min(b.state.scroll.Y, top), top+rowH-shown)
	}
	if ctx.In.Enter && !ctx.In.Ctrl && !ctx.In.Alt && !ctx.In.Shift && len(matches) > 0 {
		ctx.In.Enter = false
		ctx.Fired++
		b.pick(ctx, matches[opened.hot])
	}
}

// matchingItems are the indexes of the items holding search, case ignored.
func matchingItems(items []string, search string) []int {
	var matches []int
	search = strings.ToLower(search)
	for index, item := range items {
		if strings.Contains(strings.ToLower(item), search) {
			matches = append(matches, index)
		}
	}
	return matches
}

// SelectList is the open list of the Select with the same state and items, nil
// while it is closed: mount it in the window's root Stack, after the content,
// as PopupMenuLayer is. OnSelect runs with the index in items of the picked
// one; a click outside closes it. Only the rows in view are built. With
// state.NoSearch the list has no search field and holds the keyboard itself:
// the arrows and Enter work as before and typed text does nothing.
func SelectList(ctx *core.Ctx, state *SelectState, items []string, opts ...Option) Node {
	opened := state.open
	if opened == nil {
		return nil
	}
	matches := matchingItems(items, state.Search.Text)
	rowH, count := ctx.Sizes.Row, len(matches)
	listH := selectShown(ctx, count)
	var list *El
	pick := func(ctx *core.Ctx, index int) {
		state.Close()
		list.Select(index)
	}
	first := min(state.scroll.Y/rowH, count)
	last := min((state.scroll.Y+listH)/rowH+1, count)
	rows := []Item{Spacer(H(first * rowH))}
	for position := first; position < last; position++ {
		index := matches[position]
		rows = append(rows, ListRow(position == opened.hot, HOf(core.RowOf), PadXOf(core.MenuRowPadXOf), AlignItems(AlignCenter),
			OnClick(func() { pick(ctx, index) }),
			Text(items[index], Ellipsis(), Grow(1)),
		))
	}
	rows = append(rows, Spacer(H((count-last)*rowH)))
	body := Scroll(&state.scroll, H(listH), Col(rows...))
	if count == 0 && !state.NoSearch {
		body = Note("No matches", core.Muted, PadXOf(core.MenuRowPadXOf))
	}
	searched := func() { opened.hot, state.scroll.Y = 0, 0 }
	list = Custom(&selectListB{state: state, items: items, pick: pick}, With([]Item{
		W(max(opened.anchor.W, ctx.Sizes.MenuMinW)), PadOf(core.MenuPadOf), GapOf(core.TightGapOf), Bg(core.Bg), Control("menu"), Shadow(),
		FloatBelow(opened.anchor), Modal(), FocusScope(), OnDismiss(state.Close),
		If(!state.NoSearch, Field(&state.Search, HOf(core.RowOf), Bg(core.Sunken), Placeholder("Search"), OnChange(searched), TextMenu(&state.Search))),
		body,
	}, opts)...)
	return list
}
