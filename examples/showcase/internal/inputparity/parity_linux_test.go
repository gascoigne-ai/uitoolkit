//go:build linux && (amd64 || arm64)

package inputparity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/render"
	ebitenrender "github.com/gascoigne-ai/uitoolkit/renderer/ebiten"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window"
	neutral "github.com/gascoigne-ai/uitoolkit/window"
)

const (
	// childVariable names the renderer a child process of the test plays the
	// script into, and recordVariable the file it writes what it saw to. Each
	// renderer gets a process of its own: neither shares its connection to the
	// server or its main thread.
	childVariable  = "UITOOLKIT_PARITY_RENDERER"
	recordVariable = "UITOOLKIT_PARITY_RECORD"
	// requiredVariable set to 1 turns a missing library, server or libXtst
	// from a skip into a failure.
	requiredVariable = "UITOOLKIT_WGPU_REQUIRED"
	title            = "input parity"
	childTimeout     = 5 * time.Minute
	sandboxPrefix    = "showcase-parity-test-"
)

// userDirectories are where a program keeps the files of its user.
var userDirectories = []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"}

// playerConfig is the window both renderers open, so that the parity of what
// they report is that of one window.
var playerConfig = neutral.NewConfig(neutral.Title(title), neutral.Size(windowW, windowH))

// players open a window of each renderer and play the script into it.
var players = map[string]func(*player) error{
	"ebiten": func(played *player) error {
		opened := ebitenrender.NewWindow(playerConfig)
		defer opened.Close()
		played.readInput = ebitenrender.ReadInput
		return opened.Run(played)
	},
	"wgpu": func(played *player) error {
		opened, err := wgpuwindow.New(playerConfig, wgpuwindow.LibraryPath(os.Getenv(shell.LibraryVariable)))
		if err != nil {
			return err
		}
		defer opened.Close()
		played.readInput = opened.ReadInput
		return opened.Run(played)
	},
}

func playChild(renderer, into string) error {
	open, ok := players[renderer]
	if !ok {
		return fmt.Errorf("no renderer %q", renderer)
	}
	connection, err := openServer()
	if err != nil {
		return err
	}
	defer connection.close()
	played := &player{title: title, server: connection}
	if err := open(played); !errors.Is(err, errPlayed) {
		return fmt.Errorf("the window ended with %v", err)
	}
	written, err := json.Marshal(played.record)
	if err != nil {
		return err
	}
	return os.WriteFile(into, written, 0o600)
}

// TestMain, in the test itself, holds a connection to an opted-in server for
// the whole run: Xvfb resets when its last client leaves, as between two tests,
// and refuses a connection made meanwhile. A server that is refused is not
// held; the tests say why.
func TestMain(suite *testing.M) {
	if renderer := os.Getenv(childVariable); renderer != "" {
		// Ebitengine runs on the main goroutine, which this is.
		if err := playChild(renderer, os.Getenv(recordVariable)); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}
	root, err := os.MkdirTemp("", sandboxPrefix)
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range userDirectories {
		path := filepath.Join(root, strings.ToLower(name))
		if err := errors.Join(os.MkdirAll(path, 0o700), os.Setenv(name, path)); err != nil {
			log.Fatal(err)
		}
	}
	// Offline: a missing wgpu-native is not downloaded.
	if err := os.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1"); err != nil {
		log.Fatal(err)
	}
	held, refused := openServer()
	code := suite.Run()
	if refused == nil {
		held.close()
	}
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := os.RemoveAll(root); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

// sandboxed is the environment of a child, with HOME and the XDG directories
// in a directory of the test.
func sandboxed(t *testing.T) []string {
	t.Helper()
	root := t.TempDir()
	environment := os.Environ()
	for _, name := range userDirectories {
		path := filepath.Join(root, strings.ToLower(name))
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		environment = append(environment, name+"="+path)
	}
	return environment
}

func recordOf(t *testing.T, renderer string) record {
	t.Helper()
	into := filepath.Join(t.TempDir(), renderer+".json")
	ctx, cancel := context.WithTimeout(t.Context(), childTimeout)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0])
	child.Env = append(sandboxed(t), childVariable+"="+renderer, recordVariable+"="+into)
	if output, err := child.CombinedOutput(); err != nil {
		t.Fatalf("the %s window: %v\n%s", renderer, err, output)
	}
	written, err := os.ReadFile(into)
	if err != nil {
		t.Fatal(err)
	}
	var seen record
	if err := json.Unmarshal(written, &seen); err != nil {
		t.Fatal(err)
	}
	return seen
}

