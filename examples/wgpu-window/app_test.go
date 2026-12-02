package main

import (
	"image"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/core"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// TestMain keeps the tests, and the clipboard of the text field, away from the
// user's state.
func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", "wgpu-window-test-")
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		if err := os.Setenv(name, filepath.Join(root, name)); err != nil {
			log.Fatal(err)
		}
	}
	// Offline: a missing wgpu-native is not downloaded.
	if err := os.Setenv("UITOOLKIT_WGPU_NO_DOWNLOAD", "1"); err != nil {
		log.Fatal(err)
	}
	code := suite.Run()
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := os.RemoveAll(root); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

// testDevice is a device with no GPU.
type testDevice struct{}

func (testDevice) NewFontSource(data []byte) (render.FontSource, error) {
	return text.NewFontSource(data)
}

func (testDevice) NewOffscreen(width, height int) render.Offscreen {
	return rendertest.NewOffscreen(width, height)
}

func (testDevice) NewImage(source image.Image) render.Image {
	return &rendertest.Image{Rect: source.Bounds()}
}

// harness is the app fed one scripted input state a tick.
type harness struct {
	*app
	input         render.InputState
	width, height int
}

func newHarness(t *testing.T, scale float64) *harness {
	t.Helper()
	shown := &harness{}
	made, err := newApp(testDevice{}, func() render.InputState { return shown.input }, core.Repeat{})
	if err != nil {
		t.Fatal(err)
	}
	shown.app = made
	shown.width, shown.height = made.Layout(480, 220, scale)
	return shown
}

func (shown *harness) tick(t *testing.T, input render.InputState) {
	t.Helper()
	input.TPS = 60
	shown.input = input
	if err := shown.Update(); err != nil {
		t.Fatal(err)
	}
}

// find returns a pixel inside the drawn text.
func (shown *harness) find(label string) (int, int, bool) {
	canvas := rendertest.NewCanvas(shown.width, shown.height)
	shown.Draw(canvas)
	for _, op := range canvas.Ops() {
		if drawn, ok := op.(rendertest.DrawText); ok && drawn.Text == label {
			return int(drawn.Left) + 2, int(drawn.Top) + 2, true
		}
	}
	return 0, 0, false
}

func TestWgpuLibComesFromTheFlagOrElseTheVariable(t *testing.T) {
	for _, tc := range []struct {
		name, variable, want string
		arguments            []string
	}{
		{name: "neither"},
		{name: "variable", variable: "/x", want: "/x"},
		{name: "flag wins", variable: "/x", arguments: []string{"-wgpu-lib", "/y"}, want: "/y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(libraryVariable, tc.variable)
			got, err := parse(tc.arguments, io.Discard)
			if err != nil || got != tc.want {
				t.Errorf("parse(%v) = %q, %v, want %q", tc.arguments, got, err, tc.want)
			}
		})
	}
}

func TestLayoutSetsTheScaleAndKeepsTheViewLogical(t *testing.T) {
	shown := newHarness(t, 1)
	width, height := shown.Layout(400, 300, 2)
	if width != 800 || height != 600 || shown.ctx.Scale != 2 || shown.app.width != 400 || shown.app.height != 300 {
		t.Errorf("canvas %dx%d, scale %v, view %dx%d, want 800x600, 2, 400x300",
			width, height, shown.ctx.Scale, shown.app.width, shown.app.height)
	}
}

func TestClickingTheButtonCountsUp(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		shown := newHarness(t, scale)
		x, y, ok := shown.find("Count")
		if !ok {
			t.Fatalf("scale %v: no Count button drawn", scale)
		}
		shown.tick(t, render.InputState{X: x, Y: y})
		shown.tick(t, render.InputState{X: x, Y: y, Buttons: render.MouseLeft, ButtonsPressed: render.MouseLeft})
		shown.tick(t, render.InputState{X: x, Y: y})
		if _, _, ok := shown.find("Clicked 1 times"); !ok {
			t.Errorf("scale %v: %d clicks, want the text %q", scale, shown.clicks, "Clicked 1 times")
		}
	}
}

func TestTypedCharactersGoIntoTheField(t *testing.T) {
	shown := newHarness(t, 1)
	shown.tick(t, render.InputState{Typed: []rune("Ada")})
	if shown.name.Text != "Ada" {
		t.Errorf("field holds %q, want %q", shown.name.Text, "Ada")
	}
}

func TestDrawAlwaysReportsANewFrame(t *testing.T) {
	shown := newHarness(t, 1)
	for range 2 {
		if !shown.Draw(rendertest.NewCanvas(shown.width, shown.height)) {
			t.Fatal("Draw says it did not draw")
		}
	}
}

// The tests run offline: a missing wgpu-native skips or fails them, and is
// never downloaded.
func TestTestsRunWithDownloadsOff(t *testing.T) {
	if got := os.Getenv("UITOOLKIT_WGPU_NO_DOWNLOAD"); got != "1" {
		t.Errorf("UITOOLKIT_WGPU_NO_DOWNLOAD = %q, want 1", got)
	}
}
