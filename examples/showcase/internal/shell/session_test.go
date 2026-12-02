package shell

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/sections"
	"github.com/gascoigne-ai/uitoolkit/render"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
	"github.com/gascoigne-ai/uitoolkit/window"
)

// fakeRenderers is a table of renderers whose windows log into one list, and
// whose script runs inside the Run of their window.
type fakeRenderers struct {
	log     []string
	devices map[string]*ebitenrender.Device
	hosts   map[string][]*host
	// script is what the window of a renderer does inside Run, by name.
	script  map[string]func(host *host) error
	opened  []string
	restart []string
}

func newFakeRenderers() *fakeRenderers {
	return &fakeRenderers{devices: map[string]*ebitenrender.Device{}, hosts: map[string][]*host{}, script: map[string]func(*host) error{}}
}

type fakeRunner struct {
	fake *fakeRenderers
	name string
}

func (runner *fakeRunner) Run(shown render.Host) error {
	runner.fake.log = append(runner.fake.log, "run "+runner.name)
	h := shown.(*host)
	runner.fake.hosts[runner.name] = append(runner.fake.hosts[runner.name], h)
	if script := runner.fake.script[runner.name]; script != nil {
		return script(h)
	}
	return nil
}

func (runner *fakeRunner) Close() { runner.fake.log = append(runner.fake.log, "close "+runner.name) }

func (fake *fakeRenderers) backend(name string) Backend {
	device := ebitenrender.NewDevice()
	fake.devices[name] = device
	return Backend{Device: device, ReadInput: func() render.InputState { return render.InputState{} }, Window: &fakeRunner{fake, name}}
}

func (fake *fakeRenderers) row(name string, runs RunLimit) Renderer {
	return Renderer{Name: name, Runs: runs, Open: func(config window.Config, _ string) (Backend, error) {
		fake.opened = append(fake.opened, name)
		fake.log = append(fake.log, "open "+name)
		return fake.backend(name), nil
	}}
}

func (fake *fakeRenderers) session(active int, rows ...Renderer) *session {
	sess := newSession(rows, active, "lib", idleDesktop())
	sess.restart = func(name string) error { fake.restart = append(fake.restart, name); return nil }
	return sess
}

func TestOpenOfARowThatIsNotBuiltSaysWhyAndNeverOpens(t *testing.T) {
	opened := false
	rows := []Renderer{
		{Name: "gpu", Missing: "not built: build with -tags gpu", Open: func(window.Config, string) (Backend, error) { opened = true; return Backend{}, nil }},
	}

	_, err := Open(rows, "gpu", "")

	if err == nil || err.Error() != `renderer "gpu" not built: build with -tags gpu` {
		t.Fatalf("error = %v", err)
	}
	if opened {
		t.Error("Open of the row was called")
	}
}

func TestRunSwitchesTheBackendAndKeepsTheShowcase(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(0, fake.row("first", RunsOncePerProcess), fake.row("second", RunsMany))
	fake.script["first"] = func(h *host) error {
		h.showcase.SetThemeID("light")
		sess.shown.OnSwitch(1)
		return nil
	}

	if err := sess.run(fake.backend("first")); err != nil {
		t.Fatal(err)
	}

	want := []string{"run first", "close first", "open second", "run second", "close second"}
	if !slices.Equal(fake.log, want) {
		t.Errorf("calls:\n  %s\nwant:\n  %s", strings.Join(fake.log, "\n  "), strings.Join(want, "\n  "))
	}
	first, second := fake.hosts["first"][0], fake.hosts["second"][0]
	if first.showcase != second.showcase || second.showcase.Prefs.Theme != "light" {
		t.Errorf("the showcase was not kept: same %v, theme %q", first.showcase == second.showcase, second.showcase.Prefs.Theme)
	}
	// The device is the renderer's, wrapped to tell the frames apart.
	if stamped, ok := second.ctx.Device.(*stampedDevice); !ok || stamped.Device != fake.devices["second"] {
		t.Error("the second host draws with the device of the first renderer")
	}
}

func TestRunEndsWhenTheWindowClosesWithoutASwitch(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(0, fake.row("first", RunsMany), fake.row("second", RunsMany))

	if err := sess.run(fake.backend("first")); err != nil {
		t.Fatal(err)
	}

	if want := []string{"run first", "close first"}; !slices.Equal(fake.log, want) {
		t.Errorf("calls %v, want %v", fake.log, want)
	}
}

func TestRunReturnsTheErrorOfTheWindowAndDoesNotSwitch(t *testing.T) {
	fake := newFakeRenderers()
	failed := errors.New("the window failed")
	sess := fake.session(0, fake.row("first", RunsMany), fake.row("second", RunsMany))
	fake.script["first"] = func(h *host) error { sess.shown.OnSwitch(1); return failed }

	err := sess.run(fake.backend("first"))

	if !errors.Is(err, failed) || len(fake.opened) != 0 {
		t.Errorf("error %v, opened %v: want the window's error and no open", err, fake.opened)
	}
}

