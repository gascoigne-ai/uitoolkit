package widget

import (
	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// caretGlyph is the character the caret stands on: the rune at cursor, or a
// space at the end of the text and before a line break or tab, so the block
// still has a cell to cover and the underline a width.
func caretGlyph(runes []rune, cursor int) string {
	if cursor < 0 || cursor >= len(runes) || runes[cursor] == '\n' || runes[cursor] == '\t' {
		return " "
	}
	return string(runes[cursor])
}

// caretBlock is the block's rectangle: w wide at x, one text line high and
// centered in row (or the row's own height when it is shorter than a line).
func caretBlock(row core.Rect, posX, width, lineH int) core.Rect {
	height := min(lineH, row.H)
	return core.Rect{X: posX, Y: row.Y + (row.H-height)/2, W: width, H: height}
}

// caretStyle is how one shape is drawn: the part of the block it fills, and
// whether the character is drawn again on top of it.
type caretStyle struct {
	rect  func(block core.Rect, glyphW, thickness int) core.Rect
	glyph bool
}

// caretStyles is indexed by core.CaretShape.
var caretStyles = [...]caretStyle{
	core.CaretBlock:     {rect: wholeBlock, glyph: true},
	core.CaretBar:       {rect: barOf},
	core.CaretUnderline: {rect: underlineOf},
}

func wholeBlock(block core.Rect, _, _ int) core.Rect { return block }

func barOf(block core.Rect, _, thickness int) core.Rect {
	return core.Rect{X: block.X, Y: block.Y, W: thickness, H: block.H}
}

func underlineOf(block core.Rect, glyphW, thickness int) core.Rect {
	return core.Rect{X: block.X, Y: block.Y + block.H - thickness, W: glyphW, H: thickness}
}

// styleOf is the one lookup of caretStyles.
func styleOf(shape core.CaretShape) caretStyle {
	if int(shape) >= len(caretStyles) {
		return caretStyles[core.CaretBlock]
	}
	return caretStyles[shape]
}

// drawCaret paints the caret of ctx.Caret.Shape at posX in the accent color,
// sized for glyph; the block also redraws glyph on itself.
func drawCaret(ctx *core.Ctx, dst render.Canvas, face render.Face, glyph string, posX int, row core.Rect) {
	glyphW := ctx.Width(face, glyph)
	style := styleOf(ctx.Caret.Shape)
	ctx.Fill(dst, style.rect(caretBlock(row, posX, glyphW, ctx.LineH(face)), glyphW, ctx.Sizes.CaretW), ctx.Color(core.Accent))
	if style.glyph {
		ctx.TextMid(dst, face, glyph, posX, row, ctx.Color(core.AccentText))
	}
}

// editInput reports whether in types or edits in a focused text widget,
// whether or not that changes anything: Backspace in an empty field shows the
// caret too. Enter and Tab are the caller's: only an editor types them.
func editInput(in core.Input) bool {
	typed := !in.Ctrl && len(keepPrintable(in.Typed)) > 0 // Ctrl+letter is a shortcut, and Enter and Tab may be reported as typed
	return typed || len(in.Edits) > 0 || in.Undo || in.Redo || in.Paste || in.Cut || in.SelectAll
}

// settleCaret restarts ctx's blink when the caret is shown now and was not,
// moved, or acted is set, and records it for the next Update. Comparing with
// the last Update also catches a cursor moved between two of them.
//
// The text widgets call it themselves, at the end of their Update, rather than
// leaving the restart to the app: Input.RestartsCaret also answers for keys
// that touch no caret (F-keys, shortcuts) and for clicks elsewhere, and cannot
// see a cursor the app or a TextMenu moved. view cannot do it either, as it
// does not know which of its focusable elements draws a caret. Revisit when a
// third widget draws a caret, or two carets show at once: ctx holds one blink.
func (f *TextField) settleCaret(ctx *core.Ctx, acted bool) {
	seen := 0
	if f.Focused {
		seen = f.clamp(f.Cursor) + 1
	}
	if seen != 0 && (acted || seen != f.caretSeen) {
		ctx.RestartCaret()
	}
	f.caretSeen = seen
}
