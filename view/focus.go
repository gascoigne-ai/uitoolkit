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
// option, and so does a nil state.
func Focus(state *FocusState) Option { return func(element *El) { element.focusState = state } }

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
	if ctx.In.Ctrl || ctx.In.Alt || !ctx.In.Enter && !slices.Contains(ctx.In.Typed, ' ') {
		return
	}
	if e.onClick == nil {
		return
	}
	consumeActivation(&ctx.In)
	ctx.Fired++
	e.onClick(e.rect.X+e.rect.W/2, e.rect.Y+e.rect.H/2)
}

// consumeActivation removes Enter and Space from the input in both forms.
func consumeActivation(in *core.Input) {
	in.Consume(render.KeyEnter, render.KeySpace)
	in.Typed = slices.DeleteFunc(slices.Clone(in.Typed), func(typed rune) bool { return typed == ' ' })
}

// drawFocusRing rings the element while its FocusState has the focus.
func (e *El) drawFocusRing(ctx *core.Ctx, canvas render.Canvas, radius float64) {
	if e.inert || !e.focusStateOwns() || !e.focusState.Focused {
		return
	}
	ctx.FocusRingOn(canvas, e.rect, radius, e.bg)
}
