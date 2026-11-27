package view_test

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/view"
)

// flowing is a leaf whose height depends on the width it is measured at, as
// wrapped content's does.
type flowing struct {
	view.Base
	measuredAt []int // every width asked: layout asks again at the final one
}

const flowingArea = 6000

func (f *flowing) Measure(_ *view.El, _ *core.Ctx, maxW int) (int, int) {
	f.measuredAt = append(f.measuredAt, maxW)
	return maxW, flowingArea / max(maxW, 1)
}

// Content was measured at the offered width and clamped to the bound only
// afterwards, so wrapped content came out shorter than it was drawn.
func TestContentIsMeasuredAtTheWidthItsParentIsBoundTo(t *testing.T) {
	const pad = 10
	leaf := &flowing{}
	box := view.Col(view.MaxW(100), view.Pad(pad), view.Custom(leaf))
	view.Layout(newCtx(t), view.Col(box), 400, 400)
	const want = 100 - 2*pad
	if !slices.Equal(leaf.measuredAt, []int{want}) {
		t.Errorf("measured at %v, want only %d", leaf.measuredAt, want)
	}
	if got := box.Rect().H; got != flowingArea/want+2*pad {
		t.Errorf("box height %d, want %d", got, flowingArea/want+2*pad)
	}
}

// MinW wider than the room is the width the element gets, so it is also the
// width its content is measured at.
func TestContentIsMeasuredAtAMinWiderThanTheRoom(t *testing.T) {
	leaf := &flowing{}
	box := view.Col(view.MinW(300), view.Custom(leaf))
	view.Layout(newCtx(t), view.Col(box), 100, 400)
	if !slices.Equal(leaf.measuredAt, []int{300}) {
		t.Errorf("measured at %v, want only 300", leaf.measuredAt)
	}
	if got := box.Rect().H; got != flowingArea/300 {
		t.Errorf("box height %d, want %d", got, flowingArea/300)
	}
}

// wantRect fails unless layout put the element at want.
func wantRect(t *testing.T, name string, element *view.El, want core.Rect) {
	t.Helper()
	if got := element.Rect(); got != want {
		t.Errorf("%s at %+v, want %+v", name, got, want)
	}
}

func wantMeasuredAt(t *testing.T, name string, leaf *flowing, want ...int) {
	t.Helper()
	if !slices.Equal(leaf.measuredAt, want) {
		t.Errorf("%s measured at %v, want %v", name, leaf.measuredAt, want)
	}
}

// A growing child of a Row was measured at the row's whole width, so wrapped
// content came out shorter than it was drawn and drew over what followed.
func TestAGrowingChildOfARowIsMeasuredAtItsShare(t *testing.T) {
	leaf := &flowing{}
	grower, next := view.Custom(leaf, view.Grow(1)), view.Col(view.H(10))
	view.Layout(newCtx(t), view.Col(view.Row(view.Col(view.W(100)), grower), next), 400, 400)
	wantMeasuredAt(t, "grower", leaf, 300)
	wantRect(t, "grower", grower, core.Rect{X: 100, W: 300, H: 20})
	wantRect(t, "next", next, core.Rect{Y: 20, W: 400, H: 10})
}

// A Col child with side margins was measured with the margins' room, so
// wrapped content came out shorter than it was drawn.
func TestAColChildWithSideMarginsIsMeasuredBetweenThem(t *testing.T) {
	leaf := &flowing{}
	child, next := view.Custom(leaf, view.MarginX(50)), view.Col(view.H(10))
	view.Layout(newCtx(t), view.Col(child, next), 400, 400)
	wantMeasuredAt(t, "child", leaf, 300)
	wantRect(t, "child", child, core.Rect{X: 50, W: 300, H: 20})
	wantRect(t, "next", next, core.Rect{Y: 20, W: 400, H: 10})
}

// A growing child with side margins was measured with neither its siblings'
// room nor its margins taken off.
func TestAGrowingChildWithSideMarginsIsMeasuredAtItsShareLessThem(t *testing.T) {
	leaf := &flowing{}
	grower := view.Custom(leaf, view.Grow(1), view.MarginX(25))
	view.Layout(newCtx(t), view.Col(view.Row(view.Col(view.W(100)), grower)), 400, 400)
	wantMeasuredAt(t, "grower", leaf, 250)
	wantRect(t, "grower", grower, core.Rect{X: 125, W: 250, H: 24})
}

