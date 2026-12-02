package ebitenrender

import (
	"slices"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// schedulerHost asks for the time ask says.
type schedulerHost struct {
	fakeHost
	ask   time.Time
	draws int
	// nothingNew is what WantsDraw says no to.
	nothingNew bool
	waker      render.Waker
	frames     bool
}

func (host *schedulerHost) NextFrame() time.Time        { return host.ask }
func (host *schedulerHost) SetWaker(waker render.Waker) { host.waker = waker }
func (host *schedulerHost) WantsDraw() bool             { return !host.nothingNew }
func (host *schedulerHost) Draw(render.Canvas) bool     { host.draws++; return true }

// pacing records what the game asks of Ebitengine.
type pacing struct {
	modes  []bool
	frames []time.Duration
}

func newSchedulerGame(host *schedulerHost, pace *pacing) *game {
	return &game{host: host, sched: host, screen: NewDevice().NewCanvas(nil),
		setIdle: func(idle bool) { pace.modes = append(pace.modes, idle) },
		frameIn: func(wait time.Duration) { pace.frames = append(pace.frames, wait) },
		now:     func() time.Time { return host.ask.Add(-time.Hour) }}
}

// Between two ticks, the screen has what it had: the host is not drawn for a
// frame no tick and no resize came before.
func TestSchedulerGameDrawsOnlyAfterATickOrAResize(t *testing.T) {
	var pace pacing
	host := &schedulerHost{}
	loop := newSchedulerGame(host, &pace)
	screen := ebiten.NewImage(8, 8)
	loop.Layout(100, 50)
	loop.Draw(screen)
	if host.draws != 1 {
		t.Fatalf("%d draws for the first frame, want 1", host.draws)
	}
	loop.Draw(screen)
	loop.Draw(screen)
	if host.draws != 1 {
		t.Errorf("%d draws with no tick between, want 1", host.draws)
	}
	if err := loop.Update(); err != nil {
		t.Fatal(err)
	}
	loop.Draw(screen)
	if host.draws != 2 {
		t.Errorf("%d draws after a tick, want 2", host.draws)
	}
	loop.Layout(100, 50)
	loop.Draw(screen)
	if host.draws != 2 {
		t.Errorf("%d draws after a Layout of the same size, want 2", host.draws)
	}
	loop.Layout(120, 50)
	loop.Draw(screen)
	if host.draws != 3 {
		t.Errorf("%d draws after a resize, want 3", host.draws)
	}
}

// A host that wants its next turn at the next tick runs at the refresh rate; one
// that wants it later, or never, lets Ebitengine rest until that time or until
// an input.
func TestSchedulerGamePacesByWhatTheHostAsksFor(t *testing.T) {
	asked := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name     string
		ask      time.Time
		wantIdle bool
		wantWait []time.Duration
	}{
		{"now", asked, false, nil},
		{"the next tick", asked.Add(10 * time.Millisecond), false, nil},
		{"a tenth of a second", asked.Add(100 * time.Millisecond), true, []time.Duration{100 * time.Millisecond}},
		{"never", time.Time{}, true, nil},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var pace pacing
			host := &schedulerHost{ask: test.ask}
			loop := newSchedulerGame(host, &pace)
			loop.now = func() time.Time { return asked }
			loop.idle.Store(!test.wantIdle)

			if err := loop.Update(); err != nil {
				t.Fatal(err)
			}
			if len(pace.modes) != 1 || pace.modes[0] != test.wantIdle {
				t.Errorf("modes %v, want one change to idle=%v", pace.modes, test.wantIdle)
			}
			if !slices.Equal(pace.frames, test.wantWait) {
				t.Errorf("frames asked for in %v, want %v", pace.frames, test.wantWait)
			}
		})
	}
}

// A wake runs the host's next turn without waiting for its time.
func TestSchedulerGameWakeSchedulesAFrame(t *testing.T) {
	var pace pacing
	host := &schedulerHost{}
	loop := newSchedulerGame(host, &pace)
	loop.Wake()
	if len(pace.frames) != 1 || pace.frames[0] != 0 {
		t.Errorf("frames %v after a wake, want one at once", pace.frames)
	}
}

// A tick after which the host has nothing new to show draws nothing; a resize
// draws whatever it says.
func TestSchedulerGameSkipsADrawTheHostDoesNotWant(t *testing.T) {
	var pace pacing
	host := &schedulerHost{nothingNew: true}
	loop := newSchedulerGame(host, &pace)
	screen := ebiten.NewImage(8, 8)
	loop.Layout(100, 50)
	loop.Draw(screen)
	if host.draws != 1 {
		t.Fatalf("%d draws for the first frame, want 1: a new size is drawn", host.draws)
	}
	if err := loop.Update(); err != nil {
		t.Fatal(err)
	}
	loop.Draw(screen)
	if host.draws != 1 {
		t.Errorf("%d draws after a tick with nothing new, want 1", host.draws)
	}
	host.nothingNew = false
	if err := loop.Update(); err != nil {
		t.Fatal(err)
	}
	loop.Draw(screen)
	if host.draws != 2 {
		t.Errorf("%d draws after a tick with something new, want 2", host.draws)
	}
}
