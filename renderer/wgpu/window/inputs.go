package wgpuwindow

import (
	"math"
	"slices"
	"time"
	"unicode"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// ticksPerSecond is how often Host.Update is called, and the TPS of every
// render.InputState.
const ticksPerSecond = 60

// maxTyped is how many characters one tick takes; the rest are dropped, so that
// an input method cannot grow the buffer without bound.
const maxTyped = 4096

// keyState is what a key did up to now, as the next tick has to report it.
type keyState uint8

const (
	// keyUp is not reported.
	keyUp keyState = iota
	// keyDown is held, and reports the ticks since pressedAt.
	keyDown
	// keyTapped went down and up again since the last tick: the next one
	// reports it with 1 tick.
	keyTapped
	// keyReleasing is a modifier that was down at the last tick and went up
	// since: the next one still reports it, with the ticks since pressedAt, so
	// that a chord whose modifier is let go in the tick of its key is not lost.
	// No other key has this state.
	keyReleasing
)

// keyHold is one key. pressedAt is the first tick that reports the hold; it is
// zero in keyUp and keyTapped.
type keyHold struct {
	state     keyState
	pressedAt uint64
}

// inputs turns the events of a platform into one render.InputState a tick, as
// Ebitengine would report them.
//
// The holds are an array indexed by render.Key: a key is looked up on each key
// event, and each tick scans all of them (about 130) in key order, which is the
// order of InputState.Down. A map was rejected, as Down would need a sort. Look
// again if render.Key outgrows uint8. typed is one slice appended to by each
// text event and taken whole by each tick; a channel was rejected, as one
// goroutine does both. Look again if an input method commits more than a few
// KiB in a tick.
type inputs struct {
	holds [render.KeyMax + 1]keyHold
	// ticks is how many ticks there have been.
	ticks uint64
	// pointer is in pixels of the surface.
	pointerX, pointerY int
	// buttons are held; pressed went down since the last tick.
	buttons, pressed render.MouseButtons
	// pointerSeen is set by the first position: until then there is none to compare.
	pointerSeen    bool
	wheelX, wheelY float64
	wheel          wheelFilter
	typed          []rune
}

// apply takes in one event that happened at now, and reports whether it changed
// what the next tick tells the host. Events that say nothing about input, and
// those that repeat what is already so (a pointer that stayed, a key the system
// repeats, a release of a key that is up), change nothing: an idle window polls
// them all the time and must not draw for each.
func (in *inputs) apply(happened event, now time.Time) bool {
	switch happened := happened.(type) {
	case keyEvent:
		return in.key(happened.key, happened.down)
	case textEvent:
		return in.text(happened.text)
	case pointerEvent:
		moved := !in.pointerSeen || in.pointerX != happened.at.X || in.pointerY != happened.at.Y
		in.pointerSeen = true
		in.pointerX, in.pointerY = happened.at.X, happened.at.Y
		return moved
	case buttonEvent:
		return in.button(happened.button, happened.down)
	case wheelEvent:
		dx, dy := in.wheel.pass(happened.dx, happened.dy, now)
		in.wheelX += dx
		in.wheelY += dy
		return true
	case focusEvent:
		if !happened.focused {
			in.releaseAll()
		}
		return true
	}
	return false
}

// held reports whether a key or a button is down, which needs a tick each sixtieth
// of a second: the time it is held is counted in them.
func (in *inputs) held() bool {
	return in.buttons != 0 || slices.ContainsFunc(in.holds[:], func(hold keyHold) bool { return hold.state == keyDown })
}

// key takes in a physical key going down or up, and reports whether its state
// changed. KeyUnknown and the aggregates are no physical keys.
func (in *inputs) key(key render.Key, down bool) bool {
	if key == render.KeyUnknown || key >= render.KeyAlt {
		return false
	}
	hold := &in.holds[key]
	if down {
		// A key that is down already goes down again by the system's repeat.
		if hold.state == keyDown {
			return false
		}
		*hold = keyHold{state: keyDown, pressedAt: in.ticks + 1}
		return true
	}
	if hold.state != keyDown {
		return false
	}
	switch {
	case hold.pressedAt > in.ticks:
		*hold = keyHold{state: keyTapped}
	case isModifier(key):
		hold.state = keyReleasing
	default:
		*hold = keyHold{}
	}
	return true
}

// isModifier reports whether key is a side of one of the aggregates.
func isModifier(key render.Key) bool {
	return slices.ContainsFunc(aggregates, func(one aggregate) bool { return key == one.left || key == one.right })
}

type aggregate struct{ either, left, right render.Key }

// aggregates are the keys that stand for either side of a modifier, in key
// order.
//
// All of them are scanned: each tick, to add those a side of which is down, in
// the order InputState.Down has them, and at the release of a key, to tell a
// modifier. It is a slice in key order. A map keyed by the aggregate was
// rejected, as it has no order, and so was an array indexed by render.Key,
// nearly all of it empty, which answers neither scan better. Look again if the
// aggregates become many more than these four, or if telling a modifier is
// needed by key elsewhere.
var aggregates = []aggregate{
	{render.KeyAlt, render.KeyAltLeft, render.KeyAltRight},
	{render.KeyControl, render.KeyControlLeft, render.KeyControlRight},
	{render.KeyShift, render.KeyShiftLeft, render.KeyShiftRight},
	{render.KeyMeta, render.KeyMetaLeft, render.KeyMetaRight},
}

// text keeps what unicode.IsPrint takes, which is what Ebitengine types, and
// reports whether it kept any.
func (in *inputs) text(text []rune) bool {
	before := len(in.typed)
	for _, typed := range text {
		if unicode.IsPrint(typed) && len(in.typed) < maxTyped {
			in.typed = append(in.typed, typed)
		}
	}
	return len(in.typed) > before
}

func (in *inputs) button(button render.MouseButtons, down bool) bool {
	if !down {
		changed := in.buttons&button != 0
		in.buttons &^= button
		return changed
	}
	changed := in.buttons&button != button
	in.buttons |= button
	in.pressed |= button
	return changed
}

// releaseAll lets every key and button go, as when the focus goes: the system
// tells the window nothing of the releases that follow.
func (in *inputs) releaseAll() {
	for key := range in.holds {
		in.key(render.Key(key), false)
	}
	in.buttons = 0
}

// tick is what the devices did up to now, for one tick. The slices are the
// caller's.
func (in *inputs) tick() render.InputState {
	in.ticks++
	state := render.InputState{
		X: in.pointerX, Y: in.pointerY,
		WheelX: in.wheelX, WheelY: in.wheelY,
		Typed:          append([]rune(nil), in.typed...),
		Buttons:        in.buttons | in.pressed,
		ButtonsPressed: in.pressed,
		TPS:            ticksPerSecond,
	}
	in.typed, in.pressed, in.wheelX, in.wheelY = in.typed[:0], 0, 0, 0
	var down [render.KeyMax + 1]bool
	for key := range in.holds {
		hold := &in.holds[key]
		var held int
		switch hold.state {
		case keyUp:
			continue
		case keyDown:
			held = int(in.ticks - hold.pressedAt + 1)
		case keyTapped:
			held = 1
			*hold = keyHold{}
		case keyReleasing:
			held = int(in.ticks - hold.pressedAt + 1)
			*hold = keyHold{}
		}
		down[key] = true
		state.Down = append(state.Down, render.KeyDown{Key: render.Key(key), Ticks: held})
	}
	// An aggregate stands for keys that may have gone down at different ticks,
	// so it has no duration.
	for _, one := range aggregates {
		if down[one.left] || down[one.right] {
			state.Down = append(state.Down, render.KeyDown{Key: one.either})
		}
	}
	return state
}

// The wheel steps Ebitengine drops, which a wheel or a touchpad that glitches
// makes: within wheelWindow of the step before, one that goes the other way and
// is at least reversalRate times as large, or one the same way that is at least
// spikeRate times as large.
const (
	wheelWindow  = 100 * time.Millisecond
	reversalRate = 0.75
	spikeRate    = 50
)

// wheelFilter drops the wheel steps Ebitengine drops. x and y are the last
// step as it passed, at when it came.
type wheelFilter struct {
	x, y float64
	at   time.Time
}

// pass is what is left of a step that happened at now.
func (filter *wheelFilter) pass(dx, dy float64, now time.Time) (float64, float64) {
	if now.Sub(filter.at) < wheelWindow {
		dx, dy = unglitched(dx, filter.x), unglitched(dy, filter.y)
	}
	filter.x, filter.y, filter.at = dx, dy, now
	return dx, dy
}

// unglitched is step after the step last of the same axis, or 0 when it is
// dropped. Steps under 1, as a touchpad makes, are never dropped.
func unglitched(step, last float64) float64 {
	if math.Abs(step) < 1 || last == 0 {
		return step
	}
	rate := math.Abs(step) / math.Abs(last)
	if same := last*step > 0; same && rate >= spikeRate || !same && rate >= reversalRate {
		return 0
	}
	return step
}