// A Shrink child kept the height it measured at the whole width after the
// row had made it narrower.
func TestAShrunkChildOfARowIsMeasuredAgainAtItsNewWidth(t *testing.T) {
	leaf := &flowing{}
	shrunk, next := view.Custom(leaf, view.Shrink()), view.Col(view.H(10))
	view.Layout(newCtx(t), view.Col(view.Row(view.Col(view.W(100)), shrunk), next), 400, 400)
	wantMeasuredAt(t, "shrunk child", leaf, 400, 300)
	wantRect(t, "shrunk child", shrunk, core.Rect{X: 100, W: 300, H: 20})
	wantRect(t, "next", next, core.Rect{Y: 20, W: 400, H: 10})
}

// Two growing children were both measured at the row's whole width, so the
// row was lower than the taller of them.
func TestARowIsAsTallAsItsGrowingChildrenAtTheirShares(t *testing.T) {
	narrow, wide := &flowing{}, &flowing{}
	row := view.Row(view.Custom(narrow, view.Grow(1)), view.Custom(wide, view.Grow(2)))
	view.Layout(newCtx(t), view.Col(row), 400, 400)
	wantMeasuredAt(t, "first", narrow, 133)
	wantMeasuredAt(t, "second", wide, 267)
	wantRect(t, "row", row, core.Rect{W: 400, H: 45})
}

// A padded Stack measured its children with the padding's room, so it came
// out lower than the content it laid out inside the padding.
func TestAPaddedStackMeasuresItsChildrenAtItsInnerWidth(t *testing.T) {
	leaf := &flowing{}
	box := view.Stack(view.Pad(50), view.Custom(leaf))
	next := view.Col(view.H(10))
	view.Layout(newCtx(t), view.Col(box, next), 400, 400)
	wantMeasuredAt(t, "child", leaf, 300)
	wantRect(t, "stack", box, core.Rect{W: 400, H: 120})
	wantRect(t, "next", next, core.Rect{Y: 120, W: 400, H: 10})
}

// A Stack child with margins is measured between them, and the Stack makes
// room for them.
func TestAStackMeasuresAMarginedChildAtItsLaidOutWidth(t *testing.T) {
	leaf := &flowing{}
	child := view.Custom(leaf, view.Margin(50))
	box := view.Stack(child)
	next := view.Col(view.H(10))
	view.Layout(newCtx(t), view.Col(box, next), 400, 400)
	wantMeasuredAt(t, "child", leaf, 300)
	wantRect(t, "child", child, core.Rect{X: 50, Y: 50, W: 300, H: 20})
	wantRect(t, "stack", box, core.Rect{W: 400, H: 120})
	wantRect(t, "next", next, core.Rect{Y: 120, W: 400, H: 10})
}

// Nested growing rows pass each share down: the leaf is asked once, at the
// width it ends up with, however deep it is.
func TestADeeplyNestedGrowingChildIsMeasuredOnceAtItsFinalWidth(t *testing.T) {
	leaf := &flowing{}
	tree := view.Custom(leaf, view.Grow(1))
	for range 5 {
		tree = view.Row(view.Grow(1), view.Col(view.W(10)), tree)
	}
	view.Layout(newCtx(t), view.Row(view.Col(view.W(10)), tree), 300, 400)
	wantMeasuredAt(t, "leaf", leaf, 240)
}

// A row at its own width reported its growing child's width as measured at
// the whole room, so it came out wider than the room.
func TestARowReportsItsGrowingChildAtItsShare(t *testing.T) {
	row := view.Row(view.Col(view.W(100)), view.Custom(&flowing{}, view.Grow(1)))
	view.Layout(newCtx(t), view.Col(view.AlignItems(view.AlignStart), row), 400, 400)
	wantRect(t, "row", row, core.Rect{W: 400, H: 20})
}

// Pins the Optional rule while growing children are measured at their share:
// the drop still counts a growing child's natural width.
func TestARowDropsItsOptionalChildForAGrowingChildsNaturalWidth(t *testing.T) {
	optional := view.Col(view.W(100), view.Optional())
	grower := view.Custom(&flowing{}, view.Grow(1))
	view.Layout(newCtx(t), view.Col(view.Row(optional, grower)), 400, 400)
	wantRect(t, "optional child", optional, core.Rect{})
	wantRect(t, "grower", grower, core.Rect{W: 400, H: 15})
}

// A Col's measured size left out the Optional children the previous layout
// pass had dropped, though this pass had not decided on any.
func TestAColIsMeasuredWithTheChildrenAnEarlierPassDropped(t *testing.T) {
	inner := view.Col(view.Grow(1),
		view.Col(view.W(10), view.H(100)),
		view.Col(view.W(300), view.H(100), view.Optional()))
	root := view.Col(view.AlignItems(view.AlignStart), inner)
	ctx := newCtx(t)
	view.Layout(ctx, root, 400, 50) // too low for both: the wide one is dropped
	view.Layout(ctx, root, 400, 400)
	wantRect(t, "inner", inner, core.Rect{W: 300, H: 400})
}
