package inputparity

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// summarize is what the ticks of a step reported, whichever tick that was.
// What is typed is compared exactly: the server does not repeat keys while the
// script is played.
// before is the input of the tick ahead of them: what was down then may be
// reported on some of the step's ticks before its release lands, so it counts
// only where it is still down at the end.
func summarize(before render.InputState, ticks []render.InputState) string {
	if len(ticks) == 0 {
		return "no ticks"
	}
	present := map[render.Key]int{}
	// with are the keys that were down in the first tick of each.
	with := map[render.Key][]render.Key{}
	var typed []rune
	var wheelX, wheelY float64
	var held, pressed render.MouseButtons
	presses := 0
	for _, tick := range ticks {
		for _, down := range tick.Down {
			if present[down.Key]++; present[down.Key] == 1 {
				for _, other := range tick.Down {
					with[down.Key] = append(with[down.Key], other.Key)
				}
			}
		}
		typed = append(typed, tick.Typed...)
		wheelX, wheelY = wheelX+tick.WheelX, wheelY+tick.WheelY
		held |= tick.Buttons
		if tick.ButtonsPressed != 0 {
			pressed |= tick.ButtonsPressed
			presses++
		}
	}
	last := ticks[len(ticks)-1]
	var seen, stays []string
	for _, key := range sortedKeys(present) {
		if isDown(before, key) {
			continue
		}
		// A key in one tick alone, gone by the end, is a tap: how many ticks a
		// held one is in is a matter of timing.
		name := key.String()
		if present[key] == 1 && !isDown(last, key) {
			name += " once"
		}
		seen = append(seen, fmt.Sprintf("%s with %v", name, with[key]))
	}
	for _, down := range last.Down {
		stays = append(stays, down.Key.String())
	}
	return fmt.Sprintf("newly down %v, still down %v, typed %q, buttons newly held %03b, pressed %03b in %d ticks, still held %03b, wheel %v,%v, pointer %d,%d",
		seen, stays, string(typed), held&^before.Buttons, pressed, presses, last.Buttons, wheelX, wheelY, last.X, last.Y)
}

func sortedKeys(present map[render.Key]int) []render.Key {
	var found []render.Key
	for key := range present {
		found = append(found, key)
	}
	slices.Sort(found)
	return found
}

func isDown(state render.InputState, key render.Key) bool {
	return slices.ContainsFunc(state.Down, func(down render.KeyDown) bool { return down.Key == key })
}

// broken is what a record has that no window may report, whatever the other
// does: a tick rate but sixty, keys out of order, and durations that do not
// start at one and grow by one a tick, or are not zero for an aggregate.
func broken(names []string, steps [][]render.InputState) []string {
	var found []string
	before := map[render.Key]int{}
	for i, ticks := range steps {
		for _, tick := range ticks {
			if tick.TPS != 60 {
				found = append(found, fmt.Sprintf("step %q: TPS %d", names[i], tick.TPS))
			}
			if !slices.IsSortedFunc(tick.Down, func(a, b render.KeyDown) int { return int(a.Key) - int(b.Key) }) {
				found = append(found, fmt.Sprintf("step %q: the keys are out of order: %v", names[i], tick.Down))
			}
			now := map[render.Key]int{}
			for _, down := range tick.Down {
				now[down.Key] = down.Ticks
			}
			for key, ticksDown := range now {
				earlier, held := before[key]
				aggregate := key == render.KeyAlt || key == render.KeyControl || key == render.KeyShift || key == render.KeyMeta
				switch {
				case aggregate && ticksDown != 0:
					found = append(found, fmt.Sprintf("step %q: %v has %d ticks", names[i], key, ticksDown))
				case !aggregate && held && ticksDown != earlier+1:
					found = append(found, fmt.Sprintf("step %q: %v went from %d ticks to %d", names[i], key, earlier, ticksDown))
				case !aggregate && !held && ticksDown != 1:
					found = append(found, fmt.Sprintf("step %q: %v appears with %d ticks", names[i], key, ticksDown))
				}
			}
			before = now
		}
		if len(found) > 10 {
			return found
		}
	}
	return found
}

