//go:build (darwin || linux) && (amd64 || arm64)

package wgpurender

import (
	"testing"

	"github.com/gascoigne-ai/uitoolkit/backend/wgpu/internal/webgputest"
	"github.com/gascoigne-ai/uitoolkit/internal/rendertest"
)

// What the scenes may differ from the goldens by, measured by
// TestSuiteDifferences with the pinned wgpu-native v29.0.1.1 on 2026-11-28 (the
// scenes of geometry) and 2026-11-29 (those of pictures, paths and text), in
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
//	pictures and paths
//	  fill-path              576    451    36         576    458    36
//	  stroke-path-caps      1245    747    33         947    752    34
//	  stroke-path-joins      965    730    28         926    744    28
//	  draw-image             335      0     1         126      0     1
//	  draw-mask             1565      0     1         120      0     1
//	  offscreen              224    115    32         221    120    32
//	  sub-pictures           721    266    33         472    261    33
//	text
//	  draw-text             1315      0     2         138      0     1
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
// draw-image and draw-mask have nothing but noise, like the square group. Their
// nearest draws are sampled where they lie, ties as the reference decides them
// (that matches these scenes; a probe suggests that at some positions and
// scales such as 1.3 the reference picks other texels, which was not looked
// into), and their linear ones where the reference moves its edges
// (linearEdge). The other scenes of pictures and paths differ in two classes,
// and no pixel of theirs is off an edge of a path
// (TestPicturesDifferOnlyOnTheEdgesOfPaths):
//
//   - Anti-aliased edges of paths: x/image/vector here covers a pixel by its
//     area, the reference by eighths, as its samples fall. All of fill-path (451
//     and 458 pixels on Metal and lavapipe), stroke-path-caps (747, 752),
//     stroke-path-joins (730, 744) and sub-pictures (266, 261), and 108 and
//     111 of offscreen. Every one lies on a sloped or curved edge, or on an
//     edge between pixels such as the bevelled corners of the thin frame of
//     sub-pictures; none is inside a shape.
//   - A linear draw smaller than its picture: 7 and 9 pixels of offscreen,
//     worst 10, in its draw at half size at 96.5, 56.25. They lie on the edges
//     of the shapes drawn, so the test above passes them. The reference does
//     not sample a smaller picture by linearEdge and four texels alone; what
//     it does was not looked into.
//
// The limits of fill-path, stroke-path-caps, stroke-path-joins, offscreen and
// sub-pictures are the most measured on either platform, with no margin
// (approved by the user, 2026-11-29). That a path is covered right is for the
// tests of internal/pathmask, against an analytic model.
//
// draw-text has nothing but noise either, and is held as the square group is:
// the mask of each glyph is made as the reference makes it and drawn where it
// draws it (internal/glyphmask), and the model draws the scene within 1. On
// Metal 6 pixels are 2 off, each under two glyphs, which is two roundings.
//
// A failure is therefore a bug of the renderer, unless a new class is found,
// written down here and approved by the user. Do not raise the numbers to pass.
var squareTolerance = rendertest.Tolerance{NoiseFloor: noiseFloor}

// roundedTolerances has an entry for each of roundedScenes; a scene without one
// would be held to the exact golden.
var roundedTolerances = map[string]rendertest.Tolerance{
	"fill-round-rect":   {NoiseFloor: noiseFloor, MaxPixels: 499, MaxDelta: 85},
	"stroke-round-rect": {NoiseFloor: noiseFloor, MaxPixels: 1054, MaxDelta: 200},
	"sub-round-shapes":  {NoiseFloor: noiseFloor, MaxPixels: 104, MaxDelta: 23},
}

// pictureTolerances has an entry for each of pictureScenes.
var pictureTolerances = map[string]rendertest.Tolerance{
	"draw-image":        squareTolerance,
	"draw-mask":         squareTolerance,
	"fill-path":         {NoiseFloor: noiseFloor, MaxPixels: 458, MaxDelta: 36},
	"stroke-path-caps":  {NoiseFloor: noiseFloor, MaxPixels: 752, MaxDelta: 34},
	"stroke-path-joins": {NoiseFloor: noiseFloor, MaxPixels: 744, MaxDelta: 28},
	"offscreen":         {NoiseFloor: noiseFloor, MaxPixels: 120, MaxDelta: 32},
	"sub-pictures":      {NoiseFloor: noiseFloor, MaxPixels: 266, MaxDelta: 33},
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
	t.Run("pictures", func(t *testing.T) {
		for _, name := range pictureScenes {
			rendertest.RunSuite(t, device, pictureTolerances[name], rendertest.Only(name))
		}
	})
	t.Run("text", func(t *testing.T) {
		rendertest.RunSuite(t, device, squareTolerance, rendertest.Only(textScenes...))
	})
}

func TestPicturesDifferOnlyOnTheEdgesOfPaths(t *testing.T) {
	device := openDevice(t)
	for _, name := range pictureScenes {
		t.Run(name, func(t *testing.T) { differsOnlyOnPathEdges(t, device, name) })
	}
}

// TestSuiteDifferences logs how far each scene is from its golden, which is
// what the tolerances are read from (go test -v -run SuiteDifferences), and
// keeps what it drew and where that differs (go test -artifacts). It judges
// nothing.
func TestSuiteDifferences(t *testing.T) {
	logDifferences(t, openDevice(t), drawnScenes)
}
