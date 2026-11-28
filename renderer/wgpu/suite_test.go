//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"errors"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/render/rendertest"
	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/internal/webgputest"
)

// What the geometry scenes may differ from the goldens by, measured by
// TestSuiteDifferences with the pinned wgpu-native v29.0.1.1 on 2026-11-28, in
// pixels (of 12288) that differ at all, those beyond noiseFloor, and the worst
// step of a channel:
//
//	                      Metal, Apple silicon     lavapipe, amd64
//	scene                 differ beyond worst      differ beyond worst
//	square group
//	  fill-rect                3      0     1          96      0     1
//	  fill-rect-gradient    2450      0     2        1548      0     1
//	  stroke-rect              8      0     1           4      0     1
//	  stroke-line            146      0     1         130      0     1
//	  sub-shapes             663      0     1         510      0     1
//	rounded scenes
//	  fill-round-rect       1683    492    85         631    499    85
//	  stroke-round-rect     1145   1040   200        1146   1054   200
//	  sub-round-shapes       159    104    23         168     96    22
//
// Noise, in every scene, is how a blend rounds. The goldens were drawn by
// Mesa's OpenGL rasteriser; a pixel blended once differs by at most 1, and
// where one translucent gradient lies on another, two roundings add to 2.
//
// The square group has nothing else: no shape or sample point differs. The
// model on the CPU draws the same goldens within 1 (TestModelDrawsTheGoldens)
// and the GPU stays within 1 of it (TestGPUMatchesTheModel). A sample that
// flips changes a channel by an eighth or a quarter of the contrast, far more
// than 2 on every shape but the faintest.
//
// The rounded scenes differ by design, since the renderer covers rounded shapes
// by their signed distance. Every pixel beyond the floor lies on a rounded
// corner or on a straight edge between pixels; none is inside a shape or on a
// straight edge on whole pixels. The classes:
//
//   - Corners: coverage by distance here, samples of a flattened outline in a
//     mask of whole radius on whole pixels in the reference. On Metal and
//     lavapipe 398 and 405 pixels of fill-round-rect, all of the 104 and 96 of
//     sub-round-shapes, and 866 and 880 of stroke-round-rect.
//   - Straight edges between pixels, away from corners: anti-aliased here,
//     aliased in the reference by the pixel centre. 94 pixels of
//     fill-round-rect, worst 58, and 174 of stroke-round-rect, worst 100.
//   - The width of an outline, counted with the corners above: the reference
//     cuts it to whole pixels in the corners, so that those of a ring 2.5 wide
//     are 2 wide and do not meet its edges. These are the worst, up to 200;
//     every step over 60 is in the three rings 2.5 wide. The reference also
//     leaves the corners empty below a width of 1 and cuts a width to the
//     radius, which no scene shows.
//
// That a rounded shape is right is for the tests of round_test.go, against an
// analytic model; these tolerances only hold its place against the reference.
// Each rounded scene has its own, so that one cannot grow to the room another
// needs: its MaxPixels and MaxDelta are the most measured for it on either
// platform, with no margin. The user approved these limits on 2026-11-28.
//
// A failure is therefore a bug of the renderer, unless a new class is found,
// written down here and approved by the user. Do not raise the numbers to pass.
const noiseFloor = 2

var squareTolerance = rendertest.Tolerance{NoiseFloor: noiseFloor}

// roundedTolerances has an entry for each of roundedScenes; a scene without one
// would be held to the exact golden.
var roundedTolerances = map[string]rendertest.Tolerance{
	"fill-round-rect":   {NoiseFloor: noiseFloor, MaxPixels: 499, MaxDelta: 85},
	"stroke-round-rect": {NoiseFloor: noiseFloor, MaxPixels: 1054, MaxDelta: 200},
	"sub-round-shapes":  {NoiseFloor: noiseFloor, MaxPixels: 104, MaxDelta: 23},
}

func openDevice(t *testing.T) *Device {
	t.Helper()
	gpu := webgputest.Open(t)
	device := newDevice(gpu.Library, gpu.Device, gpu.Queue, deviceOptions{})
	t.Cleanup(device.release)
	return device
}

func TestSuite(t *testing.T) {
	device := openDevice(t)
	t.Run("square", func(t *testing.T) {
		rendertest.RunSuite(t, device, squareTolerance, rendertest.Only(squareScenes...))
	})
	t.Run("rounded", func(t *testing.T) {
		for _, name := range roundedScenes {
			rendertest.RunSuite(t, device, roundedTolerances[name], rendertest.Only(name))
		}
	})
}

// TestSuiteDifferences logs how far each scene is from its golden, which is
// what the tolerances are read from (go test -v -run SuiteDifferences), and
// keeps what it drew and where that differs (go test -artifacts). It judges
// nothing.
func TestSuiteDifferences(t *testing.T) {
	drawn := t.ArtifactDir()
	rendertest.RunSuite(t, openDevice(t), rendertest.Tolerance{},
		rendertest.Only(geometryScenes...), rendertest.WriteGoldens(drawn))
	for _, name := range geometryScenes {
		got := readPicture(t, filepath.Join(drawn, name+".png"))
		want := readPicture(t, filepath.Join("..", "..", "render", "rendertest", "testdata", "golden", name+".png"))
		found, err := rendertest.Compare(got, want)
		if err != nil {
			t.Fatal(err)
		}
		writePicture(t, filepath.Join(drawn, name+".diff.png"), found.Diff)
		t.Logf("%-18s %5d pixels differ, %4d beyond %d, worst %d, first %v",
			name, found.Pixels, found.Beyond(noiseFloor), noiseFloor, found.Worst, found.First)
	}
}

func writePicture(t *testing.T, path string, picture *image.RGBA) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(file, picture), file.Close()); err != nil {
		t.Fatal(err)
	}
}

func readPicture(t *testing.T, path string) *image.RGBA {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(decoded.Bounds())
	draw.Draw(picture, picture.Rect, decoded, picture.Rect.Min, draw.Src)
	return picture
}
