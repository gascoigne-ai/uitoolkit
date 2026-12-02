package main

import (
	"image"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
	"github.com/gascoigne-ai/uitoolkit/internal/text"
	"github.com/gascoigne-ai/uitoolkit/render"
)

// TestMain keeps the tests, and the clipboard of the text field, away from the
// user's state.
func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", "hello-test-")
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		if err := os.Setenv(name, filepath.Join(root, name)); err != nil {
			log.Fatal(err)
		}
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

// shown is the app fed one scripted input state a tick.
type shown struct {
	*app
	input         render.InputState
	width, height int
}

func newShown(t *testing.T) *shown {
	t.Helper()
	view := &shown{}
	made, err := newApp(testDevice{}, func() render.InputState { return view.input })
	if err != nil {
		t.Fatal(err)
	}
	view.app = made
	view.width, view.height = made.Layout(320, 160, 1)
	return view
}

func (view *shown) tick(t *testing.T, input render.InputState) {
	t.Helper()
	input.TPS = 60
	view.input = input
	if err := view.Update(); err != nil {
		t.Fatal(err)
	}
}

// find returns a pixel inside the drawn text.
func (view *shown) find(label string) (int, int, bool) {
	canvas := rendertest.NewCanvas(view.width, view.height)
	view.Draw(canvas)
	for _, op := range canvas.Ops() {
		if drawn, ok := op.(rendertest.DrawText); ok && drawn.Text == label {
			return int(drawn.Left) + 2, int(drawn.Top) + 2, true
		}
	}
	return 0, 0, false
}

func TestClickingTheButtonCountsUp(t *testing.T) {
	view := newShown(t)
	x, y, ok := view.find("Count")
	if !ok {
		t.Fatal("no Count button drawn")
	}
	view.tick(t, render.InputState{X: x, Y: y})
	view.tick(t, render.InputState{X: x, Y: y, Buttons: render.MouseLeft, ButtonsPressed: render.MouseLeft})
	view.tick(t, render.InputState{X: x, Y: y})
	if _, _, ok := view.find("Clicked 1 times"); !ok {
		t.Errorf("%d clicks, want the text %q", view.clicks, "Clicked 1 times")
	}
}

func TestTypedCharactersGoIntoTheField(t *testing.T) {
	view := newShown(t)
	view.tick(t, render.InputState{Typed: []rune("Ada")})
	if view.name.Text != "Ada" {
		t.Errorf("field holds %q, want %q", view.name.Text, "Ada")
	}
}
