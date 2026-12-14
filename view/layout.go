package view

import (
	"slices"

	"github.com/gascoigne-ai/uitoolkit/core"
)

// plain is a behavior with no content of its own; its name is what Dump
// prints for a Spacer or a rule.
type plain struct{ Base }

// inner is the rect inside the padding.
func (e *El) inner() core.Rect {
	r := e.rect
	return core.Rect{
		X: r.X + e.padL, Y: r.Y + e.padT,
		W: max(r.W-e.padL-e.padR, 0), H: max(r.H-e.padT-e.padB, 0),
	}
}

// size is the element's wanted size: its fixed size where set, else
// what its behavior measures, within its bounds.
func (e *El) size(ctx *core.Ctx, maxW int) (w, h int) {
	w, h = e.measure(ctx, e.measureW(maxW))
	if e.w > 0 {
		w = e.w
	}
	if e.h > 0 {
		h = e.h
	}
	return e.clampSize(w, h)
}

// measureW is the width an element's content is measured at: its fixed W
// where set, else the offered width bounded by MinW and MaxW, so content
// that wraps is measured at the width it is laid out and drawn at.
func (e *El) measureW(offered int) int {
	if e.w > 0 {
		return e.w
	}
	w, _ := e.clampSize(offered, 0)
	return w
}

func (e *El) place(ctx *core.Ctx, bounds core.Rect) {
	e.rect = bounds
	e.b.Layout(e, ctx)
}

// flow lays children out along one axis: a Row (horizontal) or a Col.
type flow struct{ Linear }

func (l Linear) main(width, height int) int {
	if l.Horizontal {
		return width
	}
	return height
}

func (l Linear) cross(width, height int) int {
	if l.Horizontal {
		return height
	}
	return width
}

// Margins along the main axis (total and leading) and across it.
func (l Linear) marginMain(element *El) int {
	if l.Horizontal {
		return element.mL + element.mR
	}
	return element.mT + element.mB
}

func (l Linear) marginLead(element *El) int {
	if l.Horizontal {
		return element.mL
	}
	return element.mT
}

func (l Linear) marginCross(element *El) int {
	if l.Horizontal {
		return element.mT + element.mB
	}
	return element.mL + element.mR
}

func (l Linear) marginCrossLead(element *El) int {
	if l.Horizontal {
		return element.mT
	}
	return element.mL
}

// baseline is the distance from a child's top to its text baseline; a
// child that is not text has its bottom edge as baseline.
func (l Linear) baseline(element *El, ctx *core.Ctx, hugCross int) int {
	if _, isText := element.b.(textB); isText {
		return ctx.Ascent(element.face(ctx))
	}
	return hugCross
}

// Measure is the size of the children stacked along the axis, laid out
// within maxW. A Row is arranged as Layout arranges it, so its height is
// that of its children at the widths they end up with. The width it reports
// is what is left after the Optional drop and Shrink, each growing child
// counted at its natural width as measured at its share, not at the share:
// a Row at its own width is as wide as its content. With two or more
// wrapping growing children, a Row laid out at that sum shares it by their
// weights, not as measured; the sum is reported anyway, since fitting it
// would take a search. Revisit on a report of a grower drawing past its
// height.
func (l Linear) Measure(element *El, ctx *core.Ctx, maxW int) (int, int) {
	inW := max(maxW-element.padL-element.padR, 0)
	var arranged line
	if l.Horizontal {
		arranged = l.arrange(element, ctx, inW, inW)
	} else {
		arranged = line{slots: l.naturals(element, ctx, inW)}
	}
	var main, cross int
	for i, k := range element.kids {
		if arranged.leftOut(k) {
			continue
		}
		child := arranged.slots[i]
		if l.growing(k) {
			main += child.natural
		} else {
			main += child.outer
		}
		cross = max(cross, child.cross+l.marginCross(k))
	}
	above, below := l.baselines(element, ctx, arranged)
	cross = max(cross, above+below) // a baseline-aligned row is as tall as its lines stacked on one baseline
	main += max(arranged.count(element)-1, 0) * element.gap
	if l.Horizontal {
		return main + element.padL + element.padR, cross + element.padT + element.padB
	}
	return cross + element.padL + element.padR, main + element.padT + element.padB
}

