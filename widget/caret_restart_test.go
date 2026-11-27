package widget

import (
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/render"
	. "github.com/gascoigne-ai/uitoolkit/view"
)

// blinkRig is a context whose clock the test moves by hand, with a blink that
// last started at t0.
type blinkRig struct {
	ctx     *core.Ctx
	t0, now time.Time
}

func newBlinkRig(t *testing.T) *blinkRig {
	t.Helper()
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rig := &blinkRig{ctx: testCtx(t), t0: start, now: start}
	rig.ctx.Now = func() time.Time { return rig.now }
	rig.ctx.Clipboard = &fakeClipboard{text: "pasted"}
	return rig
}

// frame runs one view tick of root with in.
func (r *blinkRig) frame(root *El, in core.Input) {
	r.ctx.In = in
	Layout(r.ctx, root, 400, 200)
	Update(r.ctx, root)
}

// arm forgets the restarts so far and moves the clock on, so that restarted
// answers for what comes after.
func (r *blinkRig) arm() {
	r.ctx.CaretSince = r.t0
	r.now = r.now.Add(700 * time.Millisecond)
}

// expect fails unless the blink started over now (restart) or not since arm.
func (r *blinkRig) expect(t *testing.T, restart bool) {
	t.Helper()
	want := r.t0
	if restart {
		want = r.now
	}
	if !r.ctx.CaretSince.Equal(want) {
		t.Errorf("restart = %v: CaretSince = %v, want %v", restart, r.ctx.CaretSince, want)
	}
}

func TestTypingShowsTheCaretAndStartsItsBlinkOver(t *testing.T) {
	rig := newBlinkRig(t)
	field := NewTextField("a")
	field.Focused = true
	root := Col(Field(&field, W(200), H(30)))
	rig.frame(root, core.Input{})
	half := rig.ctx.Feel().CaretHalfPeriod
	rig.ctx.CaretSince = rig.t0
	rig.now = rig.t0.Add(half * 3 / 2)
	if rig.ctx.CaretVisible() {
		t.Fatal("before typing: the caret is shown, want the hidden phase")
	}
	rig.frame(root, core.Input{Typed: []rune("b")})
	typedAt := rig.now
	for _, step := range []struct {
		after time.Duration
		want  bool
	}{{0, true}, {half, false}, {2 * half, true}} {
		rig.now = typedAt.Add(step.after)
		if got := rig.ctx.CaretVisible(); got != step.want {
			t.Errorf("%v after typing: visible = %v, want %v", step.after, got, step.want)
		}
	}
}

// fieldScene is one Field in a 400x200 window, 200x30 at the origin.
type fieldScene struct {
	rig      *blinkRig
	field    *TextField
	onChange func()
}

func (s *fieldScene) root() *El {
	return Col(Field(s.field, W(200), H(30),
		OnEnter(func() {}),
		OnChange(func() {
			if s.onChange != nil {
				s.onChange()
			}
		}),
	))
}

// tabRoot is root with a field that keeps Tab.
func (s *fieldScene) tabRoot() *El {
	return Col(Field(s.field, W(200), H(30), OnTab(func(bool) {})))
}

func (s *fieldScene) frame(in core.Input) { s.rig.frame(s.root(), in) }

// menu runs the TextMenu item called label, as the popup does between frames.
func (s *fieldScene) menu(t *testing.T, label string) {
	t.Helper()
	for _, item := range textMenuItems(s.rig.ctx.Clipboard, s.field, nil) {
		if item.Label == label {
			item.Run()
			return
		}
	}
	t.Fatalf("no menu item %q", label)
}

// Points of a fieldScene: endX is past the end of the text, startX before it.
const startX, endX, fieldY, outsideY = 1, 190, 15, 150

func clickIn(posX, clicks int) core.Input {
	return core.Input{X: posX, Y: fieldY, Click: true, Held: true, Clicks: clicks}
}

