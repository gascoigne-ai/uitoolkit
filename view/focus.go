package view

import (
	"slices"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// FocusState is the keyboard focus of a control that has no state of its own,
// such as a button, a chip or a list row. The app owns one for each control it
// wants in the Tab order and passes it with Focus.
type FocusState struct{ Focused bool }

// HasFocus reports whether the control has the keyboard.
func (s *FocusState) HasFocus() bool { return s.Focused }

// SetFocus gives or takes the keyboard.
func (s *FocusState) SetFocus(on bool) { s.Focused = on }

// HasCaret is false: a focused control wakes no host to blink a caret.
func (s *FocusState) HasCaret() bool { return false }

// Focus makes the element one Tab stop with its focus in state: while focused
// it draws the focus ring, and Enter or Space runs its OnClick at its center.
// A click elsewhere takes the focus away; a click on the element does not give
// it. An element that takes focus by itself, such as a Field, ignores the
// option, and so does a nil state. Only OnClick runs from the keyboard, so it
// does not operate a control that reports through OnChange, such as
// widget.Checkbox or widget.Switch.
func Focus(state *FocusState) Option { return func(element *El) { element.focusState = state } }

// FocusGroup is Focus for a set of exclusive choices, such as a tab strip or a
// row of segment chips: the element's children that have an OnClick are the
// choices, so give one to every choice, the chosen one too. current is the
// index among the children of the chosen one, and OnSelect gets such an index. The group is one Tab stop. While it has the
// focus, Left and Up run its OnSelect with the previous child and Right and
// Down with the next one, wrapping at the ends and skipping disabled ones, and
// Enter or Space runs the OnClick of the current child. The ring is on the
// current child, or around the group when current names none.
func FocusGroup(state *FocusState, current int) Option {
	return func(element *El) {
		element.focusState, element.focusGroup, element.current = state, true, current
	}
}

// choice is what Enter clicks and the ring is on: the element itself, or a
// group's current child, nil when it names none.
func (e *El) choice() *El {
	if !e.focusGroup {
		return e
	}
	if e.current < 0 || e.current >= len(e.kids) || !e.kids[e.current].selectable() {
		return nil
	}
	return e.kids[e.current]
}

// selectable reports whether the element is a choice of its group that can be
// landed on: one with an OnClick, so a caption or a rule between the chips is
// not one.
func (e *El) selectable() bool { return e.onClick != nil && !e.hidden && !e.inert }

// arrowSteps is how far each arrow moves in a group.
var arrowSteps = map[core.Edit]int{core.EditLeft: -1, core.EditUp: -1, core.EditRight: 1, core.EditDown: 1}

// moveChoice runs a group's OnSelect for the first arrow of the frame.
func (e *El) moveChoice(ctx *core.Ctx) {
	if !e.focusGroup || e.onSelect == nil {
		return
	}
	for _, edit := range ctx.In.Edits {
		step := arrowSteps[edit]
		if step == 0 {
			continue
		}
		if index, ok := e.neighbour(step); ok {
			ctx.In.Consume(render.KeyArrowLeft, render.KeyArrowRight, render.KeyArrowUp, render.KeyArrowDown)
			ctx.Fired++
			e.onSelect(index)
		}
		return
	}
}

// neighbour is the selectable child step (1 or -1) away from the current one,
// wrapping. With no current one it is the first going on, the last going back.
func (e *El) neighbour(step int) (int, bool) {
	count, from := len(e.kids), e.current
	if from < 0 || from >= count {
		from = -1
		if step < 0 {
			from = count
		}
	}
	for offset := 1; offset <= count; offset++ {
		index := ((from+step*offset)%count + count) % count
		if e.kids[index].selectable() {
			return index, true
		}
	}
	return 0, false
}

// focusStateOwns reports whether the element's focus is the one in its
// FocusState.
func (e *El) focusStateOwns() bool { return e.focusState != nil && e.state() == Focuser(e.focusState) }

// keyboard is the input of an element focused through its FocusState, after its
// children had theirs. It acts only as the frame's owner: a handler that moves
// the focus must not have the same key run the next control too.
func (e *El) keyboard(ctx *core.Ctx) {
	if !e.focusStateOwns() || ctx.FocusOwner != Focuser(e.focusState) || !e.focusState.Focused {
		return
	}
	if ctx.In.Click && !ctx.In.Hit(e.rect) {
		e.focusState.Focused = false
		return
	}
	e.moveChoice(ctx)
	if ctx.In.Ctrl || ctx.In.Alt || !ctx.In.Enter && !ctx.In.Pressed(render.KeySpace) {
		return
	}
	target := e.choice()
	if target == nil || target.onClick == nil {
		return
	}
	consumeActivation(&ctx.In)
	ctx.Fired++
	rect := target.rect
	target.onClick(rect.X+rect.W/2, rect.Y+rect.H/2)
}

// consumeActivation removes Enter and Space from the input in both forms, for
// the elements that update after this one in the same container. view.Update
// gives the parents and the app the input as it was sampled, so the app gates
// its own keys with core.Ctx.KeyboardHeld.
func consumeActivation(in *core.Input) {
	in.Consume(render.KeyEnter, render.KeySpace)
	in.Typed = slices.DeleteFunc(slices.Clone(in.Typed), func(typed rune) bool { return typed == ' ' })
}

// drawFocusRing rings the element, or a group's current child inside the
// group's clip, while its FocusState has the focus.
func (e *El) drawFocusRing(ctx *core.Ctx, canvas render.Canvas, radius float64) {
	if e.inert || !e.focusStateOwns() || !e.focusState.Focused {
		return
	}
	target := e.choice()
	switch target {
	case nil:
		target = e
	case e:
	default:
		canvas, radius = e.kidsDst(ctx, canvas), ctx.Radius(target.control)
	}
	inset, rect := target.ringInset(ctx), target.rect
	rect = core.Rect{X: rect.X + inset.left, Y: rect.Y + inset.top, W: rect.W - inset.left - inset.right, H: rect.H - inset.top - inset.bottom}
	deepest := max(inset.left, inset.top, inset.right, inset.bottom)
	ctx.FocusRing(canvas, rect, max(radius-float64(deepest), 0))
}

// sides is a distance for each side of a rect.
type sides struct{ left, top, right, bottom int }

// ringInset is how far inside each side of the element its focus ring goes:
// past an outline or an edge in the ring's own color on that side, with one
// pixel between, or the two would read as one thicker line.
func (e *El) ringInset(ctx *core.Ctx) sides {
	ring := ctx.Color(core.AccentLine)
	border := e.border
	if border == "" {
		border = ctx.Th.Style(e.control).Border
	}
	outline := 0
	if border != "" && ctx.Color(border) == ring {
		outline = 2
	}
	edged := e.edgeTok != "" && ctx.Color(e.edgeTok) == ring
	inset := func(edge bool) int {
		if edged && edge {
			return max(e.edgeWidth(ctx)+1, outline)
		}
		return outline
	}
	return sides{left: inset(e.edgeLeft), top: inset(e.edgeTop), right: inset(e.edgeRight), bottom: inset(e.edgeBottom)}
}
