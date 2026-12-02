package main

import (
	"errors"
	"flag"
	"image"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/examples/showcase/internal/shell"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

var update = flag.Bool("update", false, "rewrite the golden screenshots")

func TestGolden(t *testing.T) {
	opened, err := openRenderer("ebiten", "")
	if err != nil {
		t.Fatal(err)
	}
	shots := shell.Shots()
	if len(shots) == 0 {
		t.Fatal("no sections to shoot")
	}
	for _, taken := range shots {
		t.Run(taken.Name, func(t *testing.T) {
			got, err := taken.Render(opened)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", taken.Name+".png")
			if *update {
				writePNG(t, path, got)
			}
			want, err := shell.ReadPNG(path)
			if errors.Is(err, fs.ErrNotExist) {
				writePNG(t, filepath.Join("testdata", "failed", taken.Name+".got.png"), got)
				t.Fatalf("no golden %s (rerun with -update)", path)
			}
			if err != nil {
				t.Fatal(err)
			}
			found, err := rendertest.Compare(got, want)
			if err != nil {
				t.Fatal(err)
			}
			tolerance := opened.ToleranceOf(taken.Name)
			if found.Within(tolerance) {
				return
			}
			gotPath := filepath.Join("testdata", "failed", taken.Name+".got.png")
			diffPath := filepath.Join("testdata", "failed", taken.Name+".diff.png")
			writePNG(t, gotPath, got)
			writePNG(t, diffPath, found.Diff)
			t.Errorf("%d pixels differ, %d beyond the noise floor %d, worst channel delta %d, first at %v; see %s and %s",
				found.Pixels, found.Beyond(tolerance.NoiseFloor), tolerance.NoiseFloor, found.Worst, found.First, gotPath, diffPath)
		})
	}
}

func writePNG(t *testing.T, path string, picture image.Image) {
	t.Helper()
	if err := shell.WritePNG(path, picture); err != nil {
		t.Fatal(err)
	}
}