// The two windows get the same events on different ticks, so a summary may not
// tell how many ticks passed before a release arrived.
// The first run of the parity test failed on a key one window still reported on
// the first tick of the step that let it go: it read as a tap.
func TestSummaryDoesNotDependOnTheTickEventsLandOn(t *testing.T) {
	held := render.InputState{Down: []render.KeyDown{{Key: render.KeyF21, Ticks: 5}}}
	up := render.InputState{}
	// keys is a tick with those down, the first of them since the tick before.
	keys := func(down ...render.Key) render.InputState {
		var state render.InputState
		for _, key := range down {
			state.Down = append(state.Down, render.KeyDown{Key: key, Ticks: 1})
		}
		return state
	}
	shift := keys(render.KeyShiftLeft)
	down := func(ticks int) render.InputState {
		return render.InputState{Down: []render.KeyDown{{Key: render.KeyF21, Ticks: ticks}}}
	}
	cases := []struct {
		name       string
		before     render.InputState
		one, other []render.InputState
		same       bool
	}{
		{"a release one tick later", held, []render.InputState{up, up}, []render.InputState{down(6), up}, true},
		{"a hold seen for one more tick", up,
			[]render.InputState{down(1), down(2), down(3)}, []render.InputState{up, down(1), down(2)}, true},
		{"a button released one tick later", render.InputState{Buttons: render.MouseLeft},
			[]render.InputState{up, up}, []render.InputState{{Buttons: render.MouseLeft}, up}, true},
		{"a button that stays down", render.InputState{Buttons: render.MouseLeft},
			[]render.InputState{up, up}, []render.InputState{{Buttons: render.MouseLeft}, {Buttons: render.MouseLeft}}, false},
		{"a character typed twice", up,
			[]render.InputState{{Typed: []rune("a")}, up}, []render.InputState{{Typed: []rune("a")}, {Typed: []rune("a")}}, false},
		{"a modifier held over into the first tick of a key", shift,
			[]render.InputState{keys(render.KeyShiftLeft, render.KeyA), keys(render.KeyA)},
			[]render.InputState{keys(render.KeyA), keys(render.KeyA)}, false},
		{"a tap is no hold", up, []render.InputState{down(1), up}, []render.InputState{down(1), down(2)}, false},
		{"a tap that is missed", up, []render.InputState{down(1), up}, []render.InputState{up, up}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			one, other := summarize(testCase.before, testCase.one), summarize(testCase.before, testCase.other)
			if (one == other) != testCase.same {
				t.Errorf("the summaries are the same: %v, want %v\n  %s\n  %s", one == other, testCase.same, one, other)
			}
		})
	}
}

// A duration grows by one each tick, every tick being recorded.
func TestWhatNoWindowMayReportIsFound(t *testing.T) {
	tick := func(down ...render.KeyDown) render.InputState { return render.InputState{Down: down, TPS: 60} }
	a := func(ticks int) render.KeyDown { return render.KeyDown{Key: render.KeyA, Ticks: ticks} }
	shift := render.KeyDown{Key: render.KeyShiftLeft, Ticks: 1}
	cases := []struct {
		name  string
		steps [][]render.InputState
		// want is part of what is found, empty when nothing is.
		want string
	}{
		{name: "a hold that grows by one, over two steps", steps: [][]render.InputState{{tick(), tick(a(1)), tick(a(2))}, {tick(a(3))}}},
		{name: "a duration that jumps inside a step", steps: [][]render.InputState{{tick(a(1)), tick(a(3))}}, want: "from 1 ticks to 3"},
		{name: "a duration that jumps between steps", steps: [][]render.InputState{{tick(a(1))}, {tick(a(3))}}, want: "from 1 ticks to 3"},
		{name: "a duration that stays", steps: [][]render.InputState{{tick(a(1)), tick(a(1))}}, want: "from 1 ticks to 1"},
		{name: "a key that appears with two ticks", steps: [][]render.InputState{{tick(), tick(a(2))}}, want: "appears with 2"},
		{name: "an aggregate with a duration", steps: [][]render.InputState{{tick(shift, render.KeyDown{Key: render.KeyShift, Ticks: 1})}}, want: "has 1 ticks"},
		{name: "keys out of order", steps: [][]render.InputState{{tick(shift, a(1))}}, want: "out of order"},
		{name: "another tick rate", steps: [][]render.InputState{{{TPS: 30}}}, want: "TPS 30"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			found := broken([]string{"first", "second"}[:len(testCase.steps)], testCase.steps)

			if testCase.want == "" && len(found) != 0 || testCase.want != "" && !strings.Contains(strings.Join(found, "; "), testCase.want) {
				t.Fatalf("found %q, want %q", found, testCase.want)
			}
		})
	}
}
