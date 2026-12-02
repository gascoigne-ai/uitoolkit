package wgpuwindow

import (
	"errors"
	"image"
	"slices"
	"testing"
)

func resized(width, height int) event {
	return resizeEvent{pixels: image.Pt(width, height), scale: 1}
}

// During a drag the poll does not return, so the frame of a new size is drawn
// from inside it.
func TestResizeDuringPollDrawsOnce(t *testing.T) {
	test := newLoopTest(mapped, nil, nil)
	test.system.during = map[int][]event{1: {resized(800, 600)}}

	test.run(t)

	test.wantLog(t,
		"configure 640x480", "acquire", "draw", "present drew=true",
		// The second poll: a frame of the new size inside it, then the turn
		// after it, which has nothing to configure.
		"configure 800x600", "acquire", "draw", "present drew=true", "poll returns",
		"acquire", "draw", "present drew=true",
		"acquire", "draw", "present drew=true",
	)
	want := []string{"640x480 at 1", "800x600 at 1", "800x600 at 1", "800x600 at 1"}
	if !slices.Equal(test.host.layouts, want) {
		t.Errorf("Layout was given %v, want %v", test.host.layouts, want)
	}
}

// A resize the host makes from its own Update must not run the host inside
// itself.
func TestAResizeDuringATurnIsOnlyRecorded(t *testing.T) {
	test := newLoopTest(mapped)
	var inside bool
	test.host.update = func(tick int) error {
		if inside {
			t.Fatal("Update was called inside Update")
		}
		inside = true
		defer func() { inside = false }()
		if tick == 1 {
			test.system.live([]event{resized(800, 600)})
		}
		return nil
	}

	test.run(t)

	test.wantLog(t, "configure 800x600", "acquire", "draw", "present drew=true")
	if want := []string{"640x480 at 1"}; !slices.Equal(test.host.layouts, want) {
		t.Errorf("Layout was given %v, want %v", test.host.layouts, want)
	}
}

func TestALiveResizeAfterARequestToCloseDrawsNothing(t *testing.T) {
	test := newLoopTest(mapped)
	test.system.during = map[int][]event{1: {phaseEvent{kind: eventCloseRequested}, resized(800, 600)}}

	test.run(t)

	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=true", "poll returns")
	// The host of a window that is closing is not run any more.
	if len(test.host.layouts) != 1 || test.host.updates != 1 {
		t.Errorf("Layout was called %d times and Update %d times, want once each", len(test.host.layouts), test.host.updates)
	}
}

func TestAnErrorInALiveResizeEndsRun(t *testing.T) {
	test := newLoopTest(mapped, nil, nil)
	test.system.during = map[int][]event{1: {resized(800, 600)}}
	broken := errors.New("broken")
	// Only the turn inside the poll fails, so Run can have its error only from
	// there.
	test.host.update = func(int) error {
		if test.system.inside {
			return broken
		}
		return nil
	}

	err := test.window.Run(test.host)

	if !errors.Is(err, broken) {
		t.Errorf("Run returned %v, want the error of Update", err)
	}
	test.wantLog(t, "configure 640x480", "acquire", "draw", "present drew=true", "poll returns")
}

func TestRunSetsTheLiveResizeForAsLongAsItRuns(t *testing.T) {
	test := newLoopTest(mapped)
	var set bool
	test.host.update = func(int) error {
		set = test.system.live != nil
		return nil
	}

	test.run(t)

	if !set || test.system.live != nil {
		t.Errorf("the live resize was set in Run: %v, and is set after it: %v", set, test.system.live != nil)
	}
}
