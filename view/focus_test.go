package view

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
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
		{"space", true, core.Input{Typed: []rune{' '}}, 1},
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

// The ring is inside the control. On an accent fill it takes the accent text
// color, since a ring in the accent would not show.
func TestFocusRingOfAnElement(t *testing.T) {
	tests := []struct {
		name string
		fill core.Token
		want core.Token
	}{
		{"plain", core.Sunken, core.AccentLine},
		{"accent fill", core.Accent, core.AccentText},
	}
	for _, test := range tests {
		ctx := testCtx(t)
		root := Row(box(W(20), H(20), Bg(test.fill), Focus(&FocusState{Focused: true})))
		Layout(ctx, root, 100, 20)
		canvas := rendertest.NewCanvas(100, 20)
		Draw(ctx, root, canvas)
		var widths []float32
		for _, op := range canvas.Ops() {
			if stroke, ok := op.(rendertest.StrokeRect); ok && stroke.Color == ctx.Color(test.want) {
				widths = append(widths, stroke.Width)
			}
		}
		if !slices.Equal(widths, []float32{2}) {
			t.Errorf("%s: rings %v, want one of 2 in %s: %+v", test.name, widths, test.want, canvas.Ops())
		}
	}
}

func TestDumpShowsAFocusState(t *testing.T) {
	if got := Dump(box(Focus(&FocusState{}))); got != "plain focus=true\n" {
		t.Errorf("dump %q", got)
	}
}
