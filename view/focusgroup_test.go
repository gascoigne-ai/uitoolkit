package view

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// group is a strip of four choices, the third disabled, that records what was
// selected and clicked.
func group(state *FocusState, current int, selected, clicked *[]int) *El {
	choice := func(index int, opts ...Option) *El {
		return box(W(20), H(20), OnClick(func() { *clicked = append(*clicked, index) }), When(index == 2, Disabled()))
	}
	return Row(FocusGroup(state, current), OnSelect(func(index int) { *selected = append(*selected, index) }),
		choice(0), choice(1), choice(2), choice(3))
}

// A group is one Tab stop whose arrows select the neighbour of the current
// choice, skipping disabled ones and wrapping at the ends.
func TestFocusGroupArrowsSelect(t *testing.T) {
	tests := []struct {
		name    string
		current int
		edit    core.Edit
		want    int
	}{
		{"right", 0, core.EditRight, 1},
		{"down", 0, core.EditDown, 1},
		{"left", 1, core.EditLeft, 0},
		{"up", 1, core.EditUp, 0},
		{"over a disabled one", 1, core.EditRight, 3},
		{"wraps forward", 3, core.EditRight, 0},
		{"wraps back", 0, core.EditLeft, 3},
		{"none current, forward", -1, core.EditRight, 0},
		{"none current, back", -1, core.EditLeft, 3},
		{"current past the end", 9, core.EditRight, 0},
	}
	for _, test := range tests {
		var selected, clicked []int
		root := Col(group(&FocusState{Focused: true}, test.current, &selected, &clicked))
		frame(testCtx(t), root, core.Input{Edits: []core.Edit{test.edit}})
		if !slices.Equal(selected, []int{test.want}) || clicked != nil {
			t.Errorf("%s: selected %v clicked %v, want %d selected", test.name, selected, clicked, test.want)
		}
	}
}

func TestFocusGroupEnterClicksTheCurrentChoice(t *testing.T) {
	for current, want := range map[int][]int{1: {1}, 2: nil, -1: nil, 9: nil} {
		var selected, clicked []int
		root := Col(group(&FocusState{Focused: true}, current, &selected, &clicked))
		frame(testCtx(t), root, core.Input{Enter: true})
		if !slices.Equal(clicked, want) || selected != nil {
			t.Errorf("current %d: clicked %v selected %v, want %v clicked", current, clicked, selected, want)
		}
	}
}

func TestFocusGroupIsOneTabStop(t *testing.T) {
	state, after := &FocusState{}, &FocusState{}
	var selected, clicked []int
	root := Col(group(state, 0, &selected, &clicked), box(H(20), Focus(after)))
	ctx := testCtx(t)
	frame(ctx, root, core.Input{Tab: true})
	if !state.Focused {
		t.Fatal("Tab did not reach the group")
	}
	frame(ctx, root, core.Input{Tab: true})
	if !after.Focused {
		t.Fatal("a second Tab did not leave the group")
	}
}

// The ring of a group is on its current choice, and around the whole group when
// no choice is current.
func TestFocusGroupRing(t *testing.T) {
	for current, want := range map[int]float32{1: 20, -1: 80} {
		var selected, clicked []int
		ctx := testCtx(t)
		row := group(&FocusState{Focused: true}, current, &selected, &clicked)
		root := Col(AlignItems(AlignStart), row)
		Layout(ctx, root, 200, 40)
		canvas := rendertest.NewCanvas(200, 40)
		Draw(ctx, root, canvas)
		var got []float32
		for _, op := range canvas.Ops() {
			if stroke, ok := op.(rendertest.StrokeRect); ok && stroke.Color == ctx.Color(core.AccentLine) {
				got = append(got, stroke.Box.X1-stroke.Box.X0)
			}
		}
		if !slices.Equal(got, []float32{want}) {
			t.Errorf("current %d: ring widths %v, want %v", current, got, want)
		}
	}
}

// A child without OnClick, such as a caption or a rule between chips, is not a
// choice: the arrows skip it and no ring goes on it.
func TestFocusGroupChoicesAreTheChildrenWithOnClick(t *testing.T) {
	var selected []int
	row := Row(FocusGroup(&FocusState{Focused: true}, 0), OnSelect(func(index int) { selected = append(selected, index) }),
		box(W(20), H(20), OnClick(func() {})), box(W(10), H(20)), box(W(20), H(20), OnClick(func() {})), box(W(10), H(20)))
	ctx := testCtx(t)
	for _, edit := range []core.Edit{core.EditRight, core.EditLeft} {
		frame(ctx, Col(row), core.Input{Edits: []core.Edit{edit}})
	}
	if !slices.Equal(selected, []int{2, 2}) {
		t.Errorf("selected %v, want child 2 both ways", selected)
	}
	captioned := Row(FocusGroup(&FocusState{Focused: true}, 1), box(W(20), H(20), OnClick(func() {})), box(W(10), H(20)))
	root := Col(AlignItems(AlignStart), captioned)
	Layout(ctx, root, 200, 40)
	canvas := rendertest.NewCanvas(200, 40)
	Draw(ctx, root, canvas)
	if got := ringBoxes(ctx, canvas); len(got) != 1 || got[0].X1 != 30 {
		t.Errorf("current is not a choice: rings at %v, want one around the group", got)
	}
}