func TestFieldRestartsCaret(t *testing.T) {
	key := func(edit core.Edit) core.Input { return core.Input{Edits: []core.Edit{edit}} }
	ctrl := func(set func(in *core.Input)) core.Input {
		in := core.Input{Ctrl: true}
		set(&in)
		return in
	}
	act := func(in core.Input) func(*testing.T, *fieldScene) {
		return func(_ *testing.T, s *fieldScene) { s.frame(in) }
	}
	rows := []struct {
		name      string
		unfocused bool
		before    func(t *testing.T, s *fieldScene) // runs before the clock is armed
		act       func(t *testing.T, s *fieldScene) // runs after it
		restart   bool
	}{
		{name: "click into an unfocused field", unfocused: true, act: act(clickIn(endX, 1)), restart: true},
		{name: "click at the caret of the focused field", act: act(clickIn(endX, 1)), restart: true},
		{name: "double click", act: act(clickIn(endX, 2)), restart: true},
		{name: "triple click", act: act(clickIn(endX, 3)), restart: true},
		{name: "drag that moves the cursor",
			before: func(_ *testing.T, s *fieldScene) { s.frame(clickIn(endX, 1)) },
			act:    act(core.Input{X: startX, Y: fieldY, Held: true}), restart: true},
		{name: "typed rune", act: act(core.Input{Typed: []rune("x")}), restart: true},
		{name: "backspace", act: act(key(core.EditBackspace)), restart: true},
		{name: "delete word", act: act(key(core.EditDeleteWordLeft)), restart: true},
		{name: "Left at the start",
			before: func(_ *testing.T, s *fieldScene) { s.field.Cursor = 0; s.frame(core.Input{}) },
			act:    act(key(core.EditLeft)), restart: true},
		{name: "paste", act: act(ctrl(func(in *core.Input) { in.Paste = true })), restart: true},
		{name: "paste with no clipboard",
			before: func(_ *testing.T, s *fieldScene) { s.rig.ctx.Clipboard = nil },
			act:    act(ctrl(func(in *core.Input) { in.Paste = true })), restart: true},
		{name: "cut", act: act(ctrl(func(in *core.Input) { in.Cut = true })), restart: true},
		{name: "undo with no history", act: act(ctrl(func(in *core.Input) { in.Undo = true })), restart: true},
		{name: "redo with no history", act: act(ctrl(func(in *core.Input) { in.Redo = true })), restart: true},
		{name: "select all", act: act(ctrl(func(in *core.Input) { in.SelectAll = true })), restart: true},
		{name: "the app focuses it", unfocused: true,
			act: func(_ *testing.T, s *fieldScene) { s.field.Focused = true; s.frame(core.Input{}) }, restart: true},
		{name: "the app moves the cursor",
			act: func(_ *testing.T, s *fieldScene) { s.field.Cursor = 2; s.frame(core.Input{}) }, restart: true},
		{name: "TextMenu paste",
			act: func(t *testing.T, s *fieldScene) { s.menu(t, "Paste"); s.frame(core.Input{}) }, restart: true},

		{name: "pointer move", act: act(core.Input{X: 50, Y: fieldY})},
		{name: "wheel", act: act(core.Input{X: 50, Y: fieldY, Wheel: 1})},
		{name: "click that blurs", act: act(core.Input{X: 50, Y: outsideY, Click: true, Clicks: 1})},
		{name: "click outside an unfocused field", unfocused: true,
			act: act(core.Input{X: 50, Y: outsideY, Click: true, Clicks: 1})},
		{name: "copy",
			before: func(_ *testing.T, s *fieldScene) { s.field.SelectAll(); s.frame(core.Input{}) },
			act:    act(ctrl(func(in *core.Input) { in.Copy = true }))},
		{name: "escape", act: act(core.Input{Escape: true})},
		{name: "enter with OnEnter", act: act(core.Input{Enter: true, Typed: []rune("\r"), Keys: []render.Key{render.KeyEnter}})},
		{name: "tab with OnTab", act: func(_ *testing.T, s *fieldScene) {
			s.rig.frame(s.tabRoot(), core.Input{Tab: true, Typed: []rune("\t"), Keys: []render.Key{render.KeyTab}})
		}},
		{name: "a Ctrl shortcut with its letter",
			act: act(core.Input{Ctrl: true, Typed: []rune("k"), Keys: []render.Key{render.KeyK}})},
		{name: "a function key", act: act(core.Input{Keys: []render.Key{render.KeyF3}})},
		{name: "right click", act: act(core.Input{X: 50, Y: fieldY, RightClick: true})},
		{name: "drag held still",
			before: func(_ *testing.T, s *fieldScene) {
				s.frame(clickIn(endX, 1))
				s.frame(core.Input{X: startX, Y: fieldY, Held: true})
			},
			act: act(core.Input{X: startX, Y: fieldY, Held: true})},
		{name: "typing without focus", unfocused: true, act: act(core.Input{Typed: []rune("x"), Edits: []core.Edit{core.EditLeft}})},
		{name: "the app rewrites an unfocused field", unfocused: true,
			act: func(_ *testing.T, s *fieldScene) { s.field.Text, s.field.Cursor = "zz", 1; s.frame(core.Input{}) }},
		{name: "the app rewrites the text and keeps the cursor",
			act: func(_ *testing.T, s *fieldScene) { s.field.Text = "HELLO WORLD"; s.frame(core.Input{}) }},
		{name: "the frame after OnChange rewrote the text",
			before: func(_ *testing.T, s *fieldScene) {
				s.onChange = func() { s.field.Text = "ab" } // shorter than the cursor, which Update clamps
				s.frame(core.Input{Typed: []rune("x")})
			},
			act: act(core.Input{})},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			field := NewTextField("hello world")
			field.Focused = !row.unfocused
			scene := &fieldScene{rig: newBlinkRig(t), field: &field}
			scene.frame(core.Input{})
			if row.before != nil {
				row.before(t, scene)
			}
			scene.rig.arm()
			row.act(t, scene)
			scene.rig.expect(t, row.restart)
		})
	}
}

