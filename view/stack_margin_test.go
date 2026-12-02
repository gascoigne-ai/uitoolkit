package view

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// A child that does not float fills the Stack's inner rect less its margins.
func TestStackPlacesAMarginedChildInsideItsMargins(t *testing.T) {
	child := box(MarginL(3), MarginT(5), MarginR(7), MarginB(9))
	Layout(testCtx(t), Stack(Pad(4), child), 100, 80)
	if want := (core.Rect{X: 7, Y: 9, W: 82, H: 58}); child.Rect() != want {
		t.Errorf("rect = %+v, want %+v", child.Rect(), want)
	}
}

// A Stack is as large as its largest child with that child's margins.
func TestStackMeasureAddsChildMargins(t *testing.T) {
	margined := func() *El { return box(W(40), H(20), Margin(6)) }
	bare := func() *El { return box(W(30), H(10)) }
	tests := []struct {
		name          string
		stack         *El
		width, height int
	}{
		{name: "margined child", stack: Stack(margined()), width: 52, height: 32},
		{name: "child without margins", stack: Stack(bare()), width: 30, height: 10},
		{name: "both", stack: Stack(margined(), bare()), width: 52, height: 32},
		{name: "padded", stack: Stack(Pad(4), margined(), bare()), width: 60, height: 40},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			Layout(testCtx(t), Col(AlignItems(AlignStart), test.stack), 400, 300)
			if got := test.stack.Rect(); got.W != test.width || got.H != test.height {
				t.Errorf("size = %dx%d, want %dx%d", got.W, got.H, test.width, test.height)
			}
		})
	}
}

// Margins wider than the Stack leave an empty rect, never a negative one, and
// negative margins enlarge the room, as for a floating child.
func TestStackMarginsLargerThanTheStackLeaveAnEmptyRect(t *testing.T) {
	tests := []struct {
		name   string
		margin Option
		want   core.Rect
	}{
		{name: "larger than the stack", margin: Margin(60), want: core.Rect{X: 60, Y: 60}},
		{name: "negative", margin: MarginL(-5), want: core.Rect{X: -5, W: 105, H: 80}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testCtx(t)
			child := box(test.margin)
			stack := Stack(child)
			Layout(ctx, stack, 100, 80)
			Draw(ctx, stack, rendertest.NewOffscreen(100, 80))
			if child.Rect() != test.want {
				t.Errorf("rect = %+v, want %+v", child.Rect(), test.want)
			}
			if w, h := stack.size(ctx, 100); w < 0 || h < 0 {
				t.Errorf("size = %dx%d, want it not negative", w, h)
			}
		})
	}
}

// A child's own size, bounds and alignment, and the Stack's AlignItems, do not
// apply in layout: it fills its margin box.
func TestStackChildStillFillsItsMarginBox(t *testing.T) {
	child := box(W(30), H(10), MaxW(20), AlignSelf(AlignCenter), Margin(4))
	Layout(testCtx(t), Stack(AlignItems(AlignStart), child), 100, 80)
	if want := (core.Rect{X: 4, Y: 4, W: 92, H: 72}); child.Rect() != want {
		t.Errorf("rect = %+v, want %+v", child.Rect(), want)
	}
}

// Pins the layout of children without margins.
func TestStackWithoutMarginsLaysOutAsBefore(t *testing.T) {
	tests := []struct {
		name      string
		items     []Item
		child     []Item
		wantStack core.Rect
		wantChild core.Rect
	}{
		{name: "fixed size", child: []Item{W(40), H(20)},
			wantStack: core.Rect{W: 40, H: 20}, wantChild: core.Rect{W: 40, H: 20}},
		{name: "padded", items: []Item{Pad(4)}, child: []Item{W(40), H(20)},
			wantStack: core.Rect{W: 48, H: 28}, wantChild: core.Rect{X: 4, Y: 4, W: 40, H: 20}},
		{name: "child stretched past its size", items: []Item{W(100), H(80), Pad(4)},
			child:     []Item{W(30), H(10), MaxW(20), AlignSelf(AlignCenter)},
			wantStack: core.Rect{W: 100, H: 80}, wantChild: core.Rect{X: 4, Y: 4, W: 92, H: 72}},
		{name: "padding larger than the stack", items: []Item{W(10), H(10), Pad(20)}, child: []Item{W(30), H(10)},
			wantStack: core.Rect{W: 10, H: 10}, wantChild: core.Rect{X: 20, Y: 20}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			child := box(test.child...)
			stack := Stack(append([]Item{child}, test.items...)...)
			Layout(testCtx(t), Col(AlignItems(AlignStart), stack), 400, 300)
			if stack.Rect() != test.wantStack {
				t.Errorf("stack = %+v, want %+v", stack.Rect(), test.wantStack)
			}
			if child.Rect() != test.wantChild {
				t.Errorf("child = %+v, want %+v", child.Rect(), test.wantChild)
			}
		})
	}
}
