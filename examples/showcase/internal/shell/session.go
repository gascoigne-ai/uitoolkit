package shell

import (
	"fmt"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/sections"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// slot is a row of the table and whether a window of it ran in this process.
type slot struct {
	Renderer
	ran bool
}

// noRow is the value of session.next when no switch was asked for.
const noRow = -1

// session is the life of one showcase program: the windows of its renderers,
// one after the other, over one sections.Showcase, so that what the user chose
// and typed stays when the renderer changes. It is used by the goroutine of the
// window.
//
// There are never two windows: a switch asked inside Update closes the window,
// and the next one opens after Run returned. A renderer that RunsOncePerProcess
// and ran is never entered again; the session restarts the program instead,
// which loses what the showcase held.
type session struct {
	rows   []slot
	active int
	// next is the row asked for, or noRow.
	next int
	// library is the -wgpu-lib the rows open with.
	library string
	// restart starts the program again drawing with the named renderer and does
	// not return when it worked; a test sets a fake.
	restart func(name string) error
	// current is the window that runs, and closed says it was closed already,
	// so that a switch asked inside Update closes it once.
	current window.Runner
	closed  bool
	// shown is the host the showcase was last given.
	shown sections.Host
	// desktop is what the report asks of the desktop; Main starts its key
	// repeat read before the first window.
	desktop desktopReader
}

func newSession(renderers []Renderer, active int, library string, desktop desktopReader) *session {
	rows := make([]slot, len(renderers))
	for i, row := range renderers {
		rows[i] = slot{Renderer: row}
	}
	return &session{
		rows: rows, active: active, next: noRow, library: library,
		restart: restartProgram, desktop: desktop,
	}
}

// run runs the showcase in opened, the backend of the active row, and in the
// ones the user switches to, until a window closes without a switch. It
// releases every window.
func (sess *session) run(opened Backend) error {
	showcase := sections.New(time.Now)
	for {
		sess.rows[sess.active].ran = true
		sess.next = noRow
		if err := sess.runWindow(showcase, opened); err != nil || sess.next == noRow {
			return err
		}
		target := sess.next
		if sess.restarts(target) {
			return sess.restart(sess.rows[target].Name)
		}
		var err error
		if opened, err = sess.rows[target].Open(WindowConfig(), sess.library); err != nil {
			return fmt.Errorf("switch to %s: %w", sess.rows[target].Name, err)
		}
		sess.active = target
	}
}

// runWindow runs the showcase in the window of opened, which it closes.
func (sess *session) runWindow(showcase *sections.Showcase, opened Backend) error {
	sess.current, sess.closed = opened.Window, false
	defer sess.closeWindow()
	ctx, err := core.NewCtx(showcase.Theme(), &stampedDevice{Device: opened.Device})
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	ctx.Stats = &core.DrawStats{}
	ctx.Clipboard = core.SystemClipboard()
	sess.shown = sess.sectionsHost(opened)
	showcase.SetHost(sess.shown)
	return opened.Window.Run(newHost(showcase, ctx, opened.ReadInput))
}

func (sess *session) closeWindow() {
	if sess.closed {
		return
	}
	sess.closed = true
	sess.current.Close()
}

// switchTo asks for the row at index: it is noted and the window closes, which
// ends its Run. The active row, a missing one and an index outside the table
// ask for nothing.
func (sess *session) switchTo(index int) {
	if index < 0 || index >= len(sess.rows) || index == sess.active || sess.rows[index].Missing != "" {
		return
	}
	sess.next = index
	sess.closeWindow()
}

// restarts is whether entering the row takes a new process: it ran here, and it
// cannot run twice.
func (sess *session) restarts(index int) bool {
	row := sess.rows[index]
	return row.Runs == RunsOncePerProcess && row.ran && index != sess.active
}

// sectionsHost is what the System page is told: the rows with why they are off
// or that they restart, the active one and the report of opened.
func (sess *session) sectionsHost(opened Backend) sections.Host {
	choices := make([]sections.RendererChoice, len(sess.rows))
	for i, row := range sess.rows {
		choices[i] = sections.RendererChoice{Name: row.Name, Why: row.Missing, Restarts: sess.restarts(i)}
	}
	return sections.Host{
		Renderers: choices, Active: sess.active,
		ReadSystem: sess.desktop.reporter(opened).read, OnSwitch: sess.switchTo,
	}
}
