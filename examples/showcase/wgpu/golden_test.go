package main

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/wgpubackend"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// The goldens are those of examples/showcase, which Ebitengine draws and which
// only its TestGolden may rewrite.
func goldenOf(t *testing.T, name string) *image.RGBA {
	t.Helper()
	picture, err := shell.ReadPNG(filepath.Join("..", "testdata", "golden", name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	return picture
}

// renderShot draws the shot on an offscreen of the backend.
func renderShot(t *testing.T, opened shell.Backend, taken shell.Shot) *image.RGBA {
	t.Helper()
	var picture *image.RGBA
	var err error
	onMain(func() { picture, err = taken.Render(opened) })
	if err != nil {
		t.Fatal(err)
	}
	return picture
}

// TestWgpuGolden holds every section to its golden within the shot's
// tolerance. With -v it logs how far each one is, which is what the tolerances
// are read from.
func TestWgpuGolden(t *testing.T) {
	opened := openedHidden(t)
	shots := shell.Shots()
	if len(shots) == 0 {
		t.Fatal("no sections to shoot")
	}
	for _, taken := range shots {
		t.Run(taken.Name, func(t *testing.T) {
			got := renderShot(t, opened, taken)
			found, err := rendertest.Compare(got, goldenOf(t, taken.Name))
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%-22s %6d pixels differ, %5d beyond %d, worst %3d, first %v",
				taken.Name, found.Pixels, found.Beyond(wgpubackend.NoiseFloor), wgpubackend.NoiseFloor, found.Worst, found.First)
			tolerance := opened.ToleranceOf(taken.Name)
			if found.Within(tolerance) {
				return
			}
			gotPath := filepath.Join("..", "testdata", "failed", "wgpu", taken.Name+".got.png")
			diffPath := filepath.Join("..", "testdata", "failed", "wgpu", taken.Name+".diff.png")
			for path, picture := range map[string]image.Image{gotPath: got, diffPath: found.Diff} {
				if err := shell.WritePNG(path, picture); err != nil {
					t.Fatal(err)
				}
			}
			t.Errorf("%d pixels beyond the noise floor %d, worst channel delta %d, the tolerance is %+v; see %s and %s",
				found.Beyond(tolerance.NoiseFloor), tolerance.NoiseFloor, found.Worst, tolerance, gotPath, diffPath)
		})
	}
}

// A path given by -wgpu-lib is the library that is loaded.
func TestTheLibraryOfTheFlagIsTheOneLoaded(t *testing.T) {
	// Without a window here the error below would be of something else, such as
	// no display, so the test skips as the others do.
	openedHidden(t)
	missing := filepath.Join(t.TempDir(), "no-such-wgpu-native")
	var err error
	onMain(func() {
		var opened shell.Backend
		if opened, err = shell.Open(renderers, "wgpu", missing); err == nil {
			opened.Window.Close()
		}
	})
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("opening with the library %s: %v, want an error that names it", missing, err)
	}
}
