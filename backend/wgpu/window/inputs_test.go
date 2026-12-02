package wgpuwindow

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
)

type down = render.KeyDown

func TestATapWithinATickIsReportedOnce(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyA), release(render.KeyA))

	wantDown(t, "the tick of the tap", in.tick(), down{Key: render.KeyA, Ticks: 1})
	wantDown(t, "the tick after", in.tick())
}

func TestHeldKeyCountsTicks(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyBackspace))

	for held := 1; held <= 3; held++ {
		wantDown(t, "held", in.tick(), down{Key: render.KeyBackspace, Ticks: held})
	}
	feed(&in, release(render.KeyBackspace))
	wantDown(t, "released", in.tick())
}

// The system's key repeat is the same key going down again.
func TestAutorepeatKeepsTheHold(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyA))
	in.tick()
	feed(&in, press(render.KeyA))

	wantDown(t, "repeated", in.tick(), down{Key: render.KeyA, Ticks: 2})
}

func TestAKeyPressedAgainWithinATickStartsOver(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyA))
	in.tick()
	in.tick()
	feed(&in, release(render.KeyA), press(render.KeyA))

	wantDown(t, "pressed again", in.tick(), down{Key: render.KeyA, Ticks: 1})
	wantDown(t, "held on", in.tick(), down{Key: render.KeyA, Ticks: 2})
}

// Ebitengine reports a modifier on the tick it is let go, so that Control let
// go in the tick C goes down still makes Control+C.
func TestModifierReleasedInATickStaysDownForIt(t *testing.T) {
	modifiers := []struct{ key, aggregate render.Key }{
		{render.KeyAltLeft, render.KeyAlt}, {render.KeyAltRight, render.KeyAlt},
		{render.KeyControlLeft, render.KeyControl}, {render.KeyControlRight, render.KeyControl},
		{render.KeyShiftLeft, render.KeyShift}, {render.KeyShiftRight, render.KeyShift},
		{render.KeyMetaLeft, render.KeyMeta}, {render.KeyMetaRight, render.KeyMeta},
	}
	for _, modifier := range modifiers {
		t.Run(modifier.key.String(), func(t *testing.T) {
			var in inputs
			feed(&in, press(modifier.key))
			in.tick()
			feed(&in, press(render.KeyC), release(modifier.key), release(render.KeyC))

			wantDown(t, "the tick of the release", in.tick(),
				down{Key: render.KeyC, Ticks: 1}, down{Key: modifier.key, Ticks: 2}, down{Key: modifier.aggregate})
			wantDown(t, "the tick after", in.tick())
		})
	}
}

func TestOtherKeysAreNotReportedOnTheTickTheyAreReleased(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyEnter))
	in.tick()
	feed(&in, release(render.KeyEnter))

	wantDown(t, "released", in.tick())
}

func TestAggregatesHoldWithZeroTicks(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyShiftLeft))
	in.tick()
	feed(&in, press(render.KeyShiftRight))

	wantDown(t, "both sides", in.tick(), down{Key: render.KeyShiftLeft, Ticks: 2},
		down{Key: render.KeyShiftRight, Ticks: 1}, down{Key: render.KeyShift})
}

func TestDownIsInKeyOrder(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyTab), press(render.KeyControlRight), press(render.KeyA))

	wantDown(t, "pressed out of order", in.tick(), down{Key: render.KeyA, Ticks: 1},
		down{Key: render.KeyControlRight, Ticks: 1}, down{Key: render.KeyTab, Ticks: 1}, down{Key: render.KeyControl})
}

func TestUnknownKeysAreNotReported(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyUnknown), press(render.KeyMax+1), press(render.KeyShift))

	wantDown(t, "no physical key", in.tick())
}

// Ebitengine's windows release every key and button when the focus goes, which
// is not the same as forgetting them: what the tick of the loss still reports,
// it reports.
func TestFocusLossReleasesKeysAndButtons(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyA), press(render.KeyControlLeft), buttonEvent{button: render.MouseLeft, down: true})
	in.tick()
	feed(&in, press(render.KeyB), focusEvent{})

	state := in.tick()

	wantDown(t, "the tick of the loss", state, down{Key: render.KeyB, Ticks: 1},
		down{Key: render.KeyControlLeft, Ticks: 2}, down{Key: render.KeyControl})
	if state.Buttons != 0 {
		t.Errorf("Buttons %b held after the focus went", state.Buttons)
	}
	feed(&in, focusEvent{focused: true})
	wantDown(t, "the tick after", in.tick())
}

func TestPressAndReleaseInOneTickClicks(t *testing.T) {
	var in inputs
	feed(&in, buttonEvent{button: render.MouseRight, down: true}, buttonEvent{button: render.MouseRight})

	clicked := in.tick()
	after := in.tick()

	if clicked.ButtonsPressed != render.MouseRight || clicked.Buttons != render.MouseRight {
		t.Errorf("the tick of the click: pressed %b, held %b, want both %b",
			clicked.ButtonsPressed, clicked.Buttons, render.MouseRight)
	}
	if after.ButtonsPressed != 0 || after.Buttons != 0 {
		t.Errorf("the tick after: pressed %b, held %b, want none", after.ButtonsPressed, after.Buttons)
	}
}

func TestAHeldButtonIsPressedOnce(t *testing.T) {
	var in inputs
	feed(&in, buttonEvent{button: render.MouseLeft, down: true})
	in.tick()

	held := in.tick()

	if held.ButtonsPressed != 0 || held.Buttons != render.MouseLeft {
		t.Errorf("pressed %b, held %b, want 0 and %b", held.ButtonsPressed, held.Buttons, render.MouseLeft)
	}
}