func TestRunReturnsTheErrorOfOpeningTheNextRenderer(t *testing.T) {
	fake := newFakeRenderers()
	failed := errors.New("no such library")
	second := Renderer{Name: "second", Open: func(window.Config, string) (Backend, error) { return Backend{}, failed }}
	sess := fake.session(0, fake.row("first", RunsMany), second)
	fake.script["first"] = func(*host) error { sess.shown.OnSwitch(1); return nil }

	err := sess.run(fake.backend("first"))

	if !errors.Is(err, failed) || !strings.Contains(err.Error(), "second") {
		t.Errorf("error = %v, want it to name the renderer and wrap the cause", err)
	}
}

// Ebitengine runs once per process: the way back to a row that ran starts the
// program again, and its window is not opened in this process.
func TestARowThatRunsOncePerProcessIsRestartedNotEnteredAgain(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(0, fake.row("once", RunsOncePerProcess), fake.row("many", RunsMany))
	fake.script["once"] = func(*host) error { sess.shown.OnSwitch(1); return nil }
	fake.script["many"] = func(*host) error { sess.shown.OnSwitch(0); return nil }

	if err := sess.run(fake.backend("once")); err != nil {
		t.Fatal(err)
	}

	if want := []string{"once"}; !slices.Equal(fake.restart, want) {
		t.Errorf("restarted %v, want %v", fake.restart, want)
	}
	if want := []string{"many"}; !slices.Equal(fake.opened, want) {
		t.Errorf("opened %v, want %v: the row that ran must not open again", fake.opened, want)
	}
	if last := fake.log[len(fake.log)-1]; last != "close many" {
		t.Errorf("the window of the last renderer was left open: %v", fake.log)
	}
}

func TestARowThatRunsOncePerProcessOpensInProcessWhenItHasNotRun(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(0, fake.row("many", RunsMany), fake.row("once", RunsOncePerProcess))
	fake.script["many"] = func(*host) error { sess.shown.OnSwitch(1); return nil }

	if err := sess.run(fake.backend("many")); err != nil {
		t.Fatal(err)
	}

	if len(fake.restart) != 0 || !slices.Equal(fake.opened, []string{"once"}) {
		t.Errorf("restarted %v, opened %v: want one open in this process", fake.restart, fake.opened)
	}
}

func TestSwitchRequestsOfTheActiveOrAMissingRowAreIgnored(t *testing.T) {
	fake := newFakeRenderers()
	missing := Renderer{Name: "gone", Missing: "not built: build with -tags gone"}
	sess := fake.session(0, fake.row("first", RunsMany), missing)
	fake.script["first"] = func(*host) error {
		sess.shown.OnSwitch(0)
		sess.shown.OnSwitch(1)
		sess.shown.OnSwitch(7)
		return nil
	}

	if err := sess.run(fake.backend("first")); err != nil {
		t.Fatal(err)
	}

	if want := []string{"run first", "close first"}; !slices.Equal(fake.log, want) {
		t.Errorf("calls %v, want %v", fake.log, want)
	}
}

func TestTheHostTellsWhichRenderersAreOffAndWhichRestart(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(1,
		fake.row("once", RunsOncePerProcess),
		fake.row("many", RunsMany),
		Renderer{Name: "gone", Missing: "not built: build with -tags gone"},
		fake.row("fresh", RunsOncePerProcess),
	)
	sess.rows[0].ran = true
	sess.rows[1].ran = true

	got := sess.sectionsHost(fake.backend("many"))

	want := []sections.RendererChoice{
		{Name: "once", Restarts: true},
		{Name: "many"},
		{Name: "gone", Why: "not built: build with -tags gone"},
		{Name: "fresh"},
	}
	if !slices.Equal(got.Renderers, want) || got.Active != 1 {
		t.Errorf("renderers %+v active %d, want %+v active 1", got.Renderers, got.Active, want)
	}
}

func TestAProgramOfOneRendererOffersOnlyThatOne(t *testing.T) {
	fake := newFakeRenderers()
	sess := fake.session(0, fake.row("only", RunsMany))

	got := sess.sectionsHost(fake.backend("only"))

	if want := []sections.RendererChoice{{Name: "only"}}; !slices.Equal(got.Renderers, want) {
		t.Errorf("renderers %+v, want %+v", got.Renderers, want)
	}
}

func TestRestartArgsReplaceTheRendererFlagAndKeepTheRest(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"none", nil, []string{"-renderer=wgpu"}},
		{"joined", []string{"-renderer=ebiten", "-wgpu-lib", "/x.so"}, []string{"-wgpu-lib", "/x.so", "-renderer=wgpu"}},
		{"separate", []string{"-wgpu-lib=/x.so", "--renderer", "ebiten"}, []string{"-wgpu-lib=/x.so", "-renderer=wgpu"}},
		{"double dash joined", []string{"--renderer=ebiten"}, []string{"-renderer=wgpu"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := restartArgs(test.args, "wgpu"); !slices.Equal(got, test.want) {
				t.Errorf("restartArgs = %v, want %v", got, test.want)
			}
		})
	}
}