func TestAreaRestartsCaret(t *testing.T) {
	rect := core.Rect{W: 300, H: 100}
	text := strings.Repeat("line\n", 40) + "end"
	type scene struct {
		rig   *blinkRig
		area  *TextArea
		track int // the x of the vertical scrollbar
	}
	frame := func(s *scene, in core.Input) {
		frameInput(s.rig.ctx, in)
		s.area.Update(s.rig.ctx, rect)
	}
	act := func(in core.Input) func(*scene) { return func(s *scene) { frame(s, in) } }
	at := func(posX, posY int) core.Input {
		return core.Input{X: posX, Y: posY, Click: true, Held: true, Clicks: 1}
	}
	trackX := func(s *scene) int { return rect.W - s.area.geometry(s.rig.ctx, rect).barW/2 - 1 }
	rows := []struct {
		name      string
		unfocused bool
		before    func(s *scene)
		act       func(s *scene)
		restart   bool
	}{
		{name: "click into an unfocused editor", unfocused: true, act: act(at(100, 5)), restart: true},
		{name: "click at the caret", before: func(s *scene) { frame(s, at(200, 5)) }, act: act(at(200, 5)), restart: true},
		{name: "typed rune", act: act(core.Input{Typed: []rune("x")}), restart: true},
		{name: "enter", act: act(core.Input{Enter: true}), restart: true},
		{name: "tab indents", act: act(core.Input{Tab: true}), restart: true},
		{name: "Up on the first row", act: act(core.Input{Edits: []core.Edit{core.EditUp}}), restart: true},
		{name: "the app focuses it", unfocused: true,
			act: func(s *scene) { s.area.Focused = true; frame(s, core.Input{}) }, restart: true},

		{name: "click on the vertical track", act: func(s *scene) { frame(s, at(trackX(s), rect.H-3)) }},
		{name: "bar drag", act: func(s *scene) {
			x := trackX(s)
			frame(s, at(x, 3))
			frame(s, core.Input{X: x, Y: 60, Held: true})
			if s.area.ScrollY == 0 {
				t.Fatal("the thumb did not move")
			}
		}},
		{name: "wheel", act: act(core.Input{X: 100, Y: 50, Wheel: -1})},
		{name: "pointer move", act: act(core.Input{X: 100, Y: 50})},
		{name: "escape blurs", act: act(core.Input{Escape: true})},
		{name: "typing without focus", unfocused: true, act: act(core.Input{Typed: []rune("x"), Enter: true, Tab: true})},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			editor := NewTextArea(text)
			editor.Cursor, editor.Focused = 0, !row.unfocused
			s := &scene{rig: newBlinkRig(t), area: &editor}
			frame(s, core.Input{})
			if row.before != nil {
				row.before(s)
			}
			s.rig.arm()
			row.act(s)
			s.rig.expect(t, row.restart)
		})
	}
}

