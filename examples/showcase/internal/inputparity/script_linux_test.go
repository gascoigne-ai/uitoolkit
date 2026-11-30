//go:build linux && (amd64 || arm64)

package inputparity

import (
	"errors"
	"fmt"
	"image"

	"github.com/gascoigne-ai/uitoolkit/render"
)

const (
	windowW, windowH = 320, 240
	// startTicks are the ticks before the script, for the window to get on the
	// screen.
	startTicks = 60
	// settleTicks are those a step goes on for once its pointer move has
	// arrived, so that all that was sent before it has. wheelTicks are longer
	// than the 100 ms in which a step of the wheel may drop the next one.
	settleTicks = 4
	wheelTicks  = 12
	focusTicks  = 20
	repeatTicks = 60
	// stepLimit is how many ticks a step waits for its pointer move, ten
	// seconds of them.
	stepLimit = 600
)

// The keycodes of an evdev server the script names.
const (
	keycodeFirst    = 8
	keycodeLast     = 255
	keycodeA        = 38
	keycodeB        = 56
	keycodeC        = 54
	keycodeShiftL   = 50
	keycodeShiftR   = 62
	keycodeControlL = 37
	keycodeCapsLock = 66
	keycodeNumLock  = 77
	keycodeNumpad7  = 79
)

// step is one thing done to a window.
type step struct {
	name string
	// do queues keys and buttons.
	do func(*stage)
	// to is where the pointer is left, in the window; the zero point is a
	// place of the step's own.
	to     image.Point
	settle int
	// typesNothing is that neither window may type in the step.
	typesNothing bool
}

// stage is what a step acts on.
type stage struct {
	server *server
	window uint64
}

func (s *stage) tap(keycode uint32) {
	s.server.key(keycode, true)
	s.server.key(keycode, false)
}

func (s *stage) click(button uint32) {
	s.server.button(button, true)
	s.server.button(button, false)
}

func keys(down bool, keycodes ...uint32) func(*stage) {
	return func(s *stage) {
		for _, keycode := range keycodes {
			s.server.key(keycode, down)
		}
	}
}

// script is what is played into each window. It leaves the keyboard of the
// server as it found it, the locks included, for the second window.
func script() []step {
	steps := []step{{name: "the pointer arrives"}}
	add := func(name string, do func(*stage)) {
		steps = append(steps, step{name: name, do: do, settle: settleTicks})
	}
	// Every key there is, held for a few ticks.
	for keycode := uint32(keycodeFirst); keycode <= keycodeLast; keycode++ {
		add(fmt.Sprintf("keycode %d goes down", keycode), keys(true, keycode))
		add(fmt.Sprintf("keycode %d goes up", keycode), keys(false, keycode))
		if keycode == keycodeCapsLock || keycode == keycodeNumLock {
			add(fmt.Sprintf("keycode %d locks back", keycode), keys(true, keycode))
			add(fmt.Sprintf("keycode %d is released", keycode), keys(false, keycode))
		}
	}
	add("a tap of A within a tick", func(s *stage) { s.tap(keycodeA) })
	add("a tap of Shift within a tick", func(s *stage) { s.tap(keycodeShiftL) })
	add("A is held", keys(true, keycodeA))
	// Longer than the delay before the server repeats a held key, 660 ms.
	steps = append(steps, step{name: "A is held on", settle: repeatTicks, typesNothing: true})
	add("B joins it", keys(true, keycodeB))
	add("both go up", keys(false, keycodeA, keycodeB))
	add("both Shifts go down", keys(true, keycodeShiftL, keycodeShiftR))
	add("the left Shift goes up", keys(false, keycodeShiftL))
	add("A with the right Shift", func(s *stage) { s.tap(keycodeA) })
	add("the right Shift goes up", keys(false, keycodeShiftR))
	add("Control and A go down", keys(true, keycodeControlL, keycodeA))
	add("Control and A go up", keys(false, keycodeA, keycodeControlL))
	// A modifier let go in the tick of a key is still down with it.
	add("Shift and A within one tick", func(s *stage) {
		s.server.key(keycodeShiftL, true)
		s.tap(keycodeA)
		s.server.key(keycodeShiftL, false)
	})
	add("Control goes down", keys(true, keycodeControlL))
	add("Control goes up in the tick of C", func(s *stage) {
		s.server.key(keycodeControlL, false)
		s.tap(keycodeC)
	})
	add("NumLock on", func(s *stage) { s.tap(keycodeNumLock) })
	add("a numpad digit", keys(true, keycodeNumpad7))
	add("the numpad digit goes up", keys(false, keycodeNumpad7))
	add("NumLock off", func(s *stage) { s.tap(keycodeNumLock) })

	for button := uint32(1); button <= 7; button++ {
		wheel := button >= 4
		down := step{name: fmt.Sprintf("button %d goes down", button), settle: settleTicks,
			do: func(s *stage) { s.server.button(button, true) }}
		up := step{name: fmt.Sprintf("button %d goes up", button), settle: settleTicks,
			do: func(s *stage) { s.server.button(button, false) }}
		click := step{name: fmt.Sprintf("button %d clicks within a tick", button), settle: settleTicks,
			do: func(s *stage) { s.click(button) }}
		if wheel {
			down.settle, up.settle, click.settle = wheelTicks, wheelTicks, wheelTicks
		}
		steps = append(steps, down, up, click)
	}
	steps = append(steps,
		step{name: "the pointer moves", to: image.Pt(200, 150), settle: settleTicks},
		step{name: "the pointer goes to the corner", to: image.Pt(windowW-1, windowH-1), settle: settleTicks},
		step{name: "a drag begins", to: image.Pt(40, 40), settle: settleTicks,
			do: func(s *stage) { s.server.button(1, true) }},
		step{name: "the drag leaves the window", to: image.Pt(windowW+50, windowH+30), settle: settleTicks},
		step{name: "the drag is back and ends", to: image.Pt(41, 41), settle: settleTicks,
			do: func(s *stage) { s.server.button(1, false) }},
		step{name: "A and button 1 are held", settle: settleTicks, do: func(s *stage) {
			s.server.key(keycodeA, true)
			s.server.key(keycodeShiftL, true)
			s.server.button(1, true)
		}},
		step{name: "the focus goes while they are held", settle: focusTicks, do: func(s *stage) { s.server.focus(0) }},
		step{name: "they go up without the focus", settle: settleTicks, do: func(s *stage) {
			s.server.key(keycodeA, false)
			s.server.key(keycodeShiftL, false)
			s.server.button(1, false)
		}},
		step{name: "the focus returns", settle: focusTicks, do: func(s *stage) { s.server.focus(s.window) }},
		step{name: "A after the focus", settle: settleTicks, do: func(s *stage) { s.tap(keycodeA) }},
	)
	// Every step moves the pointer, which says its events have arrived, so one
	// without a place of its own gets one no neighbor has.
	for i := range steps {
		if steps[i].to == (image.Point{}) {
			steps[i].to = image.Pt(10+i%200, 10+i%7)
		}
	}
	return steps
}

