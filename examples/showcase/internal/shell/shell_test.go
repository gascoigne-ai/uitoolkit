package shell

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	ebitenrender "github.com/gascoigne-ai/uitoolkit/backend/ebiten"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/render"
	"github.com/gascoigne-ai/uitoolkit/window"
)

func TestToleranceOfAShotIsItsOwnElseTheDefault(t *testing.T) {
	standard := rendertest.Tolerance{NoiseFloor: 1}
	own := rendertest.Tolerance{NoiseFloor: 2, MaxPixels: 3, MaxDelta: 4}
	opened := Backend{Tolerance: standard, Tolerances: map[string]rendertest.Tolerance{"buttons": own}}
	for shot, want := range map[string]rendertest.Tolerance{"buttons": own, "text": standard} {
		if got := opened.ToleranceOf(shot); got != want {
			t.Errorf("ToleranceOf(%q) = %+v, want %+v", shot, got, want)
		}
	}
}

// A window of the wgpu renderer holds a device and a library until closed.
func TestRunClosesTheBackendAfterItsWindow(t *testing.T) {
	failed := errors.New("the window failed")
	var calls []string
	opened := Backend{
		Device:    ebitenrender.NewDevice(),
		ReadInput: func() render.InputState { return render.InputState{} },
		Window:    &recordingWindow{calls: &calls, runErr: failed},
	}

	err := newSession([]Renderer{{Name: "only"}}, 0, "", idleDesktop()).run(opened)

	if !errors.Is(err, failed) {
		t.Errorf("Run = %v, want the error of the window", err)
	}
	if len(calls) != 2 || calls[0] != "run" || calls[1] != "close" {
		t.Errorf("calls = %v, want run, then close", calls)
	}
}

// recordingWindow is a window.Runner that logs its calls.
type recordingWindow struct {
	calls  *[]string
	runErr error
}

func (fake *recordingWindow) Run(render.Host) error {
	*fake.calls = append(*fake.calls, "run")
	return fake.runErr
}

func (fake *recordingWindow) Close() { *fake.calls = append(*fake.calls, "close") }

// describes is what of a config the rows must agree on.
func describes(config window.Config) string {
	width, height := config.Size()
	minWidth, minHeight := config.MinSize()
	return fmt.Sprintf("%q %dx%d min %dx%d resizable=%v fullscreen=%v icons=%d", config.Title(), width, height,
		minWidth, minHeight, config.Resizable(), config.Fullscreen(), len(config.Icon()))
}

func TestWindowConfigIsTheShowcaseWindow(t *testing.T) {
	want := `"Toolkit showcase" 1024x720 min 0x0 resizable=true fullscreen=false icons=0`

	if got := describes(WindowConfig()); got != want {
		t.Errorf("WindowConfig is %s, want %s", got, want)
	}
}

// Every row opens the same window, so the showcase is one program on any
// renderer.
func TestEveryRendererOpensWithTheShellsWindowConfig(t *testing.T) {
	var seen []string
	row := func(name string) Renderer {
		return Renderer{Name: name, Open: func(config window.Config, library string) (Backend, error) {
			seen = append(seen, name+": "+describes(config)+" library "+library)
			return Backend{}, nil
		}}
	}
	rows := []Renderer{row("one"), row("two")}

	for _, name := range []string{"one", "two"} {
		if _, err := Open(rows, name, "lib"); err != nil {
			t.Fatal(err)
		}
	}

	for _, line := range seen {
		_, got, _ := strings.Cut(line, ": ")
		got, _, _ = strings.Cut(got, " library ")
		if got != describes(WindowConfig()) {
			t.Errorf("%s, want the config of WindowConfig", line)
		}
	}
	if len(seen) != 2 || !strings.HasSuffix(seen[0], "library lib") {
		t.Errorf("rows opened: %q, want both, with the library", seen)
	}
}
