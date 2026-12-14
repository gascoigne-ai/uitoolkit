package widget

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// selectHarness is a window holding one Select and its list, rebuilt and laid
// out for every frame of input, as an app does.
type selectHarness struct {
	ctx      *core.Ctx
	state    SelectState
	items    []string
	selected int
	picked   []int
	control  *El
	list     Node
	root     *El
}

func newSelectHarness(t *testing.T, items []string, selected int) *selectHarness {
	t.Helper()
	harness := &selectHarness{ctx: testCtx(t), items: items, selected: selected}
	harness.build()
	return harness
}

func (h *selectHarness) build() {
	h.control = Select(&h.state, h.items, h.selected, W(200))
	h.list = SelectList(h.ctx, &h.state, h.items, OnSelect(func(index int) { h.picked = append(h.picked, index) }))
	h.root = Stack(Col(Row(h.control)), h.list)
	Layout(h.ctx, h.root, 600, 600)
}

// frame delivers one frame of input and builds the next view.
func (h *selectHarness) frame(input core.Input) {
	h.ctx.In = input
	Update(h.ctx, h.root)
	h.build()
}

func (h *selectHarness) open(t *testing.T) {
	t.Helper()
	box := h.control.Rect()
	h.frame(core.Input{X: box.X + 5, Y: box.Y + 5, Click: true})
	if !h.state.IsOpen() || h.list == nil {
		t.Fatal("a click did not open the list")
	}
}

// labels are the texts of the tree, in order.
func labels(node *El) []string {
	var found []string
	for _, line := range dumpLines(node) {
		var text string
		if _, err := fmt.Sscanf(line, "textB text=%q", &text); err == nil {
			found = append(found, text)
		}
	}
	return found
}

func dumpLines(node *El) []string {
	var lines []string
	for _, line := range splitLines(Dump(node)) {
		lines = append(lines, trimLeft(line))
	}
	return lines
}

func splitLines(text string) []string { return strings.Split(text, "\n") }
func trimLeft(text string) string     { return strings.TrimLeft(text, " ") }

// The closed control is a field-styled row showing the chosen item and a
// chevron, a row high.
func TestSelectShowsTheChosenItem(t *testing.T) {
	harness := newSelectHarness(t, []string{"GET", "POST"}, 1)
	hasProps(t, harness.control, "control=field", "bg=sunken")
	if got := labels(harness.control); !slices.Equal(got, []string{"POST"}) {
		t.Errorf("control shows %q, want the chosen item", got)
	}
	if got := harness.control.Rect().H; got != harness.ctx.Sizes.Row {
		t.Errorf("height %d, want rowH %d", got, harness.ctx.Sizes.Row)
	}
	if harness.list != nil {
		t.Error("the list is mounted while closed")
	}
}

// Typing narrows the list and Enter picks the first match, by its index in
// the items; the list closes and the control keeps the keyboard.
func TestSelectFiltersAndPicksWithEnter(t *testing.T) {
	harness := newSelectHarness(t, []string{"alpha", "beta", "gamma", "delta"}, 0)
	harness.open(t)
	harness.frame(core.Input{Typed: []rune("TA")})
	if got := labels(harness.list); !slices.Equal(got, []string{"beta", "delta"}) {
		t.Fatalf("list shows %q, want the matches", got)
	}
	harness.frame(core.Input{Enter: true})
	if !slices.Equal(harness.picked, []int{1}) {
		t.Errorf("picked %v, want the index of beta", harness.picked)
	}
	if harness.state.IsOpen() || harness.list != nil {
		t.Error("the list stays open after a pick")
	}
	harness.frame(core.Input{})
	if !harness.state.Focused {
		t.Error("the control lost the keyboard after a pick")
	}
}

// Up and Down move the highlight from the chosen item, stopping at the ends.
func TestSelectMovesWithArrows(t *testing.T) {
	tests := []struct {
		name  string
		moves []core.Edit
		want  int
	}{
		{"starts on the chosen item", nil, 1},
		{"down", []core.Edit{core.EditDown}, 2},
		{"up", []core.Edit{core.EditUp}, 0},
		{"stops at the last", []core.Edit{core.EditDown, core.EditDown, core.EditDown}, 2},
		{"stops at the first", []core.Edit{core.EditUp, core.EditUp}, 0},
	}
	for _, test := range tests {
		harness := newSelectHarness(t, []string{"a", "b", "c"}, 1)
		harness.open(t)
		for _, move := range test.moves {
			harness.frame(core.Input{Edits: []core.Edit{move}})
		}
		harness.frame(core.Input{Enter: true})
		if !slices.Equal(harness.picked, []int{test.want}) {
			t.Errorf("%s: picked %v, want %d", test.name, harness.picked, test.want)
		}
	}
}

