package wgpuwindow

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
)

// epoch is the time the events of a test happen at, when it does not matter.
var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func feed(in *inputs, happened ...event) {
	for _, one := range happened {
		in.apply(one, epoch)
	}
}

func press(key render.Key) event   { return keyEvent{key: key, down: true} }
func release(key render.Key) event { return keyEvent{key: key} }

// wantDown checks the keys of one tick.
func wantDown(t *testing.T, step string, state render.InputState, want ...render.KeyDown) {
	t.Helper()
	if !reflect.DeepEqual(state.Down, want) {
		t.Errorf("%s: Down %v, want %v", step, named(state.Down), named(want))
	}
}

func named(down []render.KeyDown) []string {
	var names []string
	for _, one := range down {
		names = append(names, one.Key.String()+"="+strconv.Itoa(one.Ticks))
	}
	return names
}