// Layout places the children one after another along the axis, sharing
// the free space as Grow, Gap, AlignItems and JustifyContent say.
func (l Linear) Layout(element *El, ctx *core.Ctx) {
	in := element.inner()
	avail, crossAvail := l.main(in.W, in.H), l.cross(in.W, in.H)
	arranged := l.arrange(element, ctx, in.W, avail)
	for _, k := range element.kids {
		k.hidden = arranged.dropped && k.optional
	}

	pos, extra := l.main(in.X, in.Y), 0
	if !arranged.grows {
		pos, extra = l.justified(element, pos, arranged.free, arranged.count(element))
	}
	baseMax, baseBelow := l.baselines(element, ctx, arranged) // the line of baseline-aligned children
	lineTop := max((crossAvail-baseMax-baseBelow)/2, 0)       // the line is centered in the row

	for i, k := range element.kids {
		if arranged.leftOut(k) {
			k.rect = core.Rect{}
			continue
		}
		child := arranged.slots[i]
		crossSize, crossOff := l.crossPlacement(element, k, ctx, crossAvail, child.cross, baseMax, lineTop)
		k.place(ctx, l.rect(in, pos+l.marginLead(k), crossOff, child.outer-l.marginMain(k), crossSize))
		pos += child.outer + element.gap + extra
	}
}

// baselines is how far a Row's baseline-aligned line reaches above and below
// the baseline, 0 and 0 for any other element.
func (l Linear) baselines(element *El, ctx *core.Ctx, arranged line) (above, below int) {
	if element.alignItems != AlignBaseline || !l.Horizontal {
		return 0, 0
	}
	for i, k := range element.kids {
		if arranged.leftOut(k) {
			continue
		}
		height := arranged.slots[i].cross
		base := l.baseline(k, ctx, height)
		above, below = max(above, base), max(below, height-base)
	}
	return above, below
}

// slot is one child's room in a line. A floating or dropped child's slot is
// zero; any other's outer is at least its margins along the axis.
type slot struct {
	natural int // size along the axis as measured, margins included
	outer   int // size along the axis after the Optional drop, Shrink and Grow, margins included
	cross   int // size across the axis at the final size along it
}

// line is the children of a Row or Col arranged along its axis. It lives for
// one Measure or Layout call.
type line struct {
	slots   []slot // one per child, indexed like El.kids
	dropped bool   // the Optional children are left out
	grows   bool   // a child takes the free space
	free    int    // room along the axis left by the children that do not grow
}

// leftOut reports whether a child takes no room in the line. It does not read
// El.hidden, which holds what the last Layout dropped.
func (arranged line) leftOut(child *El) bool {
	return child.fl.on || arranged.dropped && child.optional
}

// count is how many of the element's children are in the line.
func (arranged line) count(element *El) int {
	n := 0
	for _, k := range element.kids {
		if !arranged.leftOut(k) {
			n++
		}
	}
	return n
}

// arrange sizes the children along the axis for an inner width of inW with
// avail room along the axis. Measure and Layout share it, so a Row's child is
// measured at the width it is laid out at. It writes no element state.
func (l Linear) arrange(element *El, ctx *core.Ctx, inW, avail int) line {
	arranged := line{slots: l.naturals(element, ctx, inW)}
	l.dropOptional(element, &arranged, avail)
	l.shrinkToFit(element, arranged, avail)
	l.shareFree(element, &arranged, avail)
	if l.Horizontal {
		l.measureFinalWidths(element, ctx, arranged)
	}
	return arranged
}

// offer is the width a child is offered in a parent of inner width inW: what
// its left and right margins leave.
func offer(child *El, inW int) int { return max(inW-child.mL-child.mR, 0) }

