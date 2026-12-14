package view

import (
	"slices"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// Layout places the tree in a width by height window. Each element is
// measured once per width during the pass; the next pass measures again.
// Layout writes no widget state: a scroller places its children for the
// position it finds, clamped locally, and Update settles the state. So a
// tree can be laid out again before Draw without changing what it shows.
func Layout(ctx *core.Ctx, root Node, width, height int) {
	ctx.LayoutGen++
	applySized(root, ctx.Sizes)
	applyDisabled(root, false)
	ctx.Laying = true
	defer func() { ctx.Laying = false }()
	root.place(ctx, core.Rect{W: width, H: height})
}

// Update delivers this frame's input (c.In) to the tree, top-most
// element first. It must follow Layout on the same tree.
func Update(ctx *core.Ctx, root Node) {
	ctx.PointerX, ctx.PointerY = ctx.In.X, ctx.In.Y
	settleFocus(ctx, root)
	root.update(ctx)
	cycleFocus(ctx, root)
	adoptFocus(ctx, collectFocusables(root, nil))
	if ctx.In.Tab {
		revealFocused(root)
	}
}

// revealFocused scrolls every Scroll that holds the focused element so the
// element is inside its box, which is what Tab moving focus into a field
// that is out of view needs. It uses this frame's layout; the container
// shows the new position on the next frame.
func revealFocused(root Node) {
	var path []*El
	var find func(element *El) bool
	find = func(element *El) bool {
		if element.hidden {
			return false
		}
		path = append(path, element)
		if element.focusable() && element.focused() {
			return true
		}
		for _, k := range element.kids {
			if find(k) {
				return true
			}
		}
		path = path[:len(path)-1]
		return false
	}
	if !find(root) {
		return
	}
	target := path[len(path)-1].rect
	for _, e := range path {
		if scroller, ok := e.Behavior().(Scroller); ok {
			scroller.ScrollTo(e, target)
		}
	}
}

// state is what the element edits and focuses, nil for an element that is not
// focusable. It is also what identifies the focus owner.
func (e *El) state() Focuser {
	if focusable, ok := e.Behavior().(Focusable); ok {
		return focusable.FocusTarget()
	}
	if e.focusState != nil { // a nil pointer must not become a non-nil Focuser
		return e.focusState
	}
	return nil
}

func (e *El) focusable() bool { return e.state() != nil }

func (e *El) focused() bool { return e.focusable() && e.state().HasFocus() }

func (e *El) setFocused(on bool) {
	if state := e.state(); state != nil {
		state.SetFocus(on)
	}
}

// keepsTab reports whether the focused element uses Tab itself, so Tab
// does not move the focus away from it.
func (e *El) keepsTab() bool {
	focusable, ok := e.Behavior().(Focusable)
	return ok && focusable.KeepsTab()
}

// focusKey identifies the focus owner: the state's pointer.
func (e *El) focusKey() Focuser {
	if state := e.state(); state != nil {
		return state
	}
	return nil
}

// blurKey takes the keyboard from a state that may no longer be in the tree.
func blurKey(key Focuser) {
	if key != nil {
		key.SetFocus(false)
	}
}

// settleFocus keeps the one-owner rule before the frame's input is
// delivered. The app asks for focus by setting a state's Focused, so the
// owner is the focused state that was not the owner before (the last one in
// tree order if several asked); every other state is blurred, and so is an
// owner that left the tree.
func settleFocus(ctx *core.Ctx, root Node) {
	list := collectFocusables(root, nil)
	switch {
	case adoptFocus(ctx, list):
	case ctx.FocusOwner != nil && !slices.ContainsFunc(list, func(element *El) bool { return element.focusKey() == ctx.FocusOwner && element.focused() }):
		blurKey(ctx.FocusOwner)
		ctx.FocusOwner = nil
	}
	for _, e := range list {
		if key := e.focusKey(); key != ctx.FocusOwner && e.focused() {
			e.setFocused(false)
		}
	}
}

// adoptFocus makes the state that asked for the focus the owner and blurs the
// one before; it reports whether one asked. Update runs it again after the
// input, so that Ctx.KeyboardHeld answers for a focus taken during the frame.
func adoptFocus(ctx *core.Ctx, list []*El) bool {
	var asked Focuser
	for _, e := range list {
		if key := e.focusKey(); e.focused() && key != ctx.FocusOwner {
			asked = key
		}
	}
	if asked == nil {
		return false
	}
	blurKey(ctx.FocusOwner)
	ctx.FocusOwner = asked
	return true
}

func collectFocusables(element *El, out []*El) []*El {
	if element.hidden || element.inert {
		return out
	}
	if element.focusable() {
		out = append(out, element)
	}
	for _, k := range element.kids {
		out = collectFocusables(k, out)
	}
	return out
}

// cycleFocus moves focus to the next focusable element in tree order on
// Tab, or the previous one on Shift+Tab, wrapping at the ends. A focused
// field that handles Tab itself (a table cell editor) keeps it.
func cycleFocus(ctx *core.Ctx, root Node) {
	if !ctx.In.Tab || ctx.In.Ctrl {
		return
	}
	if scope := findScope(root); scope != nil {
		root = scope
	}
	list := collectFocusables(root, nil)
	if len(list) == 0 {
		return
	}
	cur := -1
	for i, e := range list {
		if e.focused() {
			cur = i
			if e.keepsTab() { // these keep Tab for themselves
				return
			}
		}
	}
	next := 0
	switch {
	case cur >= 0 && ctx.In.Shift:
		next = (cur - 1 + len(list)) % len(list)
	case cur >= 0:
		next = (cur + 1) % len(list)
	case ctx.In.Shift:
		next = len(list) - 1
	}
	for _, e := range list {
		e.setFocused(false)
	}
	list[next].setFocused(true)
}

// Draw paints the tree. It must follow Layout on the same tree. A child
// whose rect, grown by its draw reach, misses the image it would draw into
// (the active clip or the screen) is skipped with its subtree: no Draw, no
// DrawOver, no hover flag or tooltip. A long scrolled list so costs only
// the rows in view. While the pointer is outside a clipping element, its
// children are drawn without it, as Update runs them: ctx.In.X and Y are off
// the window, so nothing of them is hovered. dst is the canvas drawn on.
func Draw(ctx *core.Ctx, root Node, dst render.Canvas) {
	ctx.HoverOff = hasModal(root) // only the overlay's own elements react to the pointer
	ctx.TipText = ""
	root.draw(ctx, dst)
	ctx.HoverOff = false
}

// hasModal reports whether any visible element is a modal overlay.
func hasModal(element *El) bool {
	if element.hidden {
		return false
	}
	if element.modal {
		return true
	}
	for _, k := range element.kids {
		if hasModal(k) {
			return true
		}
	}
	return false
}

// hiddenPointer is the coordinate, on both axes, that a clipping element
// hands its children in place of a pointer they must not see: far enough off
// the window that no rect holds it.
const hiddenPointer = -1 << 20

// hidesPointer reports whether e hides the pointer from its children: it
// clips and the pointer is outside it. Children may extend past its edge
// (rows scrolled out of view), so a pointer there must not hit or hover
// them. update and drawKids both ask here, so input and paint agree.
func (e *El) hidesPointer(in core.Input) bool { return e.clip && !in.Over(e.rect) }

// update reports whether a modal element swallowed the input.
func (e *El) update(ctx *core.Ctx) bool {
	if e.hidden {
		return false
	}
	if e.inert {
		blurSubtree(e)
		return e.modal // a disabled overlay still keeps clicks off what is under it
	}
	if p, ok := e.b.(PreUpdater); ok {
		p.PreUpdate(e, ctx)
	}
	saved := ctx.In
	masked := e.hidesPointer(ctx.In)
	if masked {
		// The click itself still reaches the children, so a text field
		// there can see it was clicked away from and blur.
		ctx.In.X, ctx.In.Y, ctx.In.Wheel, ctx.In.WheelX = hiddenPointer, hiddenPointer, 0, 0
	}
	swallowed := false
	for i := len(e.kids) - 1; i >= 0; i-- {
		if e.kids[i].update(ctx) {
			swallowed = true
			break
		}
	}
	wheel, wheelX, rightClick := ctx.In.Wheel, ctx.In.WheelX, ctx.In.RightClick // a child may have used them
	ctx.In = saved
	if !masked {
		ctx.In.Wheel, ctx.In.WheelX, ctx.In.RightClick = wheel, wheelX, rightClick
	}
	if swallowed {
		return true
	}
	e.b.Update(e, ctx)
	e.dragByHandle(ctx)
	e.keyboard(ctx)
	if e.onClick != nil && ctx.In.Hit(e.rect) {
		ctx.Fired++
		e.onClick(ctx.In.X, ctx.In.Y)
	}
	if e.onDouble != nil && ctx.In.Clicks == 2 && ctx.In.Hit(e.rect) {
		ctx.Fired++
		e.onDouble()
	}
	if e.onMiddle != nil && ctx.In.MiddleClick && ctx.In.Over(e.rect) {
		ctx.Fired++
		e.onMiddle()
	}
	if e.onDragOver != nil && (ctx.In.Held || ctx.In.MiddleHeld) && ctx.In.Over(e.rect) {
		ctx.Fired++
		e.onDragOver()
	}
	if e.onRight != nil && ctx.In.RightClick && ctx.In.Over(e.rect) {
		ctx.Fired++
		e.onRight(ctx, ctx.In.X, ctx.In.Y)
		ctx.In.RightClick = false // one right click opens one menu: the innermost wins
	}
	if e.modal {
		// A modal overlay owns the pointer: nothing under it gets clicks,
		// wheel or hover, and a click outside it dismisses it unless it keeps itself
		// open (KeepOnOutsideClick).
		if (ctx.In.Click || ctx.In.RightClick) && !e.rect.Contains(ctx.In.X, ctx.In.Y) && !e.nearRect(ctx.In.X, ctx.In.Y) && e.onDismiss != nil && !e.keepOnOutside {
			ctx.Fired++
			e.onDismiss()
		}
		return true
	}
	return false
}

func (e *El) draw(ctx *core.Ctx, canvas render.Canvas) {
	if e.hidden {
		return
	}
	if e.modal {
		defer func(was bool) { ctx.HoverOff = was }(ctx.HoverOff)
		ctx.HoverOff = false // hover works inside the overlay
	}
	e.drawSelf(ctx, canvas)
	e.drawKids(ctx, e.kidsDst(ctx, canvas), e.kids)
	e.drawAfter(ctx, canvas)
}

// drawSelf paints what lies under the children: shadow, backgrounds, the
// side borders and the behavior.
func (e *El) drawSelf(ctx *core.Ctx, canvas render.Canvas) {
	if ctx.Stats != nil {
		ctx.Stats.Elements++
	}
	r := e.rect
	style := ctx.Th.Style(e.control)
	if e.shadow {
		sh := ctx.Color(core.Shadow)
		offset := ctx.Sizes.ShadowOffset
		ctx.FillStyled(canvas, core.Rect{X: r.X + offset, Y: r.Y + offset, W: r.W, H: r.H}, sh, sh, style.Radius)
	}
	pointed := ctx.Hovered(r)
	over := pointed && !e.inert
	e.hover = over
	if pointed && e.tip != "" {
		ctx.TipText = e.tip // children draw later, so the innermost tooltip wins
	}
	if e.bg != "" || e.inert && e.control != "" {
		clr := ctx.Color(e.bg)
		if e.lighten && over {
			clr = core.Lighten(clr)
		}
		top, bottom := core.GradientFor(clr, style)
		if e.inert && e.control != "" {
			top, bottom = ctx.Color(core.Track), ctx.Color(core.Track)
		}
		if e.roundCorners != 0 {
			ctx.FillStyledCorners(canvas, r, top, bottom, ctx.Radius(e.roundCtl), e.roundCorners)
		} else {
			ctx.FillStyled(canvas, r, top, bottom, style.Radius)
		}
	}
	if e.hoverBg != "" && over {
		hv := ctx.Color(e.hoverBg)
		if e.roundCorners != 0 {
			ctx.FillStyledCorners(canvas, r, hv, hv, ctx.Radius(e.roundCtl), e.roundCorners)
		} else {
			ctx.FillStyled(canvas, r, hv, hv, style.Radius)
		}
	}
	if e.borderT != "" {
		ctx.HLine(canvas, r.X, r.Y, r.W, ctx.Color(e.borderT))
	}
	if e.borderL != "" {
		ctx.VLine(canvas, r.X, r.Y+e.borderInset, r.H-2*e.borderInset, ctx.Color(e.borderL))
	}
	if e.borderR != "" {
		ctx.VLine(canvas, r.X+r.W-1, r.Y+e.borderInset, r.H-2*e.borderInset, ctx.Color(e.borderR))
	}
	if e.borderB != "" {
		ctx.HLine(canvas, r.X, r.Y+r.H-1, r.W, ctx.Color(e.borderB))
	}

	defer e.muteHover(ctx)()
	e.b.Draw(e, ctx, canvas)
}

// kidsDst is the canvas the children draw into: canvas, or its clip.
func (e *El) kidsDst(ctx *core.Ctx, canvas render.Canvas) render.Canvas {
	if e.clip {
		return ctx.Clip(canvas, e.rect)
	}
	return canvas
}

// drawKids draws kids into kidsDst, skipping those it cannot reach.
func (e *El) drawKids(ctx *core.Ctx, kidsDst render.Canvas, kids []*El) {
	bounds := kidsDst.Bounds()
	if bounds.Empty() { // a clip off the canvas is empty, and an empty box "reaches" a child near the origin
		return
	}
	if e.hidesPointer(ctx.In) {
		// Only the position is hidden and given back: ctx.In.Click stays,
		// since a tooltip layer reads it while drawing.
		defer func(posX, posY int) { ctx.In.X, ctx.In.Y = posX, posY }(ctx.In.X, ctx.In.Y)
		ctx.In.X, ctx.In.Y = hiddenPointer, hiddenPointer
	}
	reach := drawReach(ctx.Scale, ctx.Sizes.ShadowOffset)
	for _, k := range kids {
		if reaches(bounds, k.rect, ctx.Scale, reach) {
			k.draw(ctx, kidsDst)
		}
	}
}

// drawAfter paints what lies over the children: the style border, the
// behavior's DrawOver and the tab edge. ModalLayer refuses a root that has
// any of them, so a split of the root's children never changes paint order.
func (e *El) drawAfter(ctx *core.Ctx, canvas render.Canvas) {
	r := e.rect
	style := ctx.Th.Style(e.control)
	border := e.border
	if border == "" {
		border = style.Border
	}
	if e.inert && border != "" {
		border = core.BorderStrong // an accent outline would read as active
	}
	if border != "" { // after the children, so striped rows do not paint over it
		ctx.OutlineStyled(canvas, r, ctx.Color(border), style.Radius)
	}
	if o, ok := e.b.(OverDrawer); ok {
		restore := e.muteHover(ctx)
		o.DrawOver(e, ctx, canvas)
		restore()
	}

	if e.edgeTok != "" { // the open tab's outline: top, left and right, bottom left open unless EdgeB asks
		col, edge := ctx.Color(e.edgeTok), ctx.Sizes.EdgeW
		if e.edgeTop {
			ctx.Fill(canvas, core.Rect{X: r.X, Y: r.Y, W: r.W, H: edge}, col)
		}
		if e.edgeLeft {
			ctx.Fill(canvas, core.Rect{X: r.X, Y: r.Y, W: edge, H: r.H}, col)
		}
		if e.edgeRight {
			ctx.Fill(canvas, core.Rect{X: r.X + r.W - edge, Y: r.Y, W: edge, H: r.H}, col)
		}
		if e.edgeBottom {
			ctx.Fill(canvas, core.Rect{X: r.X, Y: r.Y + r.H - edge, W: r.W, H: edge}, col)
		}
	}
	e.drawFocusRing(ctx, canvas, style.Radius) // last, so it lies over a tab's accent edges
}

// findScope is the last FocusScope element in tree order, the one on top.
func findScope(element *El) *El {
	if element.hidden {
		return nil
	}
	var found *El
	if element.focusScope {
		found = element
	}
	for _, k := range element.kids {
		if inner := findScope(k); inner != nil {
			found = inner
		}
	}
	return found
}

// dragByHandle moves a Moved element while the pointer drags one of its
// handles: a press on a handle starts it (and shows the grab cursor, only
// from then until the release), the offset follows the pointer
// until the button is released, and a double click puts the element back in
// the center.
func (e *El) dragByHandle(ctx *core.Ctx) {
	m := e.fl.moved
	if m == nil {
		return
	}
	if m.active {
		if !ctx.In.Held {
			m.active = false
			return
		}
		ctx.Cursor = core.CursorMove
		m.X, m.Y = m.fromX+ctx.PointerX-m.startX, m.fromY+ctx.PointerY-m.startY
		return
	}
	if !e.rect.Contains(ctx.In.X, ctx.In.Y) || e.onBorder(ctx.In.X, ctx.In.Y, ctx.Sizes.EdgeGrab) || !e.onHandle(ctx.In.X, ctx.In.Y) {
		return
	}
	if !ctx.In.Click {
		return
	}
	if ctx.In.Clicks >= 2 {
		m.X, m.Y = 0, 0
		return
	}
	m.active, m.startX, m.startY, m.fromX, m.fromY = true, ctx.In.X, ctx.In.Y, m.X, m.Y
	ctx.Cursor = core.CursorMove // grabbed: shown from the press, not while hovering
}

// onHandle reports whether the point is on a drag handle of the element that no
// clickable or focusable element inside the handle covers.
func (e *El) onHandle(posX, posY int) bool {
	if e.hidden {
		return false
	}
	if e.dragHandle && e.rect.Contains(posX, posY) {
		return !e.coversWithControl(posX, posY)
	}
	for _, k := range e.kids {
		if k.onHandle(posX, posY) {
			return true
		}
	}
	return false
}

// coversWithControl reports whether a descendant that takes clicks or focus
// is at the point.
func (e *El) coversWithControl(posX, posY int) bool {
	for _, k := range e.kids {
		if k.hidden || !k.rect.Contains(posX, posY) {
			continue
		}
		if k.onClick != nil || k.onDouble != nil || k.focusable() || k.coversWithControl(posX, posY) {
			return true
		}
	}
	return false
}

// nearRect reports whether the point is outside e's rect but within its
// dismiss margin.
func (e *El) nearRect(posX, posY int) bool {
	m := e.dismissMargin
	return m > 0 && posX >= e.rect.X-m && posX < e.rect.X+e.rect.W+m && posY >= e.rect.Y-m && posY < e.rect.Y+e.rect.H+m
}

// onBorder reports whether the point is within edge of e's border. A press
// there on a Moved element does not start a drag: the edge is the resize
// grab, not the handle.
func (e *El) onBorder(posX, posY, edge int) bool {
	r := e.rect
	return posX < r.X+edge || posX >= r.X+r.W-edge || posY < r.Y+edge || posY >= r.Y+r.H-edge
}

// applySized resolves the size roles of the tree (HOf, PadOf and the like)
// against sizes, before anything is measured.
func applySized(element *El, sizes core.Sizes) {
	for slot, size := range element.sized {
		if size != nil {
			*slotFields[slot](element) = size(sizes)
		}
	}
	for _, kid := range element.kids {
		applySized(kid, sizes)
	}
}
