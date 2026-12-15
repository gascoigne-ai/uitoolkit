package widget

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

func newNoSearchHarness(t *testing.T, items []string, selected int) *selectHarness {
	t.Helper()
	harness := newSelectHarness(t, items, selected)
	harness.state.NoSearch = true
	harness.build()
	return harness
}

// A list without search is the padded rows and nothing else: no search row, no
// gap, no search focus.
func TestSelectWithoutSearchHasOnlyTheRows(t *testing.T) {
	harness := newNoSearchHarness(t, []string{"a", "b", "c"}, 0)
	harness.open(t)
	sizes := harness.ctx.Sizes
	if got, want := harness.list.Rect().H, 2*sizes.MenuPad+3*sizes.Row; got != want {
		t.Errorf("list height %d, want %d: the rows and the padding", got, want)
	}
	if harness.state.Search.Focused {
		t.Error("the search field has the focus")
	}
	if got := labels(harness.list); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("list shows %q, want the rows", got)
	}
}

// Typed text does nothing, and the list keeps the keyboard from the app.
func TestSelectWithoutSearchIgnoresTypedText(t *testing.T) {
	harness := newNoSearchHarness(t, []string{"a", "b", "c"}, 0)
	harness.open(t)
	harness.frame(core.Input{Typed: []rune("b")})
	if got := labels(harness.list); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("list shows %q after typing, want every item", got)
	}
	if harness.state.Search.Text != "" {
		t.Errorf("search %q, want empty", harness.state.Search.Text)
	}
	if !harness.ctx.KeyboardHeld() {
		t.Error("KeyboardHeld false while the list is open")
	}
}

// The list, not the search field, owns the keyboard while it is open, through
// a click on its padding, and gives it back to the control on closing.
func TestSelectWithoutSearchOwnsTheKeyboard(t *testing.T) {
	harness := newNoSearchHarness(t, []string{"a", "b"}, 0)
	harness.open(t)
	harness.frame(core.Input{})
	list := harness.list.Rect()
	harness.frame(core.Input{X: list.X + 1, Y: list.Y + 1, Click: true})
	harness.frame(core.Input{})
	if !harness.ctx.KeyboardHeld() || harness.ctx.FocusOwner == Focuser(&harness.state.Search) {
		t.Errorf("KeyboardHeld %v, owner %T, want the list to hold the keyboard", harness.ctx.KeyboardHeld(), harness.ctx.FocusOwner)
	}
	for name, closeIt := range map[string]func(){
		"Close":         func() { harness.state.Close(); harness.build(); harness.frame(core.Input{}) },
		"outside click": func() { harness.frame(core.Input{X: 590, Y: 590, Click: true}) },
	} {
		again := newNoSearchHarness(t, []string{"a", "b"}, 0)
		again.open(t)
		again.frame(core.Input{})
		harness = again
		closeIt()
		harness.frame(core.Input{})
		if harness.state.IsOpen() || !harness.state.Focused || harness.ctx.FocusOwner != Focuser(&harness.state) {
			t.Errorf("%s: open=%v focused=%v owner %T, want the control to have the keyboard", name, harness.state.IsOpen(), harness.state.Focused, harness.ctx.FocusOwner)
		}
	}
}

// Down and Enter pick with no search field, and a held Space opens the list
// once and picks nothing.
func TestSelectWithoutSearchPicksAndHoldsSpace(t *testing.T) {
	harness := newNoSearchHarness(t, []string{"a", "b", "c"}, 1)
	harness.open(t)
	harness.frame(core.Input{Edits: []core.Edit{core.EditDown}})
	harness.frame(core.Input{Enter: true})
	if !slices.Equal(harness.picked, []int{2}) || harness.state.IsOpen() {
		t.Errorf("picked %v, open %v, want 2 and closed", harness.picked, harness.state.IsOpen())
	}
	press := core.Input{Typed: []rune(" "), Keys: []render.Key{render.KeySpace}}
	repeat := core.Input{Typed: []rune(" ")}
	held := newNoSearchHarness(t, []string{"a b", "c"}, 0)
	held.frame(core.Input{Tab: true})
	held.frame(press)
	held.frame(repeat)
	held.frame(repeat)
	if !held.state.IsOpen() || len(held.picked) != 0 || !slices.Equal(labels(held.list), []string{"a b", "c"}) {
		t.Errorf("open %v, picked %v, rows %q after a held Space", held.state.IsOpen(), held.picked, labels(held.list))
	}
}

// The closed control's label takes the color the app gives the Select.
func TestSelectLabelTakesTheAppsColor(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want core.Token
	}{
		{"default", nil, core.Text},
		{"colored", []Option{Color(core.Muted)}, core.Muted},
	}
	for _, test := range tests {
		control := Select(&SelectState{}, []string{"GET"}, 0, test.opts...)
		if got := control.Children()[0].ColorToken(core.Text); got != test.want {
			t.Errorf("%s: label color %q, want %q", test.name, got, test.want)
		}
	}
}