// naturals measures each child that does not float at the width it is
// offered. A Row's growing children are left for arrange to measure at their
// share, so each is measured at one width. The exception is a Row with an
// Optional child: the drop counts a growing child's natural width, so it is
// measured at the offer too. Should Optional ever count a growing child by its
// margins alone, as Shrink does, that measure can go.
func (l Linear) naturals(element *El, ctx *core.Ctx, inW int) []slot {
	atShare := l.Horizontal && !slices.ContainsFunc(element.kids, func(child *El) bool {
		return child.optional && !child.fl.on
	})
	slots := make([]slot, len(element.kids))
	for i, k := range element.kids {
		switch {
		case k.fl.on:
		case atShare && l.growing(k):
			slots[i].outer = l.marginMain(k)
		default:
			w, h := k.size(ctx, offer(k, inW))
			natural := l.main(w, h) + l.marginMain(k)
			slots[i] = slot{natural: natural, outer: natural, cross: l.cross(w, h)}
		}
	}
	return slots
}

// dropOptional leaves the Optional children out of the line when everything
// does not fit.
func (l Linear) dropOptional(element *El, arranged *line, avail int) {
	total := max(arranged.count(element)-1, 0) * element.gap
	for _, child := range arranged.slots {
		total += child.outer
	}
	if total <= avail {
		return
	}
	arranged.dropped = true
	for i, k := range element.kids {
		if k.optional {
			arranged.slots[i] = slot{}
		}
	}
}

// shareFree gives the room the other children leave to the growing ones, by
// their weights, the rounding remainder to the last.
func (l Linear) shareFree(element *El, arranged *line, avail int) {
	used, growSum, lastGrow := 0, 0.0, -1
	for i, k := range element.kids {
		switch {
		case arranged.leftOut(k):
		case l.growing(k):
			growSum += k.grow
			used += l.marginMain(k)
			lastGrow = i
		default:
			used += arranged.slots[i].outer
		}
	}
	arranged.grows = growSum > 0
	arranged.free = max(avail-used-max(arranged.count(element)-1, 0)*element.gap, 0)

	given := 0
	for i, k := range element.kids {
		if arranged.leftOut(k) || !l.growing(k) {
			continue
		}
		share := int(float64(arranged.free) * k.grow / growSum)
		given += share
		if i == lastGrow {
			share += arranged.free - given // rounding remainder
		}
		arranged.slots[i].outer = l.clampMain(k, share) + l.marginMain(k)
	}
}

// measureFinalWidths measures again each child of a Row whose width is not the
// one measured at the offer, a growing or a shrunk one, so that wrapping
// content gets the height it is drawn at.
func (l Linear) measureFinalWidths(element *El, ctx *core.Ctx, arranged line) {
	for i, k := range element.kids {
		child := &arranged.slots[i]
		grows := l.growing(k)
		if arranged.leftOut(k) || !grows && child.outer == child.natural {
			continue
		}
		w, h := k.size(ctx, child.outer-l.marginMain(k))
		child.cross = h
		if grows {
			child.natural = w + l.marginMain(k)
		}
	}
}

// growing reports whether a child takes a share of the free space.
func (l Linear) growing(element *El) bool {
	fixed := element.h
	if l.Horizontal {
		fixed = element.w
	}
	return fixed == 0 && element.grow > 0
}

func (l Linear) clampMain(element *El, size int) int {
	if l.Horizontal {
		w, _ := element.clampSize(size, 0)
		return w
	}
	_, h := element.clampSize(0, size)
	return h
}

// justified returns the start position and the extra space after each
// child for the container's JustifyContent.
func (l Linear) justified(element *El, pos, free, count int) (start, extra int) {
	switch element.justify {
	case JustifyCenter:
		return pos + free/2, 0
	case JustifyEnd:
		return pos + free, 0
	case JustifyBetween:
		if count > 1 {
			return pos, free / (count - 1)
		}
	case JustifyAround:
		if count > 0 {
			return pos + free/count/2, free / count
		}
	}
	return pos, 0
}

