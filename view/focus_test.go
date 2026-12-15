package view

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// frame lays out root and gives it one frame of input.
func frame(ctx *core.Ctx, root *El, in core.Input) {
	Layout(ctx, root, 200, 40)
	ctx.In = in
	Update(ctx, root)
}

// An element with a focus state is a Tab stop, and Enter or Space runs its
// OnClick at its center.
func TestFocusedElementRunsOnClickOnEnterAndSpace(t *testing.T) {
	tests := []struct {
		name    string
		focused bool
		in      core.Input
		want    int
	}{
		{"enter", true, core.Input{Enter: true}, 1},
		{"space", true, core.Input{Typed: []rune{' '}, Keys: []render.Key{render.KeySpace}}, 1},
		{"space held, the system repeating it", true, core.Input{Typed: []rune{' '}}, 0},
		{"another key", true, core.Input{Typed: []rune{'a'}}, 0},
		{"ctrl+enter", true, core.Input{Enter: true, Ctrl: true}, 0},
		{"not focused", false, core.Input{Enter: true}, 0},
	}
	for _, test := range tests {
		state := &FocusState{Focused: test.focused}
		var ran, atX, atY int
		root := Row(box(W(20), Focus(state), OnClickAt(func(posX, posY int) { ran, atX, atY = ran+1, posX, posY })))
		frame(testCtx(t), root, test.in)
		if ran != test.want {
			t.Errorf("%s: ran %d times, want %d", test.name, ran, test.want)
		}
		if test.want > 0 && (atX != 10 || atY != 20) {
			t.Errorf("%s: clicked at %d,%d, want the center 10,20", test.name, atX, atY)
		}
	}
}

func TestTabReachesAnElementWithAFocusState(t *testing.T) {
	first, second := &FocusState{}, &FocusState{}
	root := Row(box(W(20), Focus(first)), box(W(20), Focus(nil)), box(W(20), Focus(second)))
	ctx := testCtx(t)
	for _, want := range []*FocusState{first, second, first} {
		frame(ctx, root, core.Input{Tab: true})
		if ctx.FocusOwner != nil && ctx.FocusOwner != Focuser(first) && ctx.FocusOwner != Focuser(second) {
			t.Fatalf("owner %v is neither state", ctx.FocusOwner)
		}
		if !want.Focused {
			t.Fatalf("Tab: first=%v second=%v", first.Focused, second.Focused)
		}
	}
}

// One key press runs one control: a handler that moves the focus to another
// control must not have the same Enter run that one too.
func TestOneEnterRunsOneControl(t *testing.T) {
	first, second := &FocusState{Focused: true}, &FocusState{}
	ran := 0
	root := Col(
		Row(box(W(20), H(20), Focus(second), OnClick(func() { ran += 10 }))),
		Row(box(W(20), H(20), Focus(first), OnClick(func() { ran++; second.Focused = true }))),
	)
	frame(testCtx(t), root, core.Input{Enter: true})
	if ran != 1 {
		t.Errorf("handlers added %d, want only the focused one (1)", ran)
	}
}

// A click elsewhere takes the focus away, a click on the control neither gives
// nor takes it, and focus the click's own handler asks for survives.
func TestClickAndFocusState(t *testing.T) {
	tests := []struct {
		name    string
		focused bool
		posX    int
		want    bool
	}{
		{"on the control", true, 10, true},
		{"on the control without focus", false, 10, false},
		{"elsewhere", true, 150, false},
		{"elsewhere, asking for it", false, 30, true},
	}
	for _, test := range tests {
		state := &FocusState{Focused: test.focused}
		root := Row(box(W(20), H(20), Focus(state), OnClick(func() {})), box(W(20), H(20), OnClick(func() { state.Focused = true })))
		ctx := testCtx(t)
		frame(ctx, root, core.Input{})
		frame(ctx, root, core.Input{X: test.posX, Y: 10, Click: true})
		frame(ctx, root, core.Input{})
		if state.Focused != test.want {
			t.Errorf("%s: focused %v, want %v", test.name, state.Focused, test.want)
		}
	}
}

func TestDisabledElementIgnoresItsFocusState(t *testing.T) {
	state := &FocusState{Focused: true}
	ran := 0
	root := Row(box(W(20), H(20), Disabled(), Focus(state), OnClick(func() { ran++ })))
	frame(testCtx(t), root, core.Input{Enter: true})
	if ran != 0 || state.Focused {
		t.Errorf("ran %d, focused %v, want neither", ran, state.Focused)
	}
}