// Tab reaches the control, and Enter or Space opens it.
func TestSelectOpensFromTheKeyboard(t *testing.T) {
	tests := []struct {
		name  string
		input core.Input
	}{
		{"enter", core.Input{Enter: true}},
		{"space", core.Input{Typed: []rune(" "), Keys: []render.Key{render.KeySpace}}},
	}
	for _, test := range tests {
		harness := newSelectHarness(t, []string{"a", "b"}, 0)
		harness.frame(core.Input{Tab: true})
		if !harness.state.Focused {
			t.Fatalf("%s: Tab did not focus the control", test.name)
		}
		harness.frame(test.input)
		if !harness.state.IsOpen() {
			t.Errorf("%s: the list did not open", test.name)
		}
		if got := labels(harness.list); !slices.Equal(got, []string{"a", "b"}) {
			t.Errorf("%s: list shows %q, want every item: the key that opened it is not typed into the search", test.name, got)
		}
	}
}

// A click on a row picks it; a click outside closes without picking.
func TestSelectPicksByClickAndClosesOutside(t *testing.T) {
	harness := newSelectHarness(t, []string{"a", "b", "c"}, 0)
	harness.open(t)
	harness.frame(core.Input{X: 590, Y: 590, Click: true})
	if harness.state.IsOpen() || len(harness.picked) != 0 {
		t.Fatalf("open=%v picked=%v after a click outside", harness.state.IsOpen(), harness.picked)
	}
	harness.open(t)
	var row *El
	var find func(*El)
	find = func(element *El) {
		if element.ControlName() == "row" && slices.Equal(labels(element), []string{"c"}) {
			row = element
		}
		for _, kid := range element.Children() {
			find(kid)
		}
	}
	find(harness.list)
	if row == nil {
		t.Fatal("no row for c")
	}
	harness.frame(core.Input{X: row.Rect().X + 5, Y: row.Rect().Y + 5, Click: true})
	if !slices.Equal(harness.picked, []int{2}) {
		t.Errorf("picked %v, want 2", harness.picked)
	}
}

// A long list builds only the rows in view and opens on the chosen item.
func TestSelectBuildsOnlyTheRowsInView(t *testing.T) {
	items := make([]string, 500)
	for i := range items {
		items[i] = fmt.Sprintf("item %d", i)
	}
	harness := newSelectHarness(t, items, 300)
	harness.open(t)
	shown := labels(harness.list)
	if len(shown) > 15 || !slices.Contains(shown, "item 300") {
		t.Errorf("%d rows built, holding the chosen item: %v", len(shown), slices.Contains(shown, "item 300"))
	}
}

// A held Space repeats as typed spaces with no key press. Only the press opens
// the list, and the repeats that follow are not typed into its search.
func TestHeldSpaceOpensOnceAndTypesNothing(t *testing.T) {
	press := core.Input{Typed: []rune(" "), Keys: []render.Key{render.KeySpace}}
	repeat := core.Input{Typed: []rune(" ")}
	harness := newSelectHarness(t, []string{"a b", "c"}, 0)
	harness.frame(core.Input{Tab: true})
	harness.frame(repeat)
	if harness.state.IsOpen() {
		t.Fatal("a repeat opened the list")
	}
	harness.frame(press)
	harness.frame(repeat)
	harness.frame(repeat)
	if got := harness.state.Search.Text; got != "" {
		t.Fatalf("search %q after holding the key that opened the list, want empty", got)
	}
	harness.frame(press)
	harness.frame(repeat)
	if got := harness.state.Search.Text; got != "  " {
		t.Errorf("search %q after pressing Space again and holding it, want two spaces", got)
	}
}

// The open list holds the keyboard from the frame that opens it, through a
// click beside its search field, and the control keeps it after a pick.
func TestSelectHoldsTheKeyboard(t *testing.T) {
	harness := newSelectHarness(t, []string{"a", "b"}, 0)
	harness.open(t)
	check := func(when string) {
		t.Helper()
		if !harness.ctx.KeyboardHeld() {
			t.Errorf("%s: KeyboardHeld false", when)
		}
	}
	check("the frame the list opens")
	harness.frame(core.Input{})
	list := harness.list.Rect()
	harness.frame(core.Input{X: list.X + 1, Y: list.Y + 1, Click: true})
	check("a click on the list's padding")
	harness.frame(core.Input{})
	check("the frame after it")
	harness.frame(core.Input{Enter: true})
	check("the frame of a pick")
}

// Ctrl and Alt chords are the app's, so none of them opens the list.
func TestSelectIgnoresChords(t *testing.T) {
	space := core.Input{Typed: []rune(" "), Keys: []render.Key{render.KeySpace}}
	ctrlSpace, altSpace := space, space
	ctrlSpace.Ctrl, altSpace.Alt = true, true
	for name, chord := range map[string]core.Input{
		"ctrl+enter": {Enter: true, Ctrl: true}, "alt+enter": {Enter: true, Alt: true},
		"ctrl+space": ctrlSpace, "alt+space": altSpace,
	} {
		harness := newSelectHarness(t, []string{"a"}, 0)
		harness.frame(core.Input{Tab: true})
		harness.frame(chord)
		if harness.state.IsOpen() {
			t.Errorf("%s opened the list", name)
		}
	}
}