// crossPlacement is a child's size across the axis and its offset from
// the start of the container's inner area, margins excluded from the
// size and included in the offset by the caller.
func (l Linear) crossPlacement(element *El, child *El, ctx *core.Ctx, crossAvail, hug, baseMax, lineTop int) (size, off int) {
	avail := max(crossAvail-l.marginCross(child), 0)
	fixed := child.w
	if l.Horizontal {
		fixed = child.h
	}
	align := child.alignSelf
	if align == AlignDefault {
		align = element.alignItems
	}
	clamp := func(count int) int {
		if l.Horizontal {
			_, h := child.clampSize(0, count)
			return h
		}
		w, _ := child.clampSize(count, 0)
		return w
	}
	size = clamp(hug)
	switch align {
	case AlignStart:
	case AlignCenter:
		off = (avail - size) / 2
	case AlignEnd:
		off = avail - size
	case AlignBaseline:
		off = lineTop + baseMax - l.baseline(child, ctx, hug)
	case AlignStretch:
		if fixed == 0 {
			size = clamp(avail)
		}
	default: // AlignDefault: stretch; a fixed size is centered in a Row, left in a Col
		if fixed == 0 {
			size = clamp(avail)
		} else if l.Horizontal {
			off = (avail - size) / 2
		}
	}
	return size, l.marginCrossLead(child) + off
}

// rect builds a child's rect from its main-axis start and size and its
// cross-axis offset and size.
func (l Linear) rect(in core.Rect, mainPos, crossOff, mainSize, crossSize int) core.Rect {
	if l.Horizontal {
		return core.Rect{X: mainPos, Y: in.Y + crossOff, W: mainSize, H: crossSize}
	}
	return core.Rect{X: in.X + crossOff, Y: mainPos, W: crossSize, H: mainSize}
}

// shrinkToFit takes what the children overflow the row by from its Shrink
// children, first to last, each down to its minimum size along the axis.
// A row that fits is left as it is.
func (l Linear) shrinkToFit(element *El, arranged line, avail int) {
	used := max(arranged.count(element)-1, 0) * element.gap
	for i, k := range element.kids {
		switch {
		case arranged.leftOut(k):
		case l.growing(k):
			used += l.marginMain(k)
		default:
			used += arranged.slots[i].outer
		}
	}
	over := used - avail
	for i, k := range element.kids {
		if over <= 0 {
			return
		}
		if !k.shrink || arranged.leftOut(k) || l.growing(k) {
			continue
		}
		give := min(arranged.slots[i].outer-l.marginMain(k)-l.minMain(k), over)
		if give > 0 {
			arranged.slots[i].outer -= give
			over -= give
		}
	}
}

// minMain is a child's MinW in a Row, its MinH in a Col.
func (l Linear) minMain(element *El) int {
	if l.Horizontal {
		return element.minW
	}
	return element.minH
}

// stack layers its children over each other. A child that does not float
// fills the inner rect less its margins: it is stretched on both axes, and its
// AlignSelf, the stack's AlignItems and its own W, H, MinW, MaxW, MinH and
// MaxH do not apply in layout (Measure counts its own size). A child that
// should keep its size or position floats (FloatCenter, FloatTR, FloatAt).
type stack struct{ Base }

func (stack) Measure(element *El, ctx *core.Ctx, maxW int) (int, int) {
	inW := max(maxW-element.padL-element.padR, 0)
	var w, h int
	for _, k := range element.kids {
		if k.fl.on {
			continue
		}
		kw, kh := k.size(ctx, offer(k, inW))
		w, h = max(w, kw+k.mL+k.mR), max(h, kh+k.mT+k.mB)
	}
	return w + element.padL + element.padR, h + element.padT + element.padB
}