// twoFields is a column of two fields.
func twoFields(first, second *TextField) *El {
	return Col(Field(first, W(200), H(30)), Field(second, W(200), H(30)))
}

// view.Update moves the focus after the fields had their input, so the field
// Tab reaches restarts the blink one tick later.
func TestTabFocusRestartsCaretOnTheNextFrame(t *testing.T) {
	rig := newBlinkRig(t)
	first, second := NewTextField("one"), NewTextField("two")
	first.Focused = true
	root := twoFields(&first, &second)
	rig.frame(root, core.Input{})
	rig.arm()
	rig.frame(root, core.Input{Tab: true})
	if !second.Focused {
		t.Fatal("Tab did not move the focus")
	}
	rig.expect(t, false)
	rig.frame(root, core.Input{})
	rig.expect(t, true)
}

func TestRefocusAfterLeavingTheTreeRestartsCaret(t *testing.T) {
	field, editor := NewTextField("one"), NewTextArea("two")
	rows := []struct {
		name  string
		root  func() *El
		focus *bool
	}{
		{"field", func() *El { return Col(Field(&field, W(200), H(30))) }, &field.Focused},
		{"area", func() *El { return Col(Area(&editor, W(200), H(60))) }, &editor.Focused},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			rig := newBlinkRig(t)
			*row.focus = true
			rig.frame(row.root(), core.Input{})
			rig.frame(Col(), core.Input{}) // gone: the view blurs it
			if *row.focus {
				t.Fatal("the state that left the tree is still focused")
			}
			*row.focus = true
			rig.arm()
			rig.frame(row.root(), core.Input{})
			rig.expect(t, true)
		})
	}
}

func TestOnlyTheFocusedFieldRestartsCaret(t *testing.T) {
	rig := newBlinkRig(t)
	first, second := NewTextField("one"), NewTextField("two")
	first.Focused = true
	root := twoFields(&first, &second)
	rig.frame(root, core.Input{})
	rig.arm()
	second.Text, second.Cursor = "changed", 1
	rig.frame(root, core.Input{})
	rig.expect(t, false)
	rig.frame(root, core.Input{X: 100, Y: 45, Click: true, Clicks: 1})
	rig.expect(t, true)
	rig.arm()
	first.Cursor = 0
	rig.frame(root, core.Input{})
	rig.expect(t, false)
}

func TestCodeFocusLeavesTheCaret(t *testing.T) {
	rig := newBlinkRig(t)
	code := &CodeView{}
	code.SetLines(sampleLines())
	root := Col(Code(code, W(300), H(150)))
	rig.frame(root, core.Input{})
	rig.arm()
	rig.frame(root, core.Input{X: 100, Y: 10, Click: true, Held: true, Clicks: 1})
	if !code.Focused {
		t.Fatal("the click did not focus the code view")
	}
	rig.frame(root, core.Input{Shift: true, Edits: []core.Edit{core.EditRight}})
	rig.frame(root, core.Input{})
	rig.expect(t, false)
}

func TestSteadyCaretStaysSteadyWhileEditing(t *testing.T) {
	rig := newBlinkRig(t)
	rig.ctx.Caret.Steady = true
	field := NewTextField("one")
	field.Focused = true
	root := Col(Field(&field, W(200), H(30)))
	for _, in := range []core.Input{{}, {Typed: []rune("x")}, {Edits: []core.Edit{core.EditLeft}}} {
		rig.frame(root, in)
		rig.now = rig.now.Add(rig.ctx.Feel().CaretHalfPeriod)
		if !rig.ctx.CaretVisible() {
			t.Errorf("after %+v: the steady caret is hidden", in)
		}
		drawn(t, rig.ctx, root, 400, 200)
	}
	if rig.ctx.CaretReads != 0 {
		t.Errorf("CaretReads = %d for a steady caret, want 0", rig.ctx.CaretReads)
	}
}
