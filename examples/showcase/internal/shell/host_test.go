package shell

import (
	"testing"
	"time"

	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/sections"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
)

func newTestHost(t *testing.T, readInput func() render.InputState) *host {
	t.Helper()
	showcase := sections.New(time.Now)
	ctx, err := core.NewCtx(showcase.Theme(), ebitenrender.NewDevice())
	if err != nil {
		t.Fatal(err)
	}
	return newHost(showcase, ctx, readInput)
}

// The canvas stays the window in device pixels whatever the scale step, so
// nothing is resampled; the step shrinks the logical area the view has.
func TestLayoutScalesByDeviceFactorAndStep(t *testing.T) {
	tests := []struct {
		name               string
		device             float64
		step               int
		canvasW, canvasH   int
		scale              float64
		logicalW, logicalH int
	}{
		{"plain", 1, 0, 1024, 720, 1, 1024, 720},
		{"high-density display", 2, 0, 2048, 1440, 2, 1024, 720},
		{"step on a fractional display", 1.5, 3, 1536, 1080, 3, 512, 360},
		{"the last logical pixel may be cut", 2, 1, 2048, 1440, 2.5, 820, 576},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newTestHost(t, func() render.InputState { return render.InputState{X: test.canvasW / 2, Y: test.canvasH / 2} })
			h.showcase.SetScale(test.step)
			canvasW, canvasH := h.Layout(1024, 720, test.device)
			if canvasW != test.canvasW || canvasH != test.canvasH {
				t.Errorf("canvas = %dx%d, want %dx%d", canvasW, canvasH, test.canvasW, test.canvasH)
			}
			if h.ctx.Scale != test.scale {
				t.Errorf("ctx.Scale = %v, want %v", h.ctx.Scale, test.scale)
			}
			if h.width != test.logicalW || h.height != test.logicalH {
				t.Errorf("logical area = %dx%d, want %dx%d", h.width, h.height, test.logicalW, test.logicalH)
			}
			if err := h.Update(); err != nil {
				t.Fatal(err)
			}
			if want := int(float64(test.canvasW/2) / test.scale); h.ctx.In.X != want || h.ctx.Tick != 1 {
				t.Errorf("pointer x = %d, tick %d, want %d and 1", h.ctx.In.X, h.ctx.Tick, want)
			}
		})
	}
}

// h0input is what the input of idleHost reads; a test changes it.
var h0input = render.InputState{X: -1, Y: -1}

// idleHost is a host over the fake renderer, with a clock the test moves.
func idleHost(t *testing.T) (*host, *time.Time) {
	t.Helper()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	showcase := sections.New(func() time.Time { return now })
	ctx, err := core.NewCtx(showcase.Theme(), &stampedDevice{Device: recordingDevice{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx.Now = func() time.Time { return now }
	h := newHost(showcase, ctx, func() render.InputState { return h0input })
	h.now = func() time.Time { return now }
	h.Layout(1024, 720, 1)
	return h, &now
}

// tick runs one tick and draws it, as the renderer does, and says whether the
// frame was new.
func tick(t *testing.T, h *host, now *time.Time) bool {
	t.Helper()
	*now = now.Add(time.Second / 60)
	if err := h.Update(); err != nil {
		t.Fatal(err)
	}
	return h.Draw(rendertest.NewCanvas(1024, 720))
}

// A window with nothing going on draws nothing: its frame is the one before,
// and the renderer keeps that one.
func TestDrawIsNotNewWhenNothingChanges(t *testing.T) {
	for index, section := range sections.Sections {
		t.Run(section.ID, func(t *testing.T) {
			h, now := idleHost(t)
			h.showcase.Select(h.ctx, index)
			// The first frames may make what is cached: masks, glyphs, offscreens.
			for range 5 {
				tick(t, h, now)
			}
			for i := range 3 {
				if tick(t, h, now) {
					t.Fatalf("frame %d after settling is new, with nothing changed", i+1)
				}
			}
		})
	}
}

func TestTheFirstDrawIsNew(t *testing.T) {
	h, now := idleHost(t)
	if !tick(t, h, now) {
		t.Error("the first frame is not new")
	}
}

// The renderer starts a blank layer when the window changes size, and keeps
// what it has when the host draws nothing: a new size must be drawn.
func TestDrawIsNewAfterAResize(t *testing.T) {
	h, now := idleHost(t)
	for range 5 {
		tick(t, h, now)
	}
	h.Layout(900, 700, 1)
	*now = now.Add(time.Second / 60)
	if err := h.Update(); err != nil {
		t.Fatal(err)
	}
	if !h.Draw(rendertest.NewCanvas(900, 700)) {
		t.Error("the frame after a resize is not new")
	}
}

var _ render.Scheduler = (*host)(nil)

// While anything moves the host asks for every tick, as its tick-counted delays
// (the tooltip's) need them; once nothing has for a while it asks for a turn
// ten times a second, which is all a time-driven change needs to show.
func TestNextFrameFollowsActivity(t *testing.T) {
	h0input = render.InputState{X: -1, Y: -1}
	h, now := idleHost(t)
	tick(t, h, now)
	if got := h.NextFrame(); got.After(*now) {
		t.Errorf("right after a new frame the host asks for %v later, want now", got.Sub(*now))
	}
	for *now = now.Add(time.Second / 60); now.Sub(h.lastActive) < settleFor+time.Second; *now = now.Add(time.Second / 60) {
		tick(t, h, now)
	}
	if got := h.NextFrame().Sub(*now); got < 90*time.Millisecond-time.Second/60 || got > idleEvery {
		t.Errorf("idle host asks for a turn in %v, want about %v", got, idleEvery)
	}
	h0input = render.InputState{X: 5, Y: 5}
	tick(t, h, now)
	if got := h.NextFrame(); got.After(*now) {
		t.Errorf("after the pointer moved the host asks for %v later, want now", got.Sub(*now))
	}
	h0input = render.InputState{X: -1, Y: -1}
}

func TestSetWakerKeepsTheWaker(t *testing.T) {
	h, _ := idleHost(t)
	waker := &countingWaker{}
	h.SetWaker(waker)
	h.waker.Wake()
	if waker.wakes != 1 {
		t.Errorf("%d wakes, want 1", waker.wakes)
	}
}

type countingWaker struct{ wakes int }

func (waker *countingWaker) Wake() { waker.wakes++ }

// WantsDraw runs the drawing into a canvas that keeps nothing, so a window with
// nothing new takes no frame from the screen.
func TestWantsDrawIsFalseUntilSomethingChanges(t *testing.T) {
	h0input = render.InputState{X: -1, Y: -1}
	for index, section := range sections.Sections {
		t.Run(section.ID, func(t *testing.T) {
			h, now := idleHost(t)
			h.showcase.Select(h.ctx, index)
			for range 5 {
				tick(t, h, now)
			}
			if h.WantsDraw() {
				t.Fatal("a settled host wants a frame")
			}
			if h.WantsDraw() {
				t.Fatal("asking changed the answer")
			}
			h.showcase.SetThemeID("light")
			*now = now.Add(time.Second / 60)
			if err := h.Update(); err != nil {
				t.Fatal(err)
			}
			if !h.WantsDraw() {
				t.Fatal("a host whose theme changed wants no frame")
			}
			if !h.Draw(rendertest.NewCanvas(1024, 720)) {
				t.Error("asking made the next Draw not new")
			}
		})
	}
}