func (stack) Layout(element *El, ctx *core.Ctx) {
	in := element.inner()
	for _, k := range element.kids {
		if !k.fl.on {
			k.place(ctx, marginRoom(k, in))
			continue
		}
		room := marginRoom(k, in)
		w, h := k.size(ctx, room.W)
		w, h = min(w, room.W), min(h, room.H)
		k.place(ctx, floatRect(k, room, w, h))
	}
}

// marginRoom is the stack's inner rect less a child's margins, never of a
// negative size: what a child that does not float fills, and where a floating
// one may be.
func marginRoom(element *El, in core.Rect) core.Rect {
	return core.Rect{
		X: in.X + element.mL, Y: in.Y + element.mT,
		W: max(in.W-element.mL-element.mR, 0), H: max(in.H-element.mT-element.mB, 0),
	}
}

// Row lays its children out left to right.
func Row(items ...Item) *El { return newEl(flow{Linear{Horizontal: true}}, items) }

// Col lays its children out top to bottom.
func Col(items ...Item) *El { return newEl(flow{}, items) }

// Stack layers its children; use Float on the ones that should hover
// over the rest, such as a menu. Every other child fills the Stack less its
// margins, whatever its own size, bounds or alignment; float one that should
// keep its size or position (FloatCenter, FloatTR, FloatAt).
func Stack(items ...Item) *El { return newEl(stack{}, items) }

// Spacer is an empty element that takes all the free space, pushing its
// neighbours apart.
func Spacer(opts ...Option) *El { return newEl(plain{}, With([]Item{Grow(1)}, opts)) }

// HRule is a one-pixel horizontal line in the border color; options
// override that look (a margin, another color).
func HRule(opts ...Option) *El { return newEl(plain{}, With([]Item{H(1), Bg(core.Border)}, opts)) }

// VRule is a one-pixel vertical line in the border color; options
// override that look.
func VRule(opts ...Option) *El { return newEl(plain{}, With([]Item{W(1), Bg(core.Border)}, opts)) }

// VRuleInset is a vertical line shortened by inset pixels at both ends,
// for dividing the chips of a bar. The options apply to the box that
// holds the line.
func VRuleInset(inset int, opts ...Option) *El {
	return Row(With([]Item{W(1), PadY(inset), VRule()}, opts)...)
}

// With appends opts to base, so a component's defaults come first and
// the caller's options override them.
func With(base []Item, opts []Option) []Item {
	for _, o := range opts {
		base = append(base, o)
	}
	return base
}

// floatRect places a floating child in its room: every way of floating is
// measured from the room's edges and keeps the child inside them.
func floatRect(element *El, in core.Rect, width, height int) core.Rect {
	switch element.fl.mode {
	case floatBelow:
		x, y := min(in.X+element.fl.x, in.X+in.W-width), in.Y+element.fl.y
		if y+height > in.Y+in.H {
			if above := y - element.fl.anchorH - height; above >= in.Y {
				y = above
			} else {
				y = in.Y + in.H - height
			}
		}
		return core.Rect{X: max(x, in.X), Y: max(y, in.Y), W: width, H: height}
	case floatPoint:
		x, y := in.X+element.fl.x, in.Y+element.fl.y
		if x+width > in.X+in.W {
			x = in.X + in.W - width
		}
		if y+height > in.Y+in.H {
			y -= height // no room below: open above
		}
		return core.Rect{X: max(x, in.X), Y: max(y, in.Y), W: width, H: height}
	case floatMiddle:
		r := core.Rect{X: in.X + (in.W-width)/2, Y: in.Y + (in.H-height)/2, W: width, H: height}
		if p := element.fl.moved; p != nil {
			// The one place layout writes state: the offset kept inside the
			// Stack goes back to the MoveState (see widget.Dialog).
			x, y := min(max(r.X+p.X, in.X), in.X+in.W-width), min(max(r.Y+p.Y, in.Y), in.Y+in.H-height)
			p.X, p.Y = x-r.X, y-r.Y
			r.X, r.Y = x, y
		}
		return r
	}
	return core.Rect{X: in.X + in.W - element.fl.right - width, Y: in.Y + element.fl.top, W: width, H: height}
}
