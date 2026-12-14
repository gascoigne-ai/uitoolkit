package view

import "github.com/gascoigne-ai/uitoolkit/core"

// Disabled makes the element and everything inside it inactive: it runs no
// handler, takes no keyboard focus and does not light up under the pointer. A
// control (an element with a Control style) has its background, where it has
// one, filled with Track, and its style's outline drawn in BorderStrong; an
// outline set with Border stays, since it says something of the app's, such as
// which segment is selected. Text and icons are Faint. Its tooltip still shows,
// so it can say why. Use When for a condition.
func Disabled() Option { return func(element *El) { element.disabled = true } }

// IsDisabled reports whether the element or one above it is Disabled, as the
// last Layout saw the tree: what a component reads to draw its own inactive
// look. Its Update is not called while it is.
func (e *El) IsDisabled() bool { return e.inert }

// applyDisabled hands Disabled down to the subtree.
func applyDisabled(element *El, inherited bool) {
	element.inert = inherited || element.disabled
	for _, kid := range element.kids {
		applyDisabled(kid, element.inert)
	}
}

// blurSubtree takes the keyboard from everything in a disabled subtree, so a
// state the app marked focused does not keep its caret, or claim the focus
// when the element is enabled again.
func blurSubtree(element *El) {
	if element.focused() {
		element.setFocused(false)
	}
	for _, kid := range element.kids {
		blurSubtree(kid)
	}
}

// muteHover turns hover feedback off while a disabled element's behavior
// draws; the returned function restores it.
func (e *El) muteHover(ctx *core.Ctx) (restore func()) {
	was := ctx.HoverOff
	ctx.HoverOff = was || e.inert
	return func() { ctx.HoverOff = was }
}