// The Enter that makes a handler move the focus to a Select is not the
// Select's: it opens from the next press on.
func TestSelectOpensOnlyWhileItOwnsTheKeyboard(t *testing.T) {
	ctx := testCtx(t)
	state, other := &SelectState{}, &FocusState{Focused: true}
	root := Col(
		Row(Select(state, []string{"a"}, 0, W(200))),
		Row(Button("Jump", Focus(other), OnClick(func() { state.Focused = true }))),
	)
	Layout(ctx, root, 600, 600)
	ctx.In = core.Input{Enter: true}
	Update(ctx, root)
	if state.IsOpen() || !state.Focused {
		t.Errorf("open=%v focused=%v, want the focus moved and the list closed", state.IsOpen(), state.Focused)
	}
}

// Enter with a modifier is an app's shortcut, not a pick.
func TestSelectDoesNotPickOnModifiedEnter(t *testing.T) {
	for name, chord := range map[string]core.Input{
		"ctrl": {Enter: true, Ctrl: true}, "alt": {Enter: true, Alt: true}, "shift": {Enter: true, Shift: true},
	} {
		harness := newSelectHarness(t, []string{"a", "b"}, 0)
		harness.open(t)
		harness.frame(chord)
		if len(harness.picked) != 0 || !harness.state.IsOpen() {
			t.Errorf("%s+enter: picked %v, open %v", name, harness.picked, harness.state.IsOpen())
		}
	}
}

// Closing the list, by the app's Escape or a click outside, gives the keyboard
// back to the control. Close on a closed Select takes nothing.
func TestSelectCloseReturnsTheFocus(t *testing.T) {
	for name, close := range map[string]func(harness *selectHarness){
		"Close":         func(harness *selectHarness) { harness.state.Close(); harness.build(); harness.frame(core.Input{}) },
		"outside click": func(harness *selectHarness) { harness.frame(core.Input{X: 590, Y: 590, Click: true}) },
	} {
		harness := newSelectHarness(t, []string{"a"}, 0)
		harness.open(t)
		close(harness)
		harness.frame(core.Input{})
		if harness.state.IsOpen() || !harness.state.Focused || harness.state.Search.Focused {
			t.Errorf("%s: open=%v focused=%v search=%v", name, harness.state.IsOpen(), harness.state.Focused, harness.state.Search.Focused)
		}
	}
	closed := SelectState{}
	closed.Close()
	if closed.Focused {
		t.Error("Close on a closed Select took the focus")
	}
}

// The list opens below the control, and above it, clear of it, when there is
// no room below.
func TestSelectOpensAboveWhenThereIsNoRoomBelow(t *testing.T) {
	for name, above := range map[string]bool{"room below": false, "at the bottom": true} {
		ctx := testCtx(t)
		state := &SelectState{}
		items := []string{"a", "b", "c"}
		var control *El
		var list Node
		build := func() *El {
			control = Select(state, items, 0, W(200))
			list = SelectList(ctx, state, items)
			return Stack(Col(If(above, Spacer()), Row(control)), list)
		}
		root := build()
		Layout(ctx, root, 600, 400)
		box := control.Rect()
		ctx.In = core.Input{X: box.X + 5, Y: box.Y + 5, Click: true}
		Update(ctx, root)
		Layout(ctx, build(), 600, 400)
		box, panel := control.Rect(), list.Rect()
		if above && panel.Y+panel.H != box.Y {
			t.Errorf("%s: list ends at %d, control starts at %d", name, panel.Y+panel.H, box.Y)
		}
		if !above && panel.Y != box.Y+box.H {
			t.Errorf("%s: list starts at %d, control ends at %d", name, panel.Y, box.Y+box.H)
		}
	}
}

// A click whose handler hands the keyboard to a closed Select is a click
// outside it, and must not take the focus it just asked for.
func TestSelectKeepsTheFocusAClickAsksFor(t *testing.T) {
	ctx := testCtx(t)
	state := &SelectState{}
	root := Row(
		Select(state, []string{"a"}, 0, W(200)),
		Button("x", W(40), OnClick(func() { state.Focused = true })),
	)
	Layout(ctx, root, 600, 40)
	button := root.Children()[1].Rect()
	ctx.In = core.Input{X: button.X + 2, Y: button.Y + 2, Click: true}
	Update(ctx, root)
	ctx.In = core.Input{}
	Update(ctx, root)
	if !state.Focused {
		t.Error("the click that asked for the focus took it away")
	}
}