// The ring is inside the control, past an outline or tab edges in the ring's
// own color with a pixel between, so the two do not merge into one.
func TestFocusRingClearsAnOutlineInItsColor(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		ring render.Box
	}{
		{"plain", []Option{Bg(core.Sunken)}, render.Box{X1: 40, Y1: 20}},
		{"other outline", []Option{Bg(core.Sunken), Border(core.BorderStrong)}, render.Box{X1: 40, Y1: 20}},
		{"selected chip", []Option{Control("button"), Bg(core.AccentSoft), Border(core.AccentLine)}, render.Box{X0: 2, Y0: 2, X1: 38, Y1: 18}},
		{"primary", []Option{Control("primary"), Bg(core.Accent)}, render.Box{X0: 2, Y0: 2, X1: 38, Y1: 18}},
		{"top edge only", []Option{Bg(core.Bg), EdgeT(core.AccentLine)}, render.Box{Y0: 3, X1: 40, Y1: 20}},
		{"thick top edge", []Option{Bg(core.Bg), EdgeT(core.AccentLine), EdgeWidthOf(core.TabEdgeWOf)}, render.Box{Y0: 4, X1: 40, Y1: 20}},
		{"three edges", []Option{Bg(core.Bg), EdgeT(core.AccentLine), EdgeL(core.AccentLine), EdgeR(core.AccentLine)}, render.Box{X0: 3, Y0: 3, X1: 37, Y1: 20}},
	}
	for _, test := range tests {
		items := []Item{W(40), H(20), Focus(&FocusState{Focused: true})}
		single := box(With(items, test.opts)...)
		// The same element as the current choice of a group: the outline is the
		// choice's, not the group's.
		grouped := Row(FocusGroup(&FocusState{Focused: true}, 0), box(With([]Item{W(40), H(20), OnClick(func() {})}, test.opts)...))
		for where, root := range map[string]*El{"alone": Row(single), "in a group": grouped} {
			ctx := testCtx(t)
			Layout(ctx, root, 40, 20)
			canvas := rendertest.NewCanvas(40, 20)
			Draw(ctx, root, canvas)
			want := []render.Box{test.ring}
			if got := ringBoxes(ctx, canvas); !slices.Equal(got, want) {
				t.Errorf("%s %s: rings at %v, want %v", test.name, where, got, want)
			}
		}
	}
}

// ringBoxes are the boxes of the two-pixel accent strokes, which only a focus
// ring draws.
func ringBoxes(ctx *core.Ctx, canvas *rendertest.Canvas) []render.Box {
	var boxes []render.Box
	for _, op := range canvas.Ops() {
		switch stroke := op.(type) {
		case rendertest.StrokeRect:
			if stroke.Width == 2 && stroke.Color == ctx.Color(core.AccentLine) {
				boxes = append(boxes, stroke.Box)
			}
		case rendertest.StrokeRoundRect:
			if stroke.Width == 2 && stroke.Color == ctx.Color(core.AccentLine) {
				boxes = append(boxes, stroke.Box)
			}
		}
	}
	return boxes
}

func TestDumpShowsAFocusState(t *testing.T) {
	if got := Dump(box(Focus(&FocusState{}))); got != "plain focus=true\n" {
		t.Errorf("dump %q", got)
	}
}

// After every view.Update, KeyboardHeld says whether the next keys go to a
// control, so an app can keep its own plain keys out of the way.
func TestKeyboardHeldFollowsTheFocus(t *testing.T) {
	first, second := &FocusState{}, &FocusState{}
	root := Row(box(W(20), H(20), Focus(first), OnClick(func() { second.Focused = true })), box(W(20), H(20), Focus(second), OnClick(func() {})))
	ctx := testCtx(t)
	steps := []struct {
		name string
		in   core.Input
		want bool
	}{
		{"nothing focused", core.Input{}, false},
		{"the frame Tab moves to a control", core.Input{Tab: true}, true},
		{"the frame a handler moves the focus", core.Input{Enter: true}, true},
		{"the frame after", core.Input{}, true},
		{"a click away", core.Input{X: 150, Y: 10, Click: true}, false},
	}
	for _, step := range steps {
		frame(ctx, root, step.in)
		if got := ctx.KeyboardHeld(); got != step.want {
			t.Errorf("%s: KeyboardHeld %v, want %v", step.name, got, step.want)
		}
	}
}

func TestTabAndEnterInOneFrameDoNotClickTheControlTabReaches(t *testing.T) {
	ran := 0
	root := Row(box(W(20), H(20), Focus(&FocusState{Focused: true})), box(W(20), H(20), Focus(&FocusState{}), OnClick(func() { ran++ })))
	frame(testCtx(t), root, core.Input{Tab: true, Enter: true})
	if ran != 0 {
		t.Errorf("ran %d times, want 0", ran)
	}
}
