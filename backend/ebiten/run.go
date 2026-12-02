package ebitenrender

import (
	"sync/atomic"
	"time"

	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is a render.Host as an ebiten.Game. A Close of its window ends the
// run at the end of an Update. screen is one canvas, pointed at
// the screen ebiten hands over in each frame.
//
// A host that is a render.Scheduler is run at the pace it asks for. While it
// wants the next tick, Ebitengine runs at the refresh rate. When it wants its
// next turn later, or never, the game rests in Ebitengine's minimum mode, which
// runs a frame only for an input or a ScheduleFrame: one is scheduled for the
// host's time, and a Wake schedules one at once. Frames in the minimum mode have
// a tick each, so a frame with none before it draws nothing. The mode is
// deprecated in Ebitengine, which says to clear the screen less instead, and
// does not tell how it behaves on every window system.
type game struct {
	window *Window // nil when the game is not run by a Window
	host   render.Host
	screen *Canvas
	// sched is the host when it is a render.Scheduler, else nil.
	sched render.Scheduler
	// setIdle sets the resting mode and frameIn schedules a frame after wait, as
	// ebiten does, but for a test; now is the clock.
	setIdle func(idle bool)
	frameIn func(wait time.Duration)
	now     func() time.Time
	// idle is whether the game rests; Wake is called from any goroutine.
	idle atomic.Bool
	// updated is set by a tick, and owed by a size the host has not drawn at:
	// the frame after either draws, and no other.
	updated, owed bool
	width, height int
}

var _ ebiten.Game = (*game)(nil)

// newGame is the game that runs host for win.
func newGame(win *Window, host render.Host) *game {
	loop := &game{window: win, host: host, screen: NewDevice().NewCanvas(nil), now: time.Now,
		setIdle: setRestingMode, frameIn: scheduleFrameIn}
	if sched, ok := host.(render.Scheduler); ok {
		loop.sched = sched
		sched.SetWaker(loop)
	}
	return loop
}

// setRestingMode puts Ebitengine to rest, which only an input or a scheduled
// frame ends, or back at the refresh rate.
func setRestingMode(idle bool) {
	if idle {
		ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
		return
	}
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOn)
}

// scheduleFrameIn makes Ebitengine run a frame after wait, from any goroutine.
func scheduleFrameIn(wait time.Duration) {
	if wait <= 0 {
		ebiten.ScheduleFrame()
		return
	}
	time.AfterFunc(wait, ebiten.ScheduleFrame)
}

// nextTickSlack is how far from now a host's time may be and still be the next
// tick: a tick and a half at the refresh rate.
const nextTickSlack = 3 * time.Second / (2 * 60)

// pace sets the mode for the time the host asked for.
func (g *game) pace() {
	asked := g.sched.NextFrame()
	wait := asked.Sub(g.now())
	resting := asked.IsZero() || wait > nextTickSlack
	if g.idle.Swap(resting) != resting {
		g.setIdle(resting)
	}
	if resting && !asked.IsZero() {
		g.frameIn(wait)
	}
}

// Wake implements render.Waker: a frame runs now, which ebiten.ScheduleFrame
// allows from any goroutine.
func (g *game) Wake() { g.frameIn(0) }

// Layout implements ebiten.Game.
func (g *game) Layout(width, height int) (int, int) {
	if width != g.width || height != g.height {
		g.width, g.height, g.owed = width, height, true
	}
	return g.host.Layout(width, height, ebiten.Monitor().DeviceScaleFactor())
}

// Update implements ebiten.Game.
func (g *game) Update() error {
	g.updated = true
	if err := g.host.Update(); err != nil {
		return err
	}
	ebiten.SetCursorShape(cursorShapes[g.host.Cursor()])
	if g.sched != nil {
		g.pace()
	}
	if g.window != nil && g.window.phase == phaseClosing {
		return ebiten.Termination
	}
	return nil
}

// Draw implements ebiten.Game. The screen is not cleared, so a frame the host
// skips keeps the previous one; what the host reports is counted, for the rate
// of its window. For a Scheduler host only the frame after a tick or a resize
// draws.
func (g *game) Draw(screen *ebiten.Image) {
	if g.sched != nil {
		if !g.updated && !g.owed {
			return
		}
		wanted := g.owed || g.sched.WantsDraw()
		g.updated, g.owed = false, false
		if !wanted {
			return
		}
	}
	g.screen.dst = screen
	if g.host.Draw(g.screen) && g.window != nil {
		g.window.drawn.Note(time.Now())
	}
}