func TestTypedIsTakenOnce(t *testing.T) {
	var in inputs
	feed(&in, textEvent{text: []rune("a")}, textEvent{text: []rune("é€")})

	typed := in.tick().Typed
	again := in.tick().Typed
	feed(&in, textEvent{text: []rune("z")})
	in.tick()

	if string(typed) != "aé€" {
		t.Errorf("Typed %q, want %q, which a later tick must not change", string(typed), "aé€")
	}
	if len(again) != 0 {
		t.Errorf("the next tick typed %q again", string(again))
	}
}

// What Ebitengine types is what unicode.IsPrint takes.
func TestControlCharactersAreNotTyped(t *testing.T) {
	tests := []struct {
		name string
		text rune
	}{
		{"null", 0}, {"control A", 1}, {"backspace", '\b'}, {"tab", '\t'}, {"enter", '\r'}, {"escape", 0x1b},
		{"delete", 0x7f}, {"a C1 control", 0x85}, {"a no-break space", 0xa0}, {"a soft hyphen", 0xad},
		{"an AppKit function key", 0xf700}, {"a surrogate", 0xd800},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var in inputs
			feed(&in, textEvent{text: []rune{'a', test.text, 'b'}})

			if typed := in.tick().Typed; string(typed) != "ab" {
				t.Errorf("Typed %q, want ab", typed)
			}
		})
	}
}

// What is typed between two ticks is bounded, whatever the server sends.
func TestTypedIsBounded(t *testing.T) {
	var in inputs
	for range maxTyped {
		feed(&in, textEvent{text: []rune("ab")})
	}

	if typed := in.tick().Typed; len(typed) != maxTyped {
		t.Errorf("%d characters in one tick, want %d", len(typed), maxTyped)
	}
}

func TestWheelAddsUpAndIsTakenOnce(t *testing.T) {
	var in inputs
	feed(&in, wheelEvent{dy: 1}, wheelEvent{dy: 1}, wheelEvent{dx: -1})

	state, after := in.tick(), in.tick()

	if state.WheelY != 2 || state.WheelX != -1 {
		t.Errorf("wheel %v, %v, want -1, 2", state.WheelX, state.WheelY)
	}
	if after.WheelX != 0 || after.WheelY != 0 {
		t.Errorf("the next tick has the wheel again: %v, %v", after.WheelX, after.WheelY)
	}
}

// Ebitengine drops a step that reverses the one before within 100ms, and a
// sudden spike.
func TestWheelDropsWhatEbitengineDrops(t *testing.T) {
	tests := []struct {
		name  string
		steps []wheelEvent
		apart time.Duration
		x, y  float64
	}{
		{"a quick reversal is dropped", []wheelEvent{{dy: 1}, {dy: -1}}, 99 * time.Millisecond, 0, 1},
		{"the step after a dropped one passes", []wheelEvent{{dy: 1}, {dy: -1}, {dy: -1}}, 99 * time.Millisecond, 0, 0},
		{"a slow reversal passes", []wheelEvent{{dy: 1}, {dy: -1}}, 100 * time.Millisecond, 0, 0},
		{"a weak reversal passes", []wheelEvent{{dy: 4}, {dy: -2}}, time.Millisecond, 0, 2},
		{"a reversal of three quarters is dropped", []wheelEvent{{dy: 4}, {dy: -3}}, time.Millisecond, 0, 4},
		{"a spike is dropped", []wheelEvent{{dx: 1}, {dx: 50}}, time.Millisecond, 1, 0},
		{"under a spike passes", []wheelEvent{{dx: 1}, {dx: 49}}, time.Millisecond, 50, 0},
		{"a fine step is never dropped", []wheelEvent{{dy: 0.5}, {dy: -0.5}}, time.Millisecond, 0, 0},
		{"the other axis forgets", []wheelEvent{{dy: 1}, {dx: 1}, {dy: -1}}, time.Millisecond, 1, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var in inputs
			for i, step := range test.steps {
				in.apply(step, epoch.Add(time.Duration(i)*test.apart))
			}

			if state := in.tick(); state.WheelX != test.x || state.WheelY != test.y {
				t.Errorf("wheel %v, %v, want %v, %v", state.WheelX, state.WheelY, test.x, test.y)
			}
		})
	}
}

func TestThePointerIsWhereItWasLast(t *testing.T) {
	var in inputs
	feed(&in, pointerEvent{at: image.Pt(3, 4)}, pointerEvent{at: image.Pt(-5, 900)})

	for _, state := range []render.InputState{in.tick(), in.tick()} {
		if state.X != -5 || state.Y != 900 {
			t.Errorf("pointer %d, %d, want -5, 900", state.X, state.Y)
		}
	}
}

func TestEveryTickSaysSixtyASecond(t *testing.T) {
	var in inputs
	if state := in.tick(); state.TPS != 60 {
		t.Errorf("TPS %d, want 60", state.TPS)
	}
}

func TestOnlyAHeldKeyRemembersWhenItWentDown(t *testing.T) {
	var in inputs
	feed(&in, press(render.KeyA), press(render.KeyShiftLeft))
	in.tick()
	feed(&in, release(render.KeyA), release(render.KeyShiftLeft), press(render.KeyB), release(render.KeyB))
	check := func(step string) {
		for key, hold := range in.holds {
			meant := hold.state == keyDown || hold.state == keyReleasing
			if meant != (hold.pressedAt != 0) {
				t.Errorf("%s: %v is in state %d with pressedAt %d", step, render.Key(key), hold.state, hold.pressedAt)
			}
		}
	}

	check("released")
	if slices.ContainsFunc(in.holds[:], func(hold keyHold) bool { return hold.state == keyDown }) {
		t.Error("a key is still held")
	}
	in.tick()
	check("the tick after")
}
