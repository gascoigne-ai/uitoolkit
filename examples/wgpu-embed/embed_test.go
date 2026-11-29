//go:build (darwin || linux) && (amd64 || arm64)

package main

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

// requiredVariable set to 1 turns a missing library from a skip into a failure.
const requiredVariable = "UITOOLKIT_WGPU_REQUIRED"

// sandbox points HOME and the XDG directories into root, so no test reads or
// writes the files of the user who runs it.
func sandbox(root string) error {
	for name, dir := range map[string]string{
		"HOME":            "home",
		"XDG_CONFIG_HOME": "config",
		"XDG_DATA_HOME":   "data",
		"XDG_CACHE_HOME":  "cache",
		"XDG_STATE_HOME":  "state",
	} {
		path := filepath.Join(root, dir)
		if err := os.MkdirAll(path, 0o700); err != nil {
			return err
		}
		if err := os.Setenv(name, path); err != nil {
			return err
		}
	}
	return nil
}

func TestMain(suite *testing.M) {
	root, err := os.MkdirTemp("", "wgpu-embed-test-")
	if err != nil {
		log.Fatal(err)
	}
	if err := sandbox(root); err != nil {
		log.Fatal(err)
	}
	code := suite.Run()
	// os.Exit skips deferred calls, so the sandbox is removed here.
	if err := os.RemoveAll(root); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

// library is the wgpu-native the tests load. Without one they skip, unless it is
// required.
func library(t *testing.T) string {
	t.Helper()
	path := os.Getenv(libraryVariable)
	required := os.Getenv(requiredVariable) == "1"
	if _, err := loadWGPU(path); err != nil {
		if required {
			t.Fatalf("%s=1: %v", requiredVariable, err)
		}
		t.Skipf("no wgpu-native (run make wgpu-native): %v", err)
	}
	if required {
		info, ok := debug.ReadBuildInfo()
		if !ok {
			t.Fatal("the test binary has no build info")
		}
		for _, setting := range info.Settings {
			if setting.Key == "CGO_ENABLED" && setting.Value != "0" {
				t.Fatalf("%s=1 but the test binary was built with CGO_ENABLED=%s", requiredVariable, setting.Value)
			}
		}
	}
	return path
}

func opened(t *testing.T) *app {
	t.Helper()
	made, err := newApp(library(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(made.close)
	return made
}

// shown draws the frames up to and with number last and returns what the
// host's texture then holds.
func shown(t *testing.T, embedded *app, first, last int) *image.RGBA {
	t.Helper()
	for number := first; number <= last; number++ {
		if err := embedded.frame(number); err != nil {
			t.Fatal(err)
		}
	}
	picture, err := embedded.picture()
	if err != nil {
		t.Fatal(err)
	}
	return picture
}

// panelOver is the panel over under, rounded once.
func panelOver(under color.RGBA) [3]float64 {
	rest := 1 - float64(panelColor.A)/255
	return [3]float64{
		float64(panelColor.R) + float64(under.R)*rest,
		float64(panelColor.G) + float64(under.G)*rest,
		float64(panelColor.B) + float64(under.B)*rest,
	}
}

func isPanelOver(t *testing.T, picture *image.RGBA, at image.Point, under color.RGBA) {
	t.Helper()
	got, want := picture.RGBAAt(at.X, at.Y), panelOver(under)
	for i, value := range [3]uint8{got.R, got.G, got.B} {
		if math.Abs(float64(value)-want[i]) > 1 {
			t.Errorf("pixel %v = %v, want the panel over %v: %.1f", at, got, under, want)
			return
		}
	}
}

func is(t *testing.T, picture *image.RGBA, at image.Point, want color.RGBA) {
	t.Helper()
	if got := picture.RGBAAt(at.X, at.Y); got != want {
		t.Errorf("pixel %v = %v, want %v", at, got, want)
	}
}

// Points of the view. The triangle is centred in it, its corners 96 pixels from
// the centre, so what is within 48 of the centre is in it at every turn and what
// is past 96 never is. The panel covers 20,20 to 180,140.
var (
	// panelOnTriangle is within 48 of the centre and under the panel, below
	// its label and button.
	panelOnTriangle = image.Pt(150, 118)
	// panelOnBackground is under the panel and never under the triangle.
	panelOnBackground = image.Pt(24, 130)
	// triangleAlone is within 48 of the centre and outside the panel.
	triangleAlone = image.Pt(190, 150)
	// cornerAtTheStart is near a corner of the first frame's triangle, which
	// has turned past it by frame 5; it is outside the panel.
	cornerAtTheStart = image.Pt(229, 160)
	backgroundAlone  = image.Pt(300, 20)
)

func TestTheTriangleShowsUnderTheUI(t *testing.T) {
	picture := shown(t, opened(t), 0, 0)

	is(t, picture, triangleAlone, triangleColor)
	is(t, picture, cornerAtTheStart, triangleColor)
	is(t, picture, backgroundAlone, backgroundColor)
	isPanelOver(t, picture, panelOnTriangle, triangleColor)
	isPanelOver(t, picture, panelOnBackground, backgroundColor)
}

func TestTheUIStaysWhileTheTriangleTurns(t *testing.T) {
	embedded := opened(t)
	drawn := shown(t, embedded, 0, 0)

	// Frames 1 to 5 do not draw the UI.
	kept := shown(t, embedded, 1, 5)

	is(t, drawn, cornerAtTheStart, triangleColor)
	is(t, kept, cornerAtTheStart, backgroundColor)
	isPanelOver(t, kept, panelOnTriangle, triangleColor)
	isPanelOver(t, kept, panelOnBackground, backgroundColor)
	// Where the triangle never is, the UI is as it was drawn: its label and
	// button too.
	compared := 0
	for y := 20; y < 140; y++ {
		for x := 20; x < 180; x++ {
			if math.Hypot(float64(x-viewWidth/2), float64(y-viewHeight/2)) <= 98 {
				continue
			}
			compared++
			if before, after := drawn.RGBAAt(x, y), kept.RGBAAt(x, y); before != after {
				t.Fatalf("pixel %d,%d of the UI changed from %v to %v", x, y, before, after)
			}
		}
	}
	if compared < 1000 {
		t.Fatalf("%d pixels compared", compared)
	}
}

func TestRunWritesTheLastFrameOnlyWhereTold(t *testing.T) {
	path := library(t)
	dir := t.TempDir()
	t.Chdir(dir)

	if err := run([]string{"-lib", path, "-frames", "2"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Fatalf("without -out the run left %v, %v", left, err)
	}
	out := filepath.Join(dir, "frame.png")
	if err := run([]string{"-lib", path, "-frames", "2", "-out", out}, io.Discard); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil || picture.Bounds() != image.Rect(0, 0, viewWidth, viewHeight) {
		t.Fatalf("the PNG: %v, %v", picture, err)
	}
}
