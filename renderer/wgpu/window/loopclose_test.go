package wgpuwindow

import (
	"errors"
	"slices"
	"testing"
)

// released is what Close does to the fakes.
var released = []string{"close the surface", "close the window"}

// Close from inside Run, as a host's own quit button would call it, released the
// device and the surface at once, and the turn went on to draw on them: with
// wgpu-native that ends the process.
func TestCloseInsideRunReleasesAfterRunEnds(t *testing.T) {
	tests := []struct {
		name string
		// call has close called from the part of a turn it names.
		call func(test *loopTest, close func())
		want []string
	}{
		{"from Update", func(test *loopTest, close func()) {
			test.host.update = func(tick int) error {
				close()
				return nil
			}
		}, nil},
		{"from Layout", func(test *loopTest, close func()) {
			test.host.layout = close
		}, nil},
		{"from Draw", func(test *loopTest, close func()) {
			test.host.draw = close
		}, []string{"configure 640x480", "acquire", "draw", "present drew=true"}},
		{"from Update of a live resize", func(test *loopTest, close func()) {
			test.system.during = map[int][]event{1: {resized(800, 600)}}
			test.host.update = func(int) error {
				if test.system.inside {
					close()
				}
				return nil
			}
		}, []string{"configure 640x480", "acquire", "draw", "present drew=true", "poll returns"}},
		{"before Update fails", func(test *loopTest, close func()) {
			test.host.update = func(int) error {
				close()
				return errors.New("after the close")
			}
		}, nil},
	}
	for _, one := range tests {
		t.Run(one.name, func(t *testing.T) {
			test := newLoopTest(mapped, nil, nil)
			calls, atClose, updatesAtClose := 0, 0, 0
			one.call(test, func() {
				if calls++; calls > 1 {
					return
				}
				test.window.Close()
				// A second call, as of a deferred Close, is nothing either.
				test.window.Close()
				if slices.Contains(test.log, released[0]) {
					t.Error("Close released the surface while Run was using it")
				}
				atClose, updatesAtClose = len(test.log), test.host.updates
			})

			err := test.window.Run(test.host)

			if err != nil {
				t.Errorf("Run returned %v, want nil as for any close", err)
			}
			if test.host.updates != updatesAtClose {
				t.Errorf("Update was called %d times after Close", test.host.updates-updatesAtClose)
			}
			if slices.Contains(test.log[atClose:], "draw") && one.name != "from Draw" {
				t.Error("Draw was called after Close")
			}
			test.wantLog(t, append(slices.Clone(one.want), released...)...)
			test.window.Close()
			test.wantLog(t, append(slices.Clone(one.want), released...)...)
		})
	}
}

// Two ticks may be owed in one turn; after Close the second is not run.
func TestCloseInsideATickEndsTheTicksOfTheTurn(t *testing.T) {
	test := newLoopTest(mapped, nil)
	test.host.update = func(tick int) error {
		if tick == 1 {
			// The next turn is two ticks late.
			test.system.clock = test.system.clock.Add(2 * tickPeriod)
		}
		if tick == 2 {
			test.window.Close()
		}
		return nil
	}

	test.run(t)

	if test.host.updates != 2 {
		t.Errorf("Update was called %d times, want 2", test.host.updates)
	}
}
