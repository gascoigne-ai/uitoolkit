package widget

import (
	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// checkB is the checkbox, a box of one small line (ctx.Sizes.Checkbox): an
// accent square with a check when on, a plain outline when off.
type checkB struct {
	Base
	on bool
}

func (checkB) Measure(_ *El, ctx *core.Ctx, _ int) (int, int) {
	return ctx.Sizes.Checkbox, ctx.Sizes.Checkbox
}

// Update runs OnChange when the box is clicked; the caller owns the value.
func (checkB) Update(element *El, ctx *core.Ctx) {
	if ctx.In.Hit(element.Rect()) {
		ctx.Fired++
		element.Changed()
	}
}

func (b checkB) Draw(element *El, ctx *core.Ctx, dst render.Canvas) {
	r := element.Rect()
	side := ctx.Sizes.Checkbox
	box := core.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
	if element.IsDisabled() {
		drawDisabledCheckbox(ctx, dst, box, b.on)
		return
	}
	drawCheckbox(ctx, dst, box, b.on, ctx.Hovered(r))
}

// drawDisabledCheckbox is the box that cannot be changed: a Track fill with a
// BorderStrong outline, and a Faint check when on.
func drawDisabledCheckbox(ctx *core.Ctx, dst render.Canvas, box core.Rect, on bool) {
	track := ctx.Color(core.Track)
	ctx.FillStyled(dst, box, track, track, ctx.Radius("checkbox"))
	ctx.OutlineStyled(dst, box, ctx.Color(core.BorderStrong), ctx.Radius("checkbox"))
	if on {
		drawIconAt(ctx, dst, "check", box, core.Faint)
	}
}

// drawCheckbox draws a box of one small line (ctx.Sizes.Checkbox): an accent
// square with a check in AccentText when on, a plain outline when off (darker
// under the pointer).
func drawCheckbox(ctx *core.Ctx, dst render.Canvas, box core.Rect, on, hover bool) {
	if !on {
		edge := core.Rule
		if hover {
			edge = core.Muted
		}
		ctx.OutlineStyled(dst, box, ctx.Color(edge), ctx.Radius("checkbox"))
		return
	}
	accent := ctx.Color(core.Accent)
	ctx.FillStyled(dst, box, accent, accent, ctx.Radius("checkbox"))
	drawIconAt(ctx, dst, "check", box, core.AccentText)
}

// Checkbox is a square that shows an accent fill and a check when on.
// OnChange runs when it is clicked; the caller flips the value it passes in. It
// has no keyboard path: do not give it view.Focus, which would make a Tab stop
// with a ring where Enter and Space do not run OnChange.
func Checkbox(on bool, opts ...Option) *El {
	return Custom(checkB{on: on}, With(nil, opts)...)
}
