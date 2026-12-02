package shell

import (
	"fmt"
	"image"
	"math"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/sections"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// host is the showcase as a renderer runs it.
type host struct {
	showcase  *sections.Showcase
	ctx       *core.Ctx
	readInput func() render.InputState
	sampler   core.Sampler
	// width and height are the area of the view in logical pixels, as the
	// last Layout found it.
	width, height int
	// scaleErr is why the last Layout could not size the faces; Update
	// returns it, which ends the program.
	scaleErr error
	// diff finds out whether a frame differs from the last one drawn.
	diff frameDiff
	// canvas is the area of the screen as the last Layout found it.
	canvas image.Rectangle
	// now is the clock; lastActive is when the input last changed or a frame
	// was new, lastUpdate when the last tick ran.
	now                    func() time.Time
	lastActive, lastUpdate time.Time
	waker                  render.Waker
	// lastInput is the pointer position of the last tick.
	lastInput render.InputState
}

var _ render.Host = (*host)(nil)

func newHost(showcase *sections.Showcase, ctx *core.Ctx, readInput func() render.InputState) *host {
	return &host{showcase: showcase, ctx: ctx, readInput: readInput, now: time.Now}
}

// Layout implements render.Host. The canvas is the window in device pixels.
// The view draws on it at the display's factor times the chosen scale step,
// so a larger step leaves it fewer logical pixels.
func (h *host) Layout(width, height int, device float64) (int, int) {
	canvasW, canvasH := int(math.Ceil(float64(width)*device)), int(math.Ceil(float64(height)*device))
	scale := device * h.showcase.ScaleFactor()
	if err := h.ctx.SetScale(scale); err != nil {
		h.scaleErr = fmt.Errorf("set scale %v: %w", scale, err)
	}
	h.width, h.height = int(math.Ceil(float64(canvasW)/scale)), int(math.Ceil(float64(canvasH)/scale))
	h.canvas = image.Rect(0, 0, canvasW, canvasH)
	return canvasW, canvasH
}

// Update implements render.Host.
func (h *host) Update() error {
	if h.scaleErr != nil {
		return h.scaleErr
	}
	h.ctx.Tick++
	state := h.readInput()
	h.lastUpdate = h.now()
	if h.stirs(state) || h.lastActive.IsZero() {
		h.lastActive = h.lastUpdate
	}
	h.ctx.In = h.sampler.Sample(state, h.ctx.Feel()).Scaled(h.ctx.Scale)
	return h.showcase.Update(h.ctx, h.width, h.height)
}

// Draw implements render.Host. It is called at every tick and draws each time,
// but says so only when the frame differs from the last one that was new: the
// renderer then keeps the frame it has, and the rate it reports is that of the
// frames the user sees change. For the same reason the overlay samples the time
// between frames once a second, not at every frame.
func (h *host) Draw(screen render.Canvas) bool {
	h.diff.begin(screen.Bounds())
	h.showcase.Draw(h.ctx, h.width, h.height, h.diff.canvas(screen))
	if !h.diff.end() {
		return false
	}
	h.lastActive = h.now()
	return true
}

// Cursor implements render.Host.
func (h *host) Cursor() render.Cursor { return h.ctx.Cursor }

const (
	// settleFor is how long after the last input or new frame the host still
	// asks for every tick: a delay that counts ticks (the tooltip's) runs on them.
	settleFor = 2 * time.Second
	// idleEvery is the pace of the turns after that. A change that comes by
	// itself, as a blinking caret, a toast that expires or a report that was
	// read, shows within one.
	idleEvery = 100 * time.Millisecond
)

// NextFrame implements render.Scheduler. The window runs a turn at once for
// input, a resize or a wake, whatever this says; this is for what happens with
// no input. Frames that are not new are not drawn by the renderer, but running
// Update and Layout for them at sixty a second is most of what an idle window
// costs.
func (h *host) NextFrame() time.Time {
	now := h.now()
	if now.Sub(h.lastActive) < settleFor {
		return now
	}
	return h.lastUpdate.Add(idleEvery)
}

// SetWaker implements render.Scheduler.
func (h *host) SetWaker(waker render.Waker) { h.waker = waker }

// stirs reports whether input is doing anything: a pointer that moved, a button,
// a key, text, the wheel. A pointer that stays is not.
func (h *host) stirs(state render.InputState) bool {
	moved := state.X != h.lastInput.X || state.Y != h.lastInput.Y
	h.lastInput = state
	return moved || state.Buttons != 0 || state.ButtonsPressed != 0 || len(state.Down) > 0 ||
		len(state.Typed) > 0 || state.WheelX != 0 || state.WheelY != 0
}

// WantsDraw implements render.Scheduler. It draws the frame into a canvas that
// keeps nothing and compares it with the last one that was new, which leaves the
// comparison as it was for the Draw that follows, if any.
func (h *host) WantsDraw() bool {
	h.diff.begin(h.canvas)
	h.showcase.Draw(h.ctx, h.width, h.height, h.diff.canvas(discardCanvas{bounds: h.canvas}))
	return h.diff.differs()
}