// record is what a window reported while the script was played into it.
type record struct {
	// Scale is the device scale factor Layout was given.
	Scale float64
	// Steps are the input of each tick, by step.
	Steps [][]render.InputState
}

var errPlayed = errors.New("the script is played")

// player is the host that plays the script, from inside its own Update.
type player struct {
	readInput func() render.InputState
	title     string
	server    *server

	stage           stage
	origin          image.Point
	script          []step
	ticks           int
	current, waited int
	arrived         int
	started         bool
	record          record
}

func (p *player) Layout(width, height int, scale float64) (int, int) {
	p.record.Scale = scale
	return width, height
}

func (p *player) Draw(render.Canvas) bool { return true }

func (p *player) Cursor() render.Cursor { return render.CursorDefault }

func (p *player) Update() error {
	state := p.readInput()
	if p.ticks++; p.ticks < startTicks {
		return nil
	}
	if p.script == nil {
		window, ok := p.server.find(p.server.rootWindow(p.server.display), p.title)
		if !ok {
			return fmt.Errorf("no window named %q", p.title)
		}
		p.stage = stage{server: p.server, window: window}
		p.origin = p.server.origin(window)
		p.server.focus(window)
		p.script = script()
		p.record.Steps = make([][]render.InputState, len(p.script))
		return nil
	}
	// Every tick is recorded: the one a step does its changes in belongs to the
	// step before, as what they do shows from the next one on.
	if p.started {
		p.record.Steps[p.current] = append(p.record.Steps[p.current], state)
	} else if p.current > 0 {
		p.record.Steps[p.current-1] = append(p.record.Steps[p.current-1], state)
	}
	if p.current == len(p.script) {
		return errPlayed
	}
	one := p.script[p.current]
	if !p.started {
		p.started, p.waited, p.arrived = true, 0, 0
		if one.do != nil {
			one.do(&p.stage)
		}
		p.server.move(p.origin.Add(one.to))
		return nil
	}
	if p.arrived > 0 || state.X == one.to.X && state.Y == one.to.Y {
		p.arrived++
	}
	if p.arrived > one.settle {
		p.current, p.started = p.current+1, false
		return nil
	}
	if p.waited++; p.waited > stepLimit {
		return fmt.Errorf("step %q: the pointer did not arrive at %v; the last input was %+v", one.name, one.to, state)
	}
	return nil
}