// knownDifferences are the steps where the wgpu window is meant to differ from
// Ebitengine, by the step's name.
var knownDifferences = map[string]string{
	// A key is a place on the keyboard (physicalKeys in the window package), not
	// what the keyboard mapping of the server binds there: xkeyboard-config 2.49
	// binds keycode 93 to F24, which Ebitengine reports and the window does not.
	"keycode 93 goes down": "keycode 93 has no key in the window's static table",
}

// TestWindowInputMatchesEbiten plays one script of XTEST events into a window
// of each renderer and holds what the two report to be the same: for every
// step, all but the tick on which its events landed.
func TestWindowInputMatchesEbiten(t *testing.T) {
	// Only a run that opted a display in goes on, and it may not skip but for
	// want of wgpu-native where that is not required: the Makefile line, which
	// alone opts in, could otherwise pass without having run.
	if os.Getenv(privateDisplayVariable) == "" {
		t.Skipf("%s is not set: the script types every key there is, so it runs on the private server make test starts", privateDisplayVariable)
	}
	// The connection is held across the two processes: Xvfb resets when its
	// last client leaves, and refuses a connection made meanwhile.
	held, err := openServer()
	if err != nil {
		t.Fatal(err)
	}
	defer held.close()
	defer held.stopRepeating()()
	probe, err := wgpuwindow.New(neutral.NewConfig(), wgpuwindow.LibraryPath(os.Getenv(shell.LibraryVariable)))
	if err != nil {
		if os.Getenv(requiredVariable) == "1" {
			t.Fatalf("%s=1: no wgpu window: %v", requiredVariable, err)
		}
		t.Skipf("no wgpu window (run make wgpu-native): %v", err)
	}
	probe.Close()

	steps := script()
	reference, got := recordOf(t, "ebiten"), recordOf(t, "wgpu")

	for renderer, seen := range map[string]record{"ebiten": reference, "wgpu": got} {
		if seen.Scale != 1 {
			t.Fatalf("%s: the scale is %v; the two windows are compared at scale 1", renderer, seen.Scale)
		}
		if len(seen.Steps) != len(steps) {
			t.Fatalf("%s: %d steps recorded, of %d", renderer, len(seen.Steps), len(steps))
		}
		for _, problem := range broken(names(steps), seen.Steps) {
			t.Errorf("%s: %s", renderer, problem)
		}
		for i, one := range steps {
			if typed := typedIn(seen.Steps[i]); one.typesNothing && typed != "" {
				t.Errorf("%s: step %q typed %q: the server repeats keys", renderer, one.name, typed)
			}
		}
	}
	reported, differing := 0, 0
	for i, one := range steps {
		want, have := summarize(lastBefore(reference.Steps, i), reference.Steps[i]), summarize(lastBefore(got.Steps, i), got.Steps[i])
		if want == have {
			continue
		}
		if reason, known := knownDifferences[one.name]; known {
			t.Logf("step %q differs, as it is known to: %s", one.name, reason)
			continue
		}
		if differing++; differing <= 40 {
			t.Errorf("step %q:\n  ebiten %s\n  wgpu   %s", one.name, want, have)
		}
	}
	if differing > 40 {
		t.Errorf("%d steps differ in all", differing)
	}
	// A script nothing arrives from would compare equal.
	for _, seen := range reference.Steps {
		for _, tick := range seen {
			reported += len(tick.Down) + len(tick.Typed) + int(tick.ButtonsPressed)
		}
	}
	if reported < 500 {
		t.Errorf("only %d keys, characters and buttons were reported over the whole script", reported)
	}
}

// lastBefore is the input of the last tick of the step before step i.
func lastBefore(steps [][]render.InputState, i int) render.InputState {
	if i == 0 || len(steps[i-1]) == 0 {
		return render.InputState{}
	}
	return steps[i-1][len(steps[i-1])-1]
}

func typedIn(ticks []render.InputState) string {
	var typed []rune
	for _, tick := range ticks {
		typed = append(typed, tick.Typed...)
	}
	return string(typed)
}

func names(steps []step) []string {
	found := make([]string, len(steps))
	for i, one := range steps {
		found[i] = one.name
	}
	return found
}
